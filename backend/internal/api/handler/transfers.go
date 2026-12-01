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

// TransferStore is the persistence surface the transfer handlers need.
type TransferStore interface {
	CreateTransfer(ctx context.Context, userID string, fields store.TransferFields) (store.Transfer, error)
	GetTransferOwners(ctx context.Context, id string) ([]store.OwnerScope, error)
	DeleteTransfer(ctx context.Context, id string) error
}

// transferInput mirrors TransferInput from docs/assets/api.md.
type transferInput struct {
	FromAccountID *string               `json:"fromAccountId"`
	ToAccountID   *string               `json:"toAccountId"`
	Amount        *int64                `json:"amount"`
	Currency      *string               `json:"currency"`
	Date          *string               `json:"date"`
	Description   optionalValue[string] `json:"description"`
}

// CreateTransfer handles POST /api/v1/transfers. Both accounts must be
// accessible to the caller (personal or shared household member) and share a
// currency; the store writes both legs atomically.
func CreateTransfer(transfers TransferStore, accounts AccountStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		var in transferInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}

		fields, err := transferFieldsFromInput(c, user.ID, in, accounts, members)
		if err != nil {
			writeValidationOrAuthError(c, err)
			return
		}

		transfer, err := transfers.CreateTransfer(c.Request.Context(), user.ID, fields)
		if err != nil {
			transferStoreError(c, err, "failed to create transfer")
			return
		}
		c.JSON(http.StatusCreated, transfer)
	}
}

// DeleteTransfer handles DELETE /api/v1/transfers/:id. Both legs are removed.
func DeleteTransfer(transfers TransferStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			transferNotFound(c)
			return
		}

		owners, err := transfers.GetTransferOwners(c.Request.Context(), id)
		if err != nil {
			transferStoreError(c, err, "failed to load transfer")
			return
		}
		for _, owner := range owners {
			if !authorizeTxWrite(c, user.ID, owner, members, transferNotFound) {
				return
			}
		}

		if err := transfers.DeleteTransfer(c.Request.Context(), id); err != nil {
			transferStoreError(c, err, "failed to delete transfer")
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func transferFieldsFromInput(
	c *gin.Context, userID string, in transferInput, accounts AccountStore, members MembershipStore,
) (store.TransferFields, error) {
	if in.FromAccountID == nil || strings.TrimSpace(*in.FromAccountID) == "" {
		return store.TransferFields{}, errors.New("fromAccountId is required")
	}
	if in.ToAccountID == nil || strings.TrimSpace(*in.ToAccountID) == "" {
		return store.TransferFields{}, errors.New("toAccountId is required")
	}
	if in.Amount == nil {
		return store.TransferFields{}, errors.New("amount is required")
	}
	if in.Date == nil || strings.TrimSpace(*in.Date) == "" {
		return store.TransferFields{}, errors.New("date is required")
	}

	fields := store.TransferFields{
		FromAccountID: strings.TrimSpace(*in.FromAccountID),
		ToAccountID:   strings.TrimSpace(*in.ToAccountID),
		Amount:        *in.Amount,
		Date:          strings.TrimSpace(*in.Date),
	}

	if fields.FromAccountID == fields.ToAccountID {
		return store.TransferFields{}, errors.New("fromAccountId and toAccountId must differ")
	}
	if fields.Amount <= 0 {
		return store.TransferFields{}, errors.New("amount must be a positive number of minor units")
	}
	if !validDate(fields.Date) {
		return store.TransferFields{}, errors.New("date must be a date in YYYY-MM-DD format")
	}

	from, err := loadTransferAccount(c, userID, fields.FromAccountID, accounts, members)
	if err != nil {
		return store.TransferFields{}, err
	}
	to, err := loadTransferAccount(c, userID, fields.ToAccountID, accounts, members)
	if err != nil {
		return store.TransferFields{}, err
	}
	if from.Currency != to.Currency {
		return store.TransferFields{}, errors.New("both accounts must share the same currency")
	}
	fields.Currency = from.Currency

	if in.Currency != nil && strings.TrimSpace(*in.Currency) != "" {
		currency := strings.ToUpper(strings.TrimSpace(*in.Currency))
		if currency != fields.Currency {
			return store.TransferFields{}, errors.New("currency must match the account currency")
		}
	}

	fields.Description = optionalTrimmed(in.Description)
	if fields.Description == nil {
		description := "Transfer"
		fields.Description = &description
	}
	return fields, nil
}

func loadTransferAccount(
	c *gin.Context, userID, id string, accounts AccountStore, members MembershipStore,
) (store.Account, error) {
	if !uuidPattern.MatchString(id) {
		return store.Account{}, errors.New("accountId must be a UUID")
	}
	account, err := accounts.GetAccount(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrAccountNotFound) {
			return store.Account{}, errors.New("account not found or not accessible")
		}
		_ = c.Error(err)
		return store.Account{}, httpValidationError{
			status: http.StatusInternalServerError, code: "INTERNAL", message: "failed to load account",
		}
	}
	allowed, forbidden, err := canAccessScope(c.Request.Context(), userID, account.OwnerScope(), members)
	if err != nil {
		_ = c.Error(err)
		return store.Account{}, httpValidationError{
			status: http.StatusInternalServerError, code: "INTERNAL", message: "failed to verify household membership",
		}
	}
	if forbidden {
		return store.Account{}, httpValidationError{
			status: http.StatusForbidden, code: "FORBIDDEN", message: "not a member of this household",
		}
	}
	if !allowed {
		return store.Account{}, errors.New("account not found or not accessible")
	}
	return account, nil
}

func transferNotFound(c *gin.Context) {
	response.Error(c, http.StatusNotFound, "NOT_FOUND", "transfer not found")
}

func transferStoreError(c *gin.Context, err error, message string) {
	if errors.Is(err, store.ErrTransferNotFound) {
		transferNotFound(c)
		return
	}
	_ = c.Error(err)
	response.Error(c, http.StatusInternalServerError, "INTERNAL", message)
}
