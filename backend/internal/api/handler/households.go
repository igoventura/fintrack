package handler

import (
	"context"
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/store"
)

// HouseholdStore is the persistence surface the household handlers and
// authorization layer need.
type HouseholdStore interface {
	MembershipStore
	ListHouseholds(ctx context.Context, userID string, limit, offset int) ([]store.Household, int64, error)
	GetHousehold(ctx context.Context, id string) (store.Household, error)
	CreateHousehold(ctx context.Context, userID, name string) (store.Household, error)
	UpdateHousehold(ctx context.Context, id, name string) (store.Household, error)
	DeleteHousehold(ctx context.Context, id string) error
	ListHouseholdMembers(ctx context.Context, householdID string, limit, offset int) ([]store.HouseholdMember, int64, error)
	AddHouseholdMemberByEmail(ctx context.Context, householdID, email, role string) (store.HouseholdMember, error)
	UpdateHouseholdMemberRole(ctx context.Context, householdID, targetUserID, role string) (store.HouseholdMember, error)
	RemoveHouseholdMember(ctx context.Context, householdID, targetUserID string) error
}

var householdRoles = map[string]struct{}{
	store.RoleOwner:  {},
	store.RoleAdmin:  {},
	store.RoleMember: {},
}

type householdInput struct {
	Name *string `json:"name"`
}

type addMemberInput struct {
	Email *string `json:"email"`
	Role  *string `json:"role"`
}

type updateMemberRoleInput struct {
	Role *string `json:"role"`
}

// ListHouseholds handles GET /api/v1/households.
func ListHouseholds(households HouseholdStore) gin.HandlerFunc {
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

		list, total, err := households.ListHouseholds(c.Request.Context(), user.ID, limit, offset)
		if err != nil {
			householdStoreError(c, err, "failed to list households")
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

// CreateHousehold handles POST /api/v1/households.
func CreateHousehold(households HouseholdStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}

		var in householdInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}
		name, err := validateHouseholdName(in.Name)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		household, err := households.CreateHousehold(c.Request.Context(), user.ID, name)
		if err != nil {
			householdStoreError(c, err, "failed to create household")
			return
		}
		c.JSON(http.StatusCreated, household)
	}
}

// GetHousehold handles GET /api/v1/households/:id.
func GetHousehold(households HouseholdStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			householdNotFound(c)
			return
		}

		household, role, ok := loadHouseholdWithRole(c, households, id, user.ID)
		if !ok {
			return
		}
		household.Role = role
		c.JSON(http.StatusOK, household)
	}
}

// UpdateHousehold handles PATCH /api/v1/households/:id (owner/admin only).
func UpdateHousehold(households HouseholdStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			householdNotFound(c)
			return
		}

		var in householdInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}
		name, err := validateHouseholdName(in.Name)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		_, role, ok := loadHouseholdWithRole(c, households, id, user.ID)
		if !ok {
			return
		}
		if !isManageRole(role) {
			response.Error(c, http.StatusForbidden, "FORBIDDEN",
				"only household owners and admins can rename a household")
			return
		}

		household, err := households.UpdateHousehold(c.Request.Context(), id, name)
		if err != nil {
			householdStoreError(c, err, "failed to update household")
			return
		}
		household.Role = role
		c.JSON(http.StatusOK, household)
	}
}

