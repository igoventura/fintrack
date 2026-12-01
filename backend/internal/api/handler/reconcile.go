package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/store"
)

// ReconcileStore is the persistence contract used by reconciliation handlers.
type ReconcileStore interface {
	ListUnmatchedSynced(ctx context.Context, scope store.OwnerScope, limit, offset int) ([]store.Transaction, int64, error)
	ListReconciliationMatches(ctx context.Context, scope store.OwnerScope, status string, limit, offset int) ([]store.ReconciliationMatch, int64, error)
	GetReconciliationMatch(ctx context.Context, id string) (store.ReconciliationMatch, store.OwnerScope, error)
	ConfirmReconciliationMatch(ctx context.Context, id string) (store.ReconciliationMatch, error)
	CreateManualMatch(ctx context.Context, syncedTxID, manualTxID string) (store.ReconciliationMatch, error)
	IgnoreSyncedTransaction(ctx context.Context, syncedTxID string) (store.ReconciliationMatch, error)
	UnignoreSyncedTransaction(ctx context.Context, syncedTxID string) error
	GetTransaction(ctx context.Context, id string) (store.Transaction, store.OwnerScope, error)
}

func reconcileNotFound(c *gin.Context) {
	response.Error(c, http.StatusNotFound, "NOT_FOUND", "reconciliation match not found")
}

func txNotFound(c *gin.Context) {
	response.Error(c, http.StatusNotFound, "NOT_FOUND", "transaction not found")
}

// ListUnmatched handles GET /api/v1/reconcile/unmatched.
func ListUnmatched(st ReconcileStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "missing user context")
			return
		}
		scope, ok := resolveListScope(c, user, members)
		if !ok {
			return
		}
		limit, offset, err := pagination(c)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		items, total, err := st.ListUnmatchedSynced(c.Request.Context(), scope, limit, offset)
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to list unmatched transactions")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": items,
			"meta": gin.H{"limit": limit, "offset": offset, "total": total},
		})
	}
}

// ListSuggestions handles GET /api/v1/reconcile/suggestions.
func ListSuggestions(st ReconcileStore, members MembershipStore) gin.HandlerFunc {
	return listMatchesWithStatus(st, members, store.ReconcileStatusSuggested)
}

// ListReconcileMatches handles GET /api/v1/reconcile/matches (optional ?status=suggested|matched|ignored).
func ListReconcileMatches(st ReconcileStore, members MembershipStore) gin.HandlerFunc {
	return listMatchesWithStatus(st, members, "")
}

func listMatchesWithStatus(st ReconcileStore, members MembershipStore, fixedStatus string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "missing user context")
			return
		}
		scope, ok := resolveListScope(c, user, members)
		if !ok {
			return
		}
		limit, offset, err := pagination(c)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		status := fixedStatus
		if status == "" {
			status = strings.TrimSpace(c.Query("status"))
			if status != "" &&
				status != store.ReconcileStatusSuggested &&
				status != store.ReconcileStatusMatched &&
				status != store.ReconcileStatusIgnored {
				response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "status must be suggested, matched, or ignored")
				return
			}
		}

		items, total, err := st.ListReconciliationMatches(c.Request.Context(), scope, status, limit, offset)
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to list reconciliation matches")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": items,
			"meta": gin.H{"limit": limit, "offset": offset, "total": total},
		})
	}
}

type matchRequest struct {
	MatchID             string `json:"matchId"`
	SyncedTransactionID string `json:"syncedTransactionId"`
	ManualTransactionID string `json:"manualTransactionId"`
}

