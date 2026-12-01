package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/store"
)

const (
	defaultListLimit = 50
	maxListLimit     = 200
)

// AccountStore is the persistence surface the account handlers need.
type AccountStore interface {
	ListAccounts(ctx context.Context, scope store.OwnerScope, limit, offset int) ([]store.Account, int64, error)
	GetAccount(ctx context.Context, id string) (store.Account, error)
	CreateAccount(ctx context.Context, scope store.OwnerScope, fields store.AccountFields) (store.Account, error)
	UpdateAccount(ctx context.Context, id string, scope store.OwnerScope, fields store.AccountFields) (store.Account, error)
	DeleteAccount(ctx context.Context, id string) error
}

var (
	accountTypes = map[string]struct{}{
		"checking": {}, "savings": {}, "credit_card": {},
		"cash": {}, "investment": {}, "other": {},
	}
	currencyPattern = regexp.MustCompile(`^[A-Z]{3}$`)
	uuidPattern     = regexp.MustCompile(
		`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// accountInput mirrors AccountInput from docs/assets/api.md. Pointer fields
// mean "required or defaulted"; optionalValue fields distinguish an omitted
// key (leave unchanged on PATCH) from an explicit null (clear).
type accountInput struct {
	Name              *string               `json:"name"`
	Type              *string               `json:"type"`
	Currency          *string               `json:"currency"`
	Institution       optionalValue[string] `json:"institution"`
	AccountNumber     optionalValue[string] `json:"accountNumber"`
	CreditLimit       optionalValue[int64]  `json:"creditLimit"`
	StatementCloseDay optionalValue[int]    `json:"statementCloseDay"`
	Balance           *int64                `json:"balance"`
	OwnerType         *string               `json:"ownerType"`
	OwnerUserID       optionalValue[string] `json:"ownerUserId"`
	OwnerHouseholdID  optionalValue[string] `json:"ownerHouseholdId"`
}

type optionalValue[T any] struct {
	Set   bool
	Value *T
}

func (o *optionalValue[T]) UnmarshalJSON(data []byte) error {
	o.Set = true
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		o.Value = nil
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = &value
	return nil
}

// ListAccounts handles GET /api/v1/accounts (personal or household scope).
func ListAccounts(accounts AccountStore, members MembershipStore) gin.HandlerFunc {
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

		limit, offset, err := pagination(c)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		list, total, err := accounts.ListAccounts(c.Request.Context(), scope, limit, offset)
		if err != nil {
			accountStoreError(c, err, "failed to list accounts")
			return
		}

		response.List(c, list, limit, offset, total)
	}
}

// CreateAccount handles POST /api/v1/accounts.
func CreateAccount(accounts AccountStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		var in accountInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}

		scope, ok := resolveWriteOwner(
			c, user, nil, in.OwnerType, in.OwnerUserID, in.OwnerHouseholdID, members,
		)
		if !ok {
			return
		}

		fields, err := fieldsFromCreate(in)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		account, err := accounts.CreateAccount(c.Request.Context(), scope, fields)
		if err != nil {
			accountStoreError(c, err, "failed to create account")
			return
		}
		c.JSON(http.StatusCreated, account)
	}
}

// GetAccount handles GET /api/v1/accounts/:id.
func GetAccount(accounts AccountStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			accountNotFound(c)
			return
		}

		account, err := accounts.GetAccount(c.Request.Context(), id)
		if err != nil {
			accountStoreError(c, err, "failed to load account")
			return
		}
		if !authorizeRead(c, user.ID, account.OwnerScope(), members, accountNotFound) {
			return
		}
		c.JSON(http.StatusOK, account)
	}
}

// UpdateAccount handles PATCH /api/v1/accounts/:id. The current row is loaded
// first so omitted fields keep their value and ownership/role authorization is
// checked on both the current and destination owners before any write.
func UpdateAccount(accounts AccountStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			accountNotFound(c)
			return
		}

		var in accountInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}

		existing, err := accounts.GetAccount(c.Request.Context(), id)
		if err != nil {
			accountStoreError(c, err, "failed to load account")
			return
		}
		existingScope := existing.OwnerScope()
		if !authorizeManage(c, user.ID, existingScope, members, accountNotFound) {
			return
		}

		targetScope, ok := resolveWriteOwner(
			c, user, &existingScope, in.OwnerType, in.OwnerUserID, in.OwnerHouseholdID, members,
		)
		if !ok {
			return
		}

		fields, err := fieldsFromPatch(existing, in)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		account, err := accounts.UpdateAccount(c.Request.Context(), id, targetScope, fields)
		if err != nil {
			accountStoreError(c, err, "failed to update account")
			return
		}
		c.JSON(http.StatusOK, account)
	}
}

// DeleteAccount handles DELETE /api/v1/accounts/:id (soft delete).
func DeleteAccount(accounts AccountStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			accountNotFound(c)
			return
		}

		existing, err := accounts.GetAccount(c.Request.Context(), id)
		if err != nil {
			accountStoreError(c, err, "failed to load account")
			return
		}
		if !authorizeManage(c, user.ID, existing.OwnerScope(), members, accountNotFound) {
			return
		}

		if err := accounts.DeleteAccount(c.Request.Context(), id); err != nil {
			accountStoreError(c, err, "failed to delete account")
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func fieldsFromCreate(in accountInput) (store.AccountFields, error) {
	fields := store.AccountFields{}

	if in.Name == nil {
		return fields, errors.New("name is required")
	}
	fields.Name = strings.TrimSpace(*in.Name)

	if in.Type == nil {
		return fields, errors.New("type is required")
	}
	fields.Type = strings.TrimSpace(*in.Type)

	if in.Currency == nil {
		return fields, errors.New("currency is required")
	}
	fields.Currency = strings.ToUpper(strings.TrimSpace(*in.Currency))

	fields.Institution = optionalTrimmed(in.Institution)
	fields.AccountNumber = optionalTrimmed(in.AccountNumber)
	if in.Balance != nil {
		fields.Balance = *in.Balance
	}
	if in.CreditLimit.Set && in.CreditLimit.Value != nil {
		if fields.Type != "credit_card" {
			return fields, errors.New("creditLimit is only valid for credit_card accounts")
		}
		fields.CreditLimit = in.CreditLimit.Value
	}
	if in.StatementCloseDay.Set && in.StatementCloseDay.Value != nil {
		if fields.Type != "credit_card" {
			return fields, errors.New("statementCloseDay is only valid for credit_card accounts")
		}
		fields.StatementCloseDay = in.StatementCloseDay.Value
	}

	if err := validateAccountFields(fields); err != nil {
		return store.AccountFields{}, err
	}
	return fields, nil
}

func fieldsFromPatch(existing store.Account, in accountInput) (store.AccountFields, error) {
	fields := store.AccountFields{
		Name:              existing.Name,
		Type:              existing.Type,
		Currency:          existing.Currency,
		Institution:       existing.Institution,
		AccountNumber:     existing.AccountNumber,
		CreditLimit:       existing.CreditLimit,
		Balance:           existing.Balance,
		StatementCloseDay: existing.StatementCloseDay,
	}

	if in.Name != nil {
		fields.Name = strings.TrimSpace(*in.Name)
	}
	if in.Type != nil {
		fields.Type = strings.TrimSpace(*in.Type)
	}
	if in.Currency != nil {
		fields.Currency = strings.ToUpper(strings.TrimSpace(*in.Currency))
	}
	if in.Institution.Set {
		fields.Institution = trimmedPtr(in.Institution.Value)
	}
	if in.AccountNumber.Set {
		fields.AccountNumber = trimmedPtr(in.AccountNumber.Value)
	}
	if in.Balance != nil {
		fields.Balance = *in.Balance
	}
	if in.CreditLimit.Set {
		fields.CreditLimit = in.CreditLimit.Value
	}
	if in.StatementCloseDay.Set {
		fields.StatementCloseDay = in.StatementCloseDay.Value
	}

	// Leaving credit-card type discards credit-only values.
	if fields.Type != "credit_card" {
		fields.CreditLimit = nil
		fields.StatementCloseDay = nil
	}

	if err := validateAccountFields(fields); err != nil {
		return store.AccountFields{}, err
	}
	return fields, nil
}

func validateAccountFields(fields store.AccountFields) error {
	if fields.Name == "" {
		return errors.New("name is required")
	}
	if utf8.RuneCountInString(fields.Name) > 120 {
		return errors.New("name must be at most 120 characters")
	}
	if _, ok := accountTypes[fields.Type]; !ok {
		return errors.New("type must be one of checking, savings, credit_card, cash, investment, other")
	}
	if !currencyPattern.MatchString(fields.Currency) {
		return errors.New("currency must be a 3-letter ISO 4217 code")
	}
	if fields.CreditLimit != nil {
		if fields.Type != "credit_card" {
			return errors.New("creditLimit is only valid for credit_card accounts")
		}
		if *fields.CreditLimit < 0 {
			return errors.New("creditLimit must not be negative")
		}
	}
	if fields.StatementCloseDay != nil {
		if fields.Type != "credit_card" {
			return errors.New("statementCloseDay is only valid for credit_card accounts")
		}
		if *fields.StatementCloseDay < 1 || *fields.StatementCloseDay > 31 {
			return errors.New("statementCloseDay must be between 1 and 31")
		}
	}
	return nil
}

func trimmedPtr(v *string) *string {
	if v == nil {
		return nil
	}
	s := strings.TrimSpace(*v)
	if s == "" {
		return nil
	}
	return &s
}

func optionalTrimmed(v optionalValue[string]) *string {
	if !v.Set {
		return nil
	}
	return trimmedPtr(v.Value)
}

func pagination(c *gin.Context) (int, int, error) {
	limit := defaultListLimit
	offset := 0

	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > maxListLimit {
			return 0, 0, errors.New("limit must be an integer between 1 and 200")
		}
		limit = n
	}
	if raw := c.Query("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return 0, 0, errors.New("offset must be a non-negative integer")
		}
		offset = n
	}
	return limit, offset, nil
}

func accountNotFound(c *gin.Context) {
	response.Error(c, http.StatusNotFound, "NOT_FOUND", "account not found")
}

func accountStoreError(c *gin.Context, err error, message string) {
	if errors.Is(err, store.ErrAccountNotFound) {
		accountNotFound(c)
		return
	}
	_ = c.Error(err)
	response.Error(c, http.StatusInternalServerError, "INTERNAL", message)
}