// DeleteHousehold handles DELETE /api/v1/households/:id (owner only; blocked while
// the household still owns active shared accounts).
func DeleteHousehold(households HouseholdStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			householdNotFound(c)
			return
		}

		_, role, ok := loadHouseholdWithRole(c, households, id, user.ID)
		if !ok {
			return
		}
		if role != store.RoleOwner {
			response.Error(c, http.StatusForbidden, "FORBIDDEN",
				"only a household owner can delete the household")
			return
		}

		if err := households.DeleteHousehold(c.Request.Context(), id); err != nil {
			householdStoreError(c, err, "failed to delete household")
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// ListHouseholdMembers handles GET /api/v1/households/:id/members.
func ListHouseholdMembers(households HouseholdStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			householdNotFound(c)
			return
		}

		if _, _, ok := loadHouseholdWithRole(c, households, id, user.ID); !ok {
			return
		}

		limit, offset, err := pagination(c)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		list, total, err := households.ListHouseholdMembers(c.Request.Context(), id, limit, offset)
		if err != nil {
			householdStoreError(c, err, "failed to list household members")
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

// AddHouseholdMember handles POST /api/v1/households/:id/members (direct-add by email).
func AddHouseholdMember(households HouseholdStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		if !uuidPattern.MatchString(id) {
			householdNotFound(c)
			return
		}

		var in addMemberInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}
		email, role, err := validateAddMemberInput(in)
		if err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", err.Error())
			return
		}

		_, callerRole, ok := loadHouseholdWithRole(c, households, id, user.ID)
		if !ok {
			return
		}
		if !isManageRole(callerRole) {
			response.Error(c, http.StatusForbidden, "FORBIDDEN",
				"only household owners and admins can add members")
			return
		}
		if role == store.RoleOwner && callerRole != store.RoleOwner {
			response.Error(c, http.StatusForbidden, "FORBIDDEN",
				"only a household owner can assign the owner role")
			return
		}

		member, err := households.AddHouseholdMemberByEmail(c.Request.Context(), id, email, role)
		if err != nil {
			householdStoreError(c, err, "failed to add household member")
			return
		}
		c.JSON(http.StatusCreated, member)
	}
}

// UpdateHouseholdMemberRole handles PATCH /api/v1/households/:id/members/:userId.
func UpdateHouseholdMemberRole(households HouseholdStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		targetUserID := c.Param("userId")
		if !uuidPattern.MatchString(id) {
			householdNotFound(c)
			return
		}
		if !uuidPattern.MatchString(targetUserID) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "household member not found")
			return
		}

		var in updateMemberRoleInput
		if err := c.ShouldBindJSON(&in); err != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "invalid JSON body")
			return
		}
		if in.Role == nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR", "role is required")
			return
		}
		newRole := strings.TrimSpace(*in.Role)
		if _, valid := householdRoles[newRole]; !valid {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"role must be one of owner, admin, member")
			return
		}

		_, callerRole, ok := loadHouseholdWithRole(c, households, id, user.ID)
		if !ok {
			return
		}
		if !isManageRole(callerRole) {
			response.Error(c, http.StatusForbidden, "FORBIDDEN",
				"only household owners and admins can change member roles")
			return
		}

		targetRole, err := households.GetHouseholdRole(c.Request.Context(), id, targetUserID)
		if errors.Is(err, store.ErrNotHouseholdMember) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "household member not found")
			return
		}
		if err != nil {
			householdStoreError(c, err, "failed to load household member")
			return
		}

		if callerRole != store.RoleOwner && (targetRole == store.RoleOwner || newRole == store.RoleOwner) {
			response.Error(c, http.StatusForbidden, "FORBIDDEN",
				"only a household owner can assign or change the owner role")
			return
		}

		member, err := households.UpdateHouseholdMemberRole(c.Request.Context(), id, targetUserID, newRole)
		if err != nil {
			householdStoreError(c, err, "failed to update household member role")
			return
		}
		c.JSON(http.StatusOK, member)
	}
}

