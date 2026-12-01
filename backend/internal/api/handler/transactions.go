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
	ListTransactions(ctx context.Context, scope store.OwnerScope, q store.TransactionQuery) ([]store.Transaction, int64, error)
	ListTransactionTags(ctx context.Context, scope store.OwnerScope) ([]string, error)
	GetTransaction(ctx context.Context, id string) (store.Transaction, store.OwnerScope, error)
	CreateTransaction(ctx context.Context, userID string, fields store.TransactionFields) (store.Transaction, error)
	UpdateTransaction(ctx context.Context, id string, fields store.TransactionFields) (store.Transaction, error)
	DeleteTransaction(ctx context.Context, id string) error
}

// httpValidationError carries an HTTP status + error code so shared account
// non-membership returns 403 while missing/invalid input stays 400.
type httpValidationError struct {
	status  int
	code    string
	message string
}

func (e httpValidationError) Error() string { return e.message }

func writeValidationOrAuthError(c *gin.Context, err error) {
	var herr httpValidationError
	if errors.As(err, &herr) {
		response.Error(c, herr.status, herr.code, herr.message)
		return
	}
	response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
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

// ListTransactions handles GET /api/v1/transactions (personal or household scope).
func ListTransactions(transactions TransactionStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		scope, ok := resolveListScope(c, user, members)
		if !ok {
			return
		}

		query, err := transactionQuery(c)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		list, total, err := transactions.ListTransactions(c.Request.Context(), scope, query)
		if err != nil {
			transactionStoreError(c, err, "failed to list transactions")
			return
		}

		response.List(c, list, query.Limit, query.Offset, total)
	}
}

// ListTransactionTags handles GET /api/v1/transactions/tags (personal or household scope).
func ListTransactionTags(transactions TransactionStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		scope, ok := resolveListScope(c, user, members)
		if !ok {
			return
		}

		tags, err := transactions.ListTransactionTags(c.Request.Context(), scope)
		if err != nil {
			transactionStoreError(c, err, "failed to list transaction tags")
			return
		}
		if tags == nil {
			tags = []string{}
		}
		c.JSON(http.StatusOK, gin.H{"data": tags})
	}
}

// CreateTransaction handles POST /api/v1/transactions.
func CreateTransaction(
	transactions TransactionStore, accounts AccountStore, categories CategoryStore, members MembershipStore,
) gin.HandlerFunc {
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

		fields, err := transactionFieldsFromCreate(c, user.ID, in, accounts, categories, members)
		if err != nil {
			writeValidationOrAuthError(c, err)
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
func GetTransaction(transactions TransactionStore, members MembershipStore) gin.HandlerFunc {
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

		transaction, scope, err := transactions.GetTransaction(c.Request.Context(), id)
		if err != nil {
			transactionStoreError(c, err, "failed to load transaction")
			return
		}
		if !authorizeRead(c, user.ID, scope, members, transactionNotFound) {
			return
		}
		c.JSON(http.StatusOK, transaction)
	}
}

// UpdateTransaction handles PATCH /api/v1/transactions/:id. The current row is
// loaded first so omitted fields keep their value and ownership is checked
// before any write.
func UpdateTransaction(
	transactions TransactionStore, accounts AccountStore, categories CategoryStore, members MembershipStore,
) gin.HandlerFunc {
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

		existing, scope, err := transactions.GetTransaction(c.Request.Context(), id)
		if err != nil {
			transactionStoreError(c, err, "failed to load transaction")
			return
		}
		if !authorizeTxWrite(c, user.ID, scope, members, transactionNotFound) {
			return
		}
		if existing.TransferID != nil {
			response.Error(c, http.StatusConflict, "CONFLICT",
				"transfer legs are managed through /transfers")
			return
		}

		fields, err := transactionFieldsFromPatch(c, user.ID, existing, in, accounts, categories, members)
		if err != nil {
			writeValidationOrAuthError(c, err)
			return
		}

		transaction, err := transactions.UpdateTransaction(c.Request.Context(), id, fields)
		if err != nil {
			transactionStoreError(c, err, "failed to update transaction")
			return
		}
		c.JSON(http.StatusOK, transaction)
	}
}

// DeleteTransaction handles DELETE /api/v1/transactions/:id (soft delete).
func DeleteTransaction(
	transactions TransactionStore, transfers TransferStore, members MembershipStore,
) gin.HandlerFunc {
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

		existing, scope, err := transactions.GetTransaction(c.Request.Context(), id)
		if err != nil {
			transactionStoreError(c, err, "failed to load transaction")
			return
		}
		if !authorizeTxWrite(c, user.ID, scope, members, transactionNotFound) {
			return
		}
		if existing.TransferID != nil && transfers != nil {
			owners, err := transfers.GetTransferOwners(c.Request.Context(), *existing.TransferID)
			if err != nil {
				transferStoreError(c, err, "failed to load transfer")
				return
			}
			for _, owner := range owners {
				if !authorizeTxWrite(c, user.ID, owner, members, transactionNotFound) {
					return
				}
			}
		}

		if err := transactions.DeleteTransaction(c.Request.Context(), id); err != nil {
			transactionStoreError(c, err, "failed to delete transaction")
			return
		}
		c.Status(http.StatusNoContent)
	}
}

const maxCSVFilterItems = 50

