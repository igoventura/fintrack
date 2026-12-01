package handler

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/openfinance"
	"github.com/igoventura/fintrack/backend/internal/store"
)

// ConnectionStore is the persistence contract used by connection handlers.
type ConnectionStore interface {
	ListConnections(ctx context.Context, userID string, limit, offset int) ([]store.Connection, int64, error)
	GetConnection(ctx context.Context, userID, id string) (store.Connection, error)
	GetConnectionByExternalItemID(ctx context.Context, provider, externalItemID string) (store.Connection, error)
	CreateConnection(ctx context.Context, f store.ConnectionCreateFields) (store.Connection, error)
	DisconnectConnection(ctx context.Context, userID, id string) (store.Connection, error)
}

// ConnectionSyncer is the open-finance orchestration contract used by connection handlers.
type ConnectionSyncer interface {
	Provider() openfinance.Provider
	SyncConnection(ctx context.Context, conn store.Connection) (store.Connection, openfinance.SyncResult, error)
}

type createConnectionRequest struct {
	ExternalItemID   string                `json:"externalItemId"`
	InstitutionName  *string               `json:"institutionName"`
	OwnerType        *string               `json:"ownerType"`
	OwnerUserID      optionalValue[string] `json:"ownerUserId"`
	OwnerHouseholdID optionalValue[string] `json:"ownerHouseholdId"`
}

// GetConnectionProvider handles GET /api/v1/connections/provider. It reports the
// active open-finance provider so the UI can label its single connect action.
func GetConnectionProvider(syncer ConnectionSyncer) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := middleware.UserFrom(c); !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		c.JSON(http.StatusOK, gin.H{"provider": syncer.Provider().Name()})
	}
}

// CreateConnectToken handles POST /api/v1/connections/connect-token.
func CreateConnectToken(syncer ConnectionSyncer) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		tok, err := syncer.Provider().CreateConnectToken(c.Request.Context(), user.ID)
		if err != nil {
			if errors.Is(err, openfinance.ErrNotConfigured) {
				response.Error(c, http.StatusServiceUnavailable, "PROVIDER_NOT_CONFIGURED",
					"open finance provider credentials are not configured")
				return
			}
			_ = c.Error(err)
			response.Error(c, http.StatusBadGateway, "PROVIDER_ERROR", "failed to create connect token")
			return
		}

		c.JSON(http.StatusOK, tok)
	}
}

// ListConnections handles GET /api/v1/connections.
func ListConnections(st ConnectionStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		limit, offset, err := pagination(c)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		conns, total, err := st.ListConnections(c.Request.Context(), user.ID, limit, offset)
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to list connections")
			return
		}

		response.List(c, conns, limit, offset, total)
	}
}

// CreateConnection handles POST /api/v1/connections.
// It stores the item link with the chosen owner scope and triggers an initial sync.
func CreateConnection(st ConnectionStore, members MembershipStore, syncer ConnectionSyncer) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		var req createConnectionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}

		externalItemID := strings.TrimSpace(req.ExternalItemID)
		if externalItemID == "" {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "externalItemId is required")
			return
		}

		scope, ok := resolveWriteOwner(c, user, nil, req.OwnerType, req.OwnerUserID, req.OwnerHouseholdID, members)
		if !ok {
			return
		}

		conn, err := st.CreateConnection(c.Request.Context(), store.ConnectionCreateFields{
			UserID:          user.ID,
			Provider:        syncer.Provider().Name(),
			ExternalItemID:  externalItemID,
			InstitutionName: trimmedPtr(req.InstitutionName),
			Scope:           scope,
		})
		if err != nil {
			if errors.Is(err, store.ErrConnectionExists) {
				response.Error(c, http.StatusConflict, "CONFLICT", "this institution item is already connected")
				return
			}
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to create connection")
			return
		}

		// Run initial sync synchronously so accounts/transactions/investments are
		// immediately available; if the provider fails, the connection is still
		// persisted in error status so the user can retry from the UI.
		if synced, _, syncErr := syncer.SyncConnection(c.Request.Context(), conn); syncErr == nil {
			conn = synced
		} else if synced.ID != "" {
			_ = c.Error(syncErr)
			conn = synced
		} else {
			_ = c.Error(syncErr)
		}

		c.JSON(http.StatusCreated, conn)
	}
}