// MatchReconciliation handles POST /api/v1/reconcile/match.
// It either confirms an existing suggested match ({ matchId }) or links a
// synced transaction to a manual transaction ({ syncedTransactionId, manualTransactionId }).
func MatchReconciliation(st ReconcileStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "missing user context")
			return
		}

		var body matchRequest
		if err := c.ShouldBindJSON(&body); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}

		matchID := strings.TrimSpace(body.MatchID)
		syncedID := strings.TrimSpace(body.SyncedTransactionID)
		manualID := strings.TrimSpace(body.ManualTransactionID)

		if matchID != "" {
			if !uuidPattern.MatchString(matchID) {
				response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "matchId must be a UUID")
				return
			}
			_, scope, err := st.GetReconciliationMatch(c.Request.Context(), matchID)
			if errors.Is(err, store.ErrReconcileMatchNotFound) {
				reconcileNotFound(c)
				return
			}
			if err != nil {
				_ = c.Error(err)
				response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to load reconciliation match")
				return
			}
			if !authorizeTxWrite(c, user.ID, scope, members, reconcileNotFound) {
				return
			}

			confirmed, err := st.ConfirmReconciliationMatch(c.Request.Context(), matchID)
			if errors.Is(err, store.ErrReconcileMatchNotFound) {
				reconcileNotFound(c)
				return
			}
			if errors.Is(err, store.ErrReconcileConflict) {
				response.Error(c, http.StatusConflict, "CONFLICT", "match cannot be confirmed")
				return
			}
			if err != nil {
				_ = c.Error(err)
				response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to confirm match")
				return
			}
			c.JSON(http.StatusOK, confirmed)
			return
		}

		if syncedID == "" || manualID == "" {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"provide either matchId or both syncedTransactionId and manualTransactionId")
			return
		}
		if !uuidPattern.MatchString(syncedID) || !uuidPattern.MatchString(manualID) {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"syncedTransactionId and manualTransactionId must be UUIDs")
			return
		}

		syncedTx, syncedScope, err := st.GetTransaction(c.Request.Context(), syncedID)
		if errors.Is(err, store.ErrTransactionNotFound) {
			txNotFound(c)
			return
		}
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to load synced transaction")
			return
		}
		if !authorizeTxWrite(c, user.ID, syncedScope, members, txNotFound) {
			return
		}

		manualTx, manualScope, err := st.GetTransaction(c.Request.Context(), manualID)
		if errors.Is(err, store.ErrTransactionNotFound) {
			txNotFound(c)
			return
		}
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to load manual transaction")
			return
		}
		if !authorizeTxWrite(c, user.ID, manualScope, members, txNotFound) {
			return
		}

		if syncedTx.Source != "synced" {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "syncedTransactionId must reference a synced transaction")
			return
		}
		if manualTx.Source != "manual" {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "manualTransactionId must reference a manual transaction")
			return
		}
		if syncedScope != manualScope {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "transactions must belong to the same owner scope")
			return
		}

		created, err := st.CreateManualMatch(c.Request.Context(), syncedID, manualID)
		if errors.Is(err, store.ErrReconcileConflict) {
			response.Error(c, http.StatusConflict, "CONFLICT", "transaction is already matched or ignored")
			return
		}
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to create match")
			return
		}
		c.JSON(http.StatusCreated, created)
	}
}

type syncedTxRequest struct {
	SyncedTransactionID string `json:"syncedTransactionId"`
}

// IgnoreReconciliation handles POST /api/v1/reconcile/ignore.
func IgnoreReconciliation(st ReconcileStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "missing user context")
			return
		}

		var body syncedTxRequest
		if err := c.ShouldBindJSON(&body); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}
		syncedID := strings.TrimSpace(body.SyncedTransactionID)
		if !uuidPattern.MatchString(syncedID) {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "syncedTransactionId must be a UUID")
			return
		}

		syncedTx, scope, err := st.GetTransaction(c.Request.Context(), syncedID)
		if errors.Is(err, store.ErrTransactionNotFound) {
			txNotFound(c)
			return
		}
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to load synced transaction")
			return
		}
		if !authorizeTxWrite(c, user.ID, scope, members, txNotFound) {
			return
		}
		if syncedTx.Source != "synced" {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "syncedTransactionId must reference a synced transaction")
			return
		}

		ignored, err := st.IgnoreSyncedTransaction(c.Request.Context(), syncedID)
		if errors.Is(err, store.ErrReconcileConflict) {
			response.Error(c, http.StatusConflict, "CONFLICT", "matched transaction cannot be ignored")
			return
		}
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to ignore transaction")
			return
		}
		c.JSON(http.StatusOK, ignored)
	}
}

// UnignoreReconciliation handles POST /api/v1/reconcile/unignore.
func UnignoreReconciliation(st ReconcileStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "missing user context")
			return
		}

		var body syncedTxRequest
		if err := c.ShouldBindJSON(&body); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}
		syncedID := strings.TrimSpace(body.SyncedTransactionID)
		if !uuidPattern.MatchString(syncedID) {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "syncedTransactionId must be a UUID")
			return
		}

		_, scope, err := st.GetTransaction(c.Request.Context(), syncedID)
		if errors.Is(err, store.ErrTransactionNotFound) {
			txNotFound(c)
			return
		}
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to load synced transaction")
			return
		}
		if !authorizeTxWrite(c, user.ID, scope, members, txNotFound) {
			return
		}

		err = st.UnignoreSyncedTransaction(c.Request.Context(), syncedID)
		if errors.Is(err, store.ErrReconcileMatchNotFound) {
			reconcileNotFound(c)
			return
		}
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to unignore transaction")
			return
		}
		c.Status(http.StatusNoContent)
	}
}
