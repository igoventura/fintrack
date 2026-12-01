package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/store"
)

// CategoryStore is the persistence surface the category handlers need.
type CategoryStore interface {
	ListCategories(ctx context.Context, scope store.OwnerScope, limit, offset int) ([]store.Category, int64, error)
	GetCategory(ctx context.Context, id string) (store.Category, error)
	CreateCategory(ctx context.Context, scope store.OwnerScope, fields store.CategoryFields) (store.Category, error)
	UpdateCategory(ctx context.Context, id string, scope store.OwnerScope, fields store.CategoryFields) (store.Category, error)
	DeleteCategory(ctx context.Context, id string) error
}

// categoryInput mirrors CategoryInput from docs/assets/api.md.
type categoryInput struct {
	Name             *string               `json:"name"`
	ParentID         optionalValue[string] `json:"parentId"`
	OwnerType        *string               `json:"ownerType"`
	OwnerUserID      optionalValue[string] `json:"ownerUserId"`
	OwnerHouseholdID optionalValue[string] `json:"ownerHouseholdId"`
}

// ListCategories handles GET /api/v1/categories (personal or household scope).
func ListCategories(categories CategoryStore, members MembershipStore) gin.HandlerFunc {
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

		list, total, err := categories.ListCategories(c.Request.Context(), scope, limit, offset)
		if err != nil {
			categoryStoreError(c, err, "failed to list categories")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": list,
			"meta": gin.H{
				"limit":  limit,
				"offset": offset,
				"total":  total,
			},
		})
	}
}

// CreateCategory handles POST /api/v1/categories.
func CreateCategory(categories CategoryStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		var in categoryInput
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

		if in.Name == nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "name is required")
			return
		}
		fields := store.CategoryFields{
			Name:     strings.TrimSpace(*in.Name),
			ParentID: optionalTrimmed(in.ParentID),
		}
		if err := validateCategoryInput(c, scope, "", fields, categories); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		category, err := categories.CreateCategory(c.Request.Context(), scope, fields)
		if err != nil {
			categoryStoreError(c, err, "failed to create category")
			return
		}
		c.JSON(http.StatusCreated, category)
	}
}

// UpdateCategory handles PATCH /api/v1/categories/:id.
func UpdateCategory(categories CategoryStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			categoryNotFound(c)
			return
		}

		var in categoryInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}

		existing, err := categories.GetCategory(c.Request.Context(), id)
		if err != nil {
			categoryStoreError(c, err, "failed to load category")
			return
		}
		existingScope := existing.OwnerScope()
		if !authorizeManage(c, user.ID, existingScope, members, categoryNotFound) {
			return
		}

		targetScope, ok := resolveWriteOwner(
			c, user, &existingScope, in.OwnerType, in.OwnerUserID, in.OwnerHouseholdID, members,
		)
		if !ok {
			return
		}

		fields := store.CategoryFields{
			Name:     existing.Name,
			ParentID: existing.ParentID,
		}
		if in.Name != nil {
			fields.Name = strings.TrimSpace(*in.Name)
		}
		if in.ParentID.Set {
			fields.ParentID = trimmedPtr(in.ParentID.Value)
		}
		if err := validateCategoryInput(c, targetScope, id, fields, categories); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		category, err := categories.UpdateCategory(c.Request.Context(), id, targetScope, fields)
		if err != nil {
			categoryStoreError(c, err, "failed to update category")
			return
		}
		c.JSON(http.StatusOK, category)
	}
}

// DeleteCategory handles DELETE /api/v1/categories/:id (soft delete).
func DeleteCategory(categories CategoryStore, members MembershipStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			categoryNotFound(c)
			return
		}

		existing, err := categories.GetCategory(c.Request.Context(), id)
		if err != nil {
			categoryStoreError(c, err, "failed to load category")
			return
		}
		if !authorizeManage(c, user.ID, existing.OwnerScope(), members, categoryNotFound) {
			return
		}

		if err := categories.DeleteCategory(c.Request.Context(), id); err != nil {
			categoryStoreError(c, err, "failed to delete category")
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func validateCategoryInput(
	c *gin.Context, scope store.OwnerScope, id string, fields store.CategoryFields, categories CategoryStore,
) error {
	if fields.Name == "" {
		return errors.New("name is required")
	}
	if utf8.RuneCountInString(fields.Name) > 120 {
		return errors.New("name must be at most 120 characters")
	}
	if fields.ParentID == nil {
		return nil
	}
	if *fields.ParentID == id {
		return errors.New("parentId must not reference the category itself")
	}
	if !uuidPattern.MatchString(*fields.ParentID) {
		return errors.New("parentId must be a UUID")
	}
	parent, err := categories.GetCategory(c.Request.Context(), *fields.ParentID)
	if err != nil {
		if errors.Is(err, store.ErrCategoryNotFound) {
			return errors.New("parentId not found or not accessible")
		}
		_ = c.Error(err)
		return errors.New("failed to load parent category")
	}
	if parent.OwnerScope() != scope {
		return errors.New("parentId not found or not accessible")
	}
	return nil
}

func categoryNotFound(c *gin.Context) {
	response.Error(c, http.StatusNotFound, "NOT_FOUND", "category not found")
}

func categoryStoreError(c *gin.Context, err error, message string) {
	if errors.Is(err, store.ErrCategoryNotFound) {
		categoryNotFound(c)
		return
	}
	_ = c.Error(err)
	response.Error(c, http.StatusInternalServerError, "INTERNAL", message)
}
