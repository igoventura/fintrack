package handler

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/store"
)

// TransactionStore is the persistence surface the transaction handlers need.
type TransactionStore interface {
	ListTransactions(ctx context.Context, userID string, q store.TransactionQuery) ([]store.Transaction, int64, error)
	GetTransaction(ctx context.Context, userID, id string) (store.Transaction, error)
	CreateTransaction(ctx context.Context, userID string, fields store.TransactionFields) (store.Transaction, error)
	UpdateTransaction(ctx context.Context, userID, id string, fields store.TransactionFields) (store.Transaction, error)
	DeleteTransaction(ctx context.Context, userID, id string) error
}

var (
	transactionTypes = map[string]struct{}{
		"income": {}, "expense": {},
	}
	transactionStatuses = map[string]struct{}{
		"pending": {}, "posted": {}, "scheduled": {},
	}
	datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// transactionInput mirrors TxInput from docs/assets/api.md. Omitted optional
// keys keep the current value on PATCH; an explicit null clears it.
type transactionInput struct {
	AccountID   *string                 `json:"accountId"`
	Amount      *int64                  `json:"amount"`
	Currency    *string                 `json:"currency"`
	Date        *string                 `json:"date"`
	Description optionalValue[string]   `json:"description"`
	CategoryID  optionalValue[string]   `json:"categoryId"`
	Type        *string                 `json:"type"`
	Status      *string                 `json:"status"`
	Note        optionalValue[string]   `json:"note"`
	Tags        optionalValue[[]string] `json:"tags"`
}

// ListTransactions handles GET /api/v1/transactions (personal scope only).
func ListTransactions(transactions TransactionStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		if !personalScopeOK(c, user) {
			return
		}

		query, err := transactionQuery(c)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		list, total, err := transactions.ListTransactions(c.Request.Context(), user.ID, query)
		if err != nil {
			transactionStoreError(c, err, "failed to list transactions")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": list,
			"meta": gin.H{
				"limit":  query.Limit,
				"offset": query.Offset,
				"total":  total,
			},
		})
	}
}

// CreateTransaction handles POST /api/v1/transactions.
func CreateTransaction(transactions TransactionStore, accounts AccountStore, categories CategoryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		var in transactionInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}

		fields, err := transactionFieldsFromCreate(c, user.ID, in, accounts, categories)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		transaction, err := transactions.CreateTransaction(c.Request.Context(), user.ID, fields)
		if err != nil {
			transactionStoreError(c, err, "failed to create transaction")
			return
		}
		c.JSON(http.StatusCreated, transaction)
	}
}

// GetTransaction handles GET /api/v1/transactions/:id.
func GetTransaction(transactions TransactionStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			transactionNotFound(c)
			return
		}

		transaction, err := transactions.GetTransaction(c.Request.Context(), user.ID, id)
		if err != nil {
			transactionStoreError(c, err, "failed to load transaction")
			return
		}
		c.JSON(http.StatusOK, transaction)
	}
}

// UpdateTransaction handles PATCH /api/v1/transactions/:id. The current row is
// loaded first so omitted fields keep their value and ownership is checked
// before any write.
func UpdateTransaction(transactions TransactionStore, accounts AccountStore, categories CategoryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			transactionNotFound(c)
			return
		}

		var in transactionInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}

		existing, err := transactions.GetTransaction(c.Request.Context(), user.ID, id)
		if err != nil {
			transactionStoreError(c, err, "failed to load transaction")
			return
		}
		if existing.TransferID != nil {
			response.Error(c, http.StatusConflict, "CONFLICT",
				"transfer legs are managed through /transfers")
			return
		}

		fields, err := transactionFieldsFromPatch(c, user.ID, existing, in, accounts, categories)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		transaction, err := transactions.UpdateTransaction(c.Request.Context(), user.ID, id, fields)
		if err != nil {
			transactionStoreError(c, err, "failed to update transaction")
			return
		}
		c.JSON(http.StatusOK, transaction)
	}
}