// SyncConnection handles POST /api/v1/connections/:id/sync.
func SyncConnection(st ConnectionStore, syncer ConnectionSyncer) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "connection not found")
			return
		}

		conn, err := st.GetConnection(c.Request.Context(), user.ID, id)
		if err != nil {
			if errors.Is(err, store.ErrConnectionNotFound) {
				response.Error(c, http.StatusNotFound, "NOT_FOUND", "connection not found")
				return
			}
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to load connection")
			return
		}

		if conn.Status == store.ConnectionStatusDisconnected {
			response.Error(c, http.StatusConflict, "CONFLICT", "disconnected connections cannot be synced")
			return
		}

		updated, result, err := syncer.SyncConnection(c.Request.Context(), conn)
		if err != nil {
			if errors.Is(err, openfinance.ErrNotConfigured) {
				response.Error(c, http.StatusServiceUnavailable, "PROVIDER_NOT_CONFIGURED",
					"open finance provider credentials are not configured")
				return
			}
			_ = c.Error(err)
			response.Error(c, http.StatusBadGateway, "SYNC_FAILED", "failed to sync connection")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"connection": updated,
			"synced":     result,
		})
	}
}

// DisconnectConnection handles DELETE /api/v1/connections/:id.
// It revokes the item at the provider (best-effort) and marks the connection
// disconnected while preserving all imported accounts, transactions, and investments.
func DisconnectConnection(st ConnectionStore, syncer ConnectionSyncer) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "connection not found")
			return
		}

		conn, err := st.GetConnection(c.Request.Context(), user.ID, id)
		if err != nil {
			if errors.Is(err, store.ErrConnectionNotFound) {
				response.Error(c, http.StatusNotFound, "NOT_FOUND", "connection not found")
				return
			}
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to load connection")
			return
		}

		if conn.Status != store.ConnectionStatusDisconnected {
			if err := syncer.Provider().DeleteItem(c.Request.Context(), conn.ExternalItemID); err != nil &&
				!errors.Is(err, openfinance.ErrNotConfigured) &&
				!errors.Is(err, openfinance.ErrItemNotFound) {
				_ = c.Error(err)
			}
		}

		disconnected, err := st.DisconnectConnection(c.Request.Context(), user.ID, id)
		if err != nil {
			if errors.Is(err, store.ErrConnectionNotFound) {
				response.Error(c, http.StatusNotFound, "NOT_FOUND", "connection not found")
				return
			}
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to disconnect connection")
			return
		}

		c.JSON(http.StatusOK, disconnected)
	}
}

// HandleWebhook handles POST /api/v1/webhooks/:provider (e.g. /api/v1/webhooks/malvo).
// It verifies the signature through the active openfinance.Provider and triggers a
// sync for the matching connection if it is still connected.
func HandleWebhook(st ConnectionStore, syncer ConnectionSyncer) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := io.ReadAll(io.LimitReader(c.Request.Body, 1<<20))
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "failed to read webhook body")
			return
		}

		event, err := syncer.Provider().ParseWebhook(c.Request.Header, body)
		if err != nil {
			if errors.Is(err, openfinance.ErrInvalidSignature) {
				response.Error(c, http.StatusUnauthorized, "INVALID_SIGNATURE", "invalid webhook signature")
				return
			}
			if errors.Is(err, openfinance.ErrNotConfigured) {
				response.Error(c, http.StatusServiceUnavailable, "PROVIDER_NOT_CONFIGURED", "webhook secret is not configured")
				return
			}
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid webhook payload")
			return
		}

		conn, err := st.GetConnectionByExternalItemID(c.Request.Context(), syncer.Provider().Name(), event.ExternalItemID)
		if err != nil {
			if errors.Is(err, store.ErrConnectionNotFound) {
				// Acknowledge unknown items with 200 so the provider does not retry endlessly.
				c.JSON(http.StatusOK, gin.H{"status": "ignored"})
				return
			}
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to look up connection")
			return
		}

		if conn.Status == store.ConnectionStatusDisconnected {
			c.JSON(http.StatusOK, gin.H{"status": "ignored"})
			return
		}

		switch event.Event {
		case "item/deleted":
			if _, err := st.DisconnectConnection(c.Request.Context(), conn.UserID, conn.ID); err != nil {
				_ = c.Error(err)
			}
		case "item/created", "item/updated", "transactions/created", "transactions/updated":
			if _, _, err := syncer.SyncConnection(c.Request.Context(), conn); err != nil {
				_ = c.Error(err)
			}
		}

		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}