// RemoveHouseholdMember handles DELETE /api/v1/households/:id/members/:userId.
func RemoveHouseholdMember(households HouseholdStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := middleware.UserFrom(c)
		if !ok {
			response.Error(c, http.StatusUnauthorized, "UNAUTHENTICATED", "authentication required")
			return
		}
		id := c.Param("id")
		targetUserID := c.Param("userId")
		if !uuidPattern.MatchString(id) {
			householdNotFound(c)
			return
		}
		if !uuidPattern.MatchString(targetUserID) {
			response.Error(c, http.StatusNotFound, "NOT_FOUND", "household member not found")
			return
		}

		_, callerRole, ok := loadHouseholdWithRole(c, households, id, user.ID)
		if !ok {
			return
		}

		if targetUserID != user.ID {
			if !isManageRole(callerRole) {
				response.Error(c, http.StatusForbidden, "FORBIDDEN",
					"only household owners and admins can remove other members")
				return
			}
			targetRole, err := households.GetHouseholdRole(c.Request.Context(), id, targetUserID)
			if errors.Is(err, store.ErrNotHouseholdMember) {
				response.Error(c, http.StatusNotFound, "NOT_FOUND", "household member not found")
				return
			}
			if err != nil {
				householdStoreError(c, err, "failed to load household member")
				return
			}
			if targetRole == store.RoleOwner && callerRole != store.RoleOwner {
				response.Error(c, http.StatusForbidden, "FORBIDDEN",
					"only a household owner can remove another owner")
				return
			}
		}

		if err := households.RemoveHouseholdMember(c.Request.Context(), id, targetUserID); err != nil {
			householdStoreError(c, err, "failed to remove household member")
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func loadHouseholdWithRole(
	c *gin.Context, households HouseholdStore, householdID, userID string,
) (store.Household, string, bool) {
	household, err := households.GetHousehold(c.Request.Context(), householdID)
	if err != nil {
		householdStoreError(c, err, "failed to load household")
		return store.Household{}, "", false
	}
	role, err := households.GetHouseholdRole(c.Request.Context(), householdID, userID)
	if errors.Is(err, store.ErrNotHouseholdMember) {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "not a member of this household")
		return store.Household{}, "", false
	}
	if err != nil {
		householdStoreError(c, err, "failed to verify household membership")
		return store.Household{}, "", false
	}
	return household, role, true
}

func validateHouseholdName(raw *string) (string, error) {
	if raw == nil {
		return "", errors.New("name is required")
	}
	name := strings.TrimSpace(*raw)
	if name == "" {
		return "", errors.New("name is required")
	}
	if utf8.RuneCountInString(name) > 120 {
		return "", errors.New("name must be at most 120 characters")
	}
	return name, nil
}

func validateAddMemberInput(in addMemberInput) (string, string, error) {
	if in.Email == nil || strings.TrimSpace(*in.Email) == "" {
		return "", "", errors.New("email is required")
	}
	email := strings.TrimSpace(*in.Email)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", "", errors.New("email must be a valid email address")
	}

	role := store.RoleMember
	if in.Role != nil && strings.TrimSpace(*in.Role) != "" {
		role = strings.TrimSpace(*in.Role)
	}
	if _, valid := householdRoles[role]; !valid {
		return "", "", errors.New("role must be one of owner, admin, member")
	}
	return email, role, nil
}

func householdNotFound(c *gin.Context) {
	response.Error(c, http.StatusNotFound, "NOT_FOUND", "household not found")
}

func householdStoreError(c *gin.Context, err error, message string) {
	switch {
	case errors.Is(err, store.ErrHouseholdNotFound):
		householdNotFound(c)
	case errors.Is(err, store.ErrNotHouseholdMember):
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "not a member of this household")
	case errors.Is(err, store.ErrHouseholdHasAccounts):
		response.Error(c, http.StatusConflict, "CONFLICT",
			"household cannot be deleted while it still owns shared accounts")
	case errors.Is(err, store.ErrUserNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND",
			"no user found with that email — they must sign in first")
	case errors.Is(err, store.ErrMemberAlreadyExists):
		response.Error(c, http.StatusConflict, "CONFLICT",
			"user is already a member of this household")
	case errors.Is(err, store.ErrMemberNotFound):
		response.Error(c, http.StatusNotFound, "NOT_FOUND", "household member not found")
	case errors.Is(err, store.ErrLastHouseholdOwner):
		response.Error(c, http.StatusConflict, "CONFLICT",
			"household must have at least one owner")
	default:
		_ = c.Error(err)
		response.Error(c, http.StatusInternalServerError, "INTERNAL", message)
	}
}