// DeleteTransaction handles DELETE /api/v1/transactions/:id (soft delete).
func DeleteTransaction(transactions TransactionStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			transactionNotFound(c)
			return
		}

		if err := transactions.DeleteTransaction(c.Request.Context(), user.ID, id); err != nil {
			transactionStoreError(c, err, "failed to delete transaction")
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func transactionQuery(c *gin.Context) (store.TransactionQuery, error) {
	query := store.TransactionQuery{
		AccountID:  c.Query("accountId"),
		From:       c.Query("from"),
		To:         c.Query("to"),
		CategoryID: c.Query("categoryId"),
		Type:       c.Query("type"),
		Status:     c.Query("status"),
		Search:     strings.TrimSpace(c.Query("search")),
	}

	if query.AccountID != "" && !uuidPattern.MatchString(query.AccountID) {
		return query, errors.New("accountId must be a UUID")
	}
	if query.CategoryID != "" && !uuidPattern.MatchString(query.CategoryID) {
		return query, errors.New("categoryId must be a UUID")
	}
	if query.Type != "" {
		if _, ok := transactionTypes[query.Type]; !ok && query.Type != "transfer" {
			return query, errors.New("type must be one of income, expense, transfer")
		}
	}
	if query.Status != "" {
		if _, ok := transactionStatuses[query.Status]; !ok {
			return query, errors.New("status must be one of pending, posted, scheduled")
		}
	}
	if query.From != "" && !validDate(query.From) {
		return query, errors.New("from must be a date in YYYY-MM-DD format")
	}
	if query.To != "" && !validDate(query.To) {
		return query, errors.New("to must be a date in YYYY-MM-DD format")
	}
	if query.From != "" && query.To != "" && query.From > query.To {
		return query, errors.New("from must not be after to")
	}
	if utf8.RuneCountInString(query.Search) > 120 {
		return query, errors.New("search must be at most 120 characters")
	}
	if raw := c.Query("includeScheduled"); raw != "" {
		include, err := strconv.ParseBool(raw)
		if err != nil {
			return query, errors.New("includeScheduled must be a boolean")
		}
		query.IncludeScheduled = include
	}

	limit, offset, err := pagination(c)
	if err != nil {
		return query, err
	}
	query.Limit = limit
	query.Offset = offset
	return query, nil
}

func transactionFieldsFromCreate(
	c *gin.Context, userID string, in transactionInput,
	accounts AccountStore, categories CategoryStore,
) (store.TransactionFields, error) {
	if in.AccountID == nil || strings.TrimSpace(*in.AccountID) == "" {
		return store.TransactionFields{}, errors.New("accountId is required")
	}
	if in.Amount == nil {
		return store.TransactionFields{}, errors.New("amount is required")
	}
	if in.Date == nil || strings.TrimSpace(*in.Date) == "" {
		return store.TransactionFields{}, errors.New("date is required")
	}
	if in.Type == nil || strings.TrimSpace(*in.Type) == "" {
		return store.TransactionFields{}, errors.New("type is required")
	}

	fields := store.TransactionFields{
		AccountID:   strings.TrimSpace(*in.AccountID),
		Amount:      *in.Amount,
		Date:        strings.TrimSpace(*in.Date),
		Description: optionalTrimmed(in.Description),
		CategoryID:  optionalTrimmed(in.CategoryID),
		Type:        strings.TrimSpace(*in.Type),
		Status:      "posted",
		Note:        optionalTrimmed(in.Note),
		Tags:        normalizeTags(in.Tags),
	}
	if in.Status != nil && strings.TrimSpace(*in.Status) != "" {
		fields.Status = strings.TrimSpace(*in.Status)
	}

	if err := resolveTransactionAccount(c, userID, &fields, in.Currency, accounts); err != nil {
		return store.TransactionFields{}, err
	}
	if err := validateTransactionCategory(c, userID, fields.CategoryID, categories); err != nil {
		return store.TransactionFields{}, err
	}
	if err := validateTransactionFields(fields); err != nil {
		return store.TransactionFields{}, err
	}
	return fields, nil
}

func transactionFieldsFromPatch(
	c *gin.Context, userID string, existing store.Transaction, in transactionInput,
	accounts AccountStore, categories CategoryStore,
) (store.TransactionFields, error) {
	fields := store.TransactionFields{
		AccountID:   existing.AccountID,
		Amount:      existing.Amount,
		Currency:    existing.Currency,
		Date:        existing.Date,
		Description: existing.Description,
		CategoryID:  existing.CategoryID,
		Type:        existing.Type,
		Status:      existing.Status,
		Note:        existing.Note,
		Tags:        existing.Tags,
	}

	if in.AccountID != nil {
		fields.AccountID = strings.TrimSpace(*in.AccountID)
	}
	if in.Amount != nil {
		fields.Amount = *in.Amount
	}
	if in.Date != nil {
		fields.Date = strings.TrimSpace(*in.Date)
	}
	if in.Type != nil {
		fields.Type = strings.TrimSpace(*in.Type)
	}
	if in.Status != nil {
		fields.Status = strings.TrimSpace(*in.Status)
	}
	if in.Description.Set {
		fields.Description = trimmedPtr(in.Description.Value)
	}
	if in.CategoryID.Set {
		fields.CategoryID = trimmedPtr(in.CategoryID.Value)
	}
	if in.Note.Set {
		fields.Note = trimmedPtr(in.Note.Value)
	}
	if in.Tags.Set {
		fields.Tags = normalizeTags(in.Tags)
	}

	if err := resolveTransactionAccount(c, userID, &fields, in.Currency, accounts); err != nil {
		return store.TransactionFields{}, err
	}
	if err := validateTransactionCategory(c, userID, fields.CategoryID, categories); err != nil {
		return store.TransactionFields{}, err
	}
	if err := validateTransactionFields(fields); err != nil {
		return store.TransactionFields{}, err
	}
	return fields, nil
}

// resolveTransactionAccount verifies the target account belongs to the caller
// and derives the transaction currency from it. A mismatched currency input is
// rejected instead of silently overwritten.
func resolveTransactionAccount(
	c *gin.Context, userID string, fields *store.TransactionFields,
	inputCurrency *string, accounts AccountStore,
) error {
	if !uuidPattern.MatchString(fields.AccountID) {
		return errors.New("accountId must be a UUID")
	}
	account, err := accounts.GetAccount(c.Request.Context(), userID, fields.AccountID)
	if err != nil {
		if errors.Is(err, store.ErrAccountNotFound) {
			return errors.New("accountId not found or not accessible")
		}
		_ = c.Error(err)
		return errors.New("failed to load account")
	}
	fields.Currency = account.Currency

	if inputCurrency != nil && strings.TrimSpace(*inputCurrency) != "" {
		currency := strings.ToUpper(strings.TrimSpace(*inputCurrency))
		if currency != account.Currency {
			return errors.New("currency must match the account currency")
		}
	}
	return nil
}

func validateTransactionCategory(
	c *gin.Context, userID string, categoryID *string, categories CategoryStore,
) error {
	if categoryID == nil {
		return nil
	}
	if !uuidPattern.MatchString(*categoryID) {
		return errors.New("categoryId must be a UUID")
	}
	if _, err := categories.GetCategory(c.Request.Context(), userID, *categoryID); err != nil {
		if errors.Is(err, store.ErrCategoryNotFound) {
			return errors.New("categoryId not found or not accessible")
		}
		_ = c.Error(err)
		return errors.New("failed to load category")
	}
	return nil
}

func validateTransactionFields(fields store.TransactionFields) error {
	if _, ok := transactionTypes[fields.Type]; !ok {
		return errors.New("type must be income or expense; use /transfers for transfers")
	}
	if _, ok := transactionStatuses[fields.Status]; !ok {
		return errors.New("status must be one of pending, posted, scheduled")
	}
	if fields.Amount == 0 {
		return errors.New("amount must not be zero")
	}
	if !validDate(fields.Date) {
		return errors.New("date must be a date in YYYY-MM-DD format")
	}
	return nil
}

func normalizeTags(v optionalValue[[]string]) []string {
	if !v.Set || v.Value == nil {
		return []string{}
	}
	tags := make([]string, 0, len(*v.Value))
	for _, tag := range *v.Value {
		trimmed := strings.TrimSpace(tag)
		if trimmed != "" {
			tags = append(tags, trimmed)
		}
	}
	return tags
}

func validDate(value string) bool {
	if !datePattern.MatchString(value) {
		return false
	}
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}

func personalScopeOK(c *gin.Context, user store.User) bool {
	if ownerType := c.DefaultQuery("ownerType", "user"); ownerType != "user" {
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"household scope is not available yet")
		return false
	}
	if ownerID := c.Query("ownerId"); ownerID != "" && ownerID != user.ID {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "scope not accessible")
		return false
	}
	return true
}

func transactionNotFound(c *gin.Context) {
	response.Error(c, http.StatusNotFound, "NOT_FOUND", "transaction not found")
}

func transactionStoreError(c *gin.Context, err error, message string) {
	if errors.Is(err, store.ErrTransactionNotFound) {
		transactionNotFound(c)
		return
	}
	_ = c.Error(err)
	response.Error(c, http.StatusInternalServerError, "INTERNAL", message)
}