func csvParam(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	seen := make(map[string]struct{}, len(parts))
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		v := strings.TrimSpace(p)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func transactionQuery(c *gin.Context) (store.TransactionQuery, error) {
	query := store.TransactionQuery{
		AccountID:   c.Query("accountId"),
		AccountIDs:  csvParam(c.Query("accountIds")),
		From:        c.Query("from"),
		To:          c.Query("to"),
		CategoryID:  c.Query("categoryId"),
		CategoryIDs: csvParam(c.Query("categoryIds")),
		Tags:        csvParam(c.Query("tags")),
		Type:        c.Query("type"),
		Status:      c.Query("status"),
		Search:      strings.TrimSpace(c.Query("search")),
	}

	if query.AccountID != "" && !uuidPattern.MatchString(query.AccountID) {
		return query, errors.New("accountId must be a UUID")
	}
	if len(query.AccountIDs) > maxCSVFilterItems {
		return query, errors.New("accountIds must have at most 50 items")
	}
	for _, id := range query.AccountIDs {
		if !uuidPattern.MatchString(id) {
			return query, errors.New("accountIds must contain valid UUIDs")
		}
	}
	if query.CategoryID != "" && !uuidPattern.MatchString(query.CategoryID) {
		return query, errors.New("categoryId must be a UUID")
	}
	if len(query.CategoryIDs) > maxCSVFilterItems {
		return query, errors.New("categoryIds must have at most 50 items")
	}
	for _, id := range query.CategoryIDs {
		if !uuidPattern.MatchString(id) {
			return query, errors.New("categoryIds must contain valid UUIDs")
		}
	}
	if len(query.Tags) > maxCSVFilterItems {
		return query, errors.New("tags must have at most 50 items")
	}
	for _, tag := range query.Tags {
		if utf8.RuneCountInString(tag) > 120 {
			return query, errors.New("each tag must be at most 120 characters")
		}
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
	accounts AccountStore, categories CategoryStore, members MembershipStore,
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

	if err := resolveTransactionAccount(c, userID, &fields, in.Currency, accounts, members); err != nil {
		return store.TransactionFields{}, err
	}
	if err := validateTransactionCategory(c, userID, fields.CategoryID, categories, members); err != nil {
		return store.TransactionFields{}, err
	}
	if err := validateTransactionFields(fields); err != nil {
		return store.TransactionFields{}, err
	}
	return fields, nil
}

func transactionFieldsFromPatch(
	c *gin.Context, userID string, existing store.Transaction, in transactionInput,
	accounts AccountStore, categories CategoryStore, members MembershipStore,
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

	if err := resolveTransactionAccount(c, userID, &fields, in.Currency, accounts, members); err != nil {
		return store.TransactionFields{}, err
	}
	if err := validateTransactionCategory(c, userID, fields.CategoryID, categories, members); err != nil {
		return store.TransactionFields{}, err
	}
	if err := validateTransactionFields(fields); err != nil {
		return store.TransactionFields{}, err
	}
	return fields, nil
}

// resolveTransactionAccount verifies the target account is accessible to the
// caller (personal owner or household member) and derives the transaction
// currency from it. A mismatched currency input is rejected instead of silently
// overwritten.
func resolveTransactionAccount(
	c *gin.Context, userID string, fields *store.TransactionFields,
	inputCurrency *string, accounts AccountStore, members MembershipStore,
) error {
	if !uuidPattern.MatchString(fields.AccountID) {
		return errors.New("accountId must be a UUID")
	}
	account, err := accounts.GetAccount(c.Request.Context(), fields.AccountID)
	if err != nil {
		if errors.Is(err, store.ErrAccountNotFound) {
			return errors.New("accountId not found or not accessible")
		}
		_ = c.Error(err)
		return httpValidationError{
			status: http.StatusInternalServerError, code: "INTERNAL", message: "failed to load account",
		}
	}
	allowed, forbidden, err := canAccessScope(c.Request.Context(), userID, account.OwnerScope(), members)
	if err != nil {
		_ = c.Error(err)
		return httpValidationError{
			status: http.StatusInternalServerError, code: "INTERNAL", message: "failed to verify household membership",
		}
	}
	if forbidden {
		return httpValidationError{
			status: http.StatusForbidden, code: "FORBIDDEN", message: "not a member of this household",
		}
	}
	if !allowed {
		return errors.New("accountId not found or not accessible")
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
	c *gin.Context, userID string, categoryID *string, categories CategoryStore, members MembershipStore,
) error {
	if categoryID == nil {
		return nil
	}
	if !uuidPattern.MatchString(*categoryID) {
		return errors.New("categoryId must be a UUID")
	}
	category, err := categories.GetCategory(c.Request.Context(), *categoryID)
	if err != nil {
		if errors.Is(err, store.ErrCategoryNotFound) {
			return errors.New("categoryId not found or not accessible")
		}
		_ = c.Error(err)
		return httpValidationError{
			status: http.StatusInternalServerError, code: "INTERNAL", message: "failed to load category",
		}
	}
	allowed, forbidden, err := canAccessScope(c.Request.Context(), userID, category.OwnerScope(), members)
	if err != nil {
		_ = c.Error(err)
		return httpValidationError{
			status: http.StatusInternalServerError, code: "INTERNAL", message: "failed to verify household membership",
		}
	}
	if forbidden {
		return httpValidationError{
			status: http.StatusForbidden, code: "FORBIDDEN", message: "not a member of this household",
		}
	}
	if !allowed {
		return errors.New("categoryId not found or not accessible")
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
