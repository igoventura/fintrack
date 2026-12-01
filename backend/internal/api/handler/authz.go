package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/store"
)

// MembershipStore resolves a caller's role in a household. It backs the
// authorization layer for every tenant-scoped endpoint.
type MembershipStore interface {
	GetHouseholdRole(ctx context.Context, householdID, userID string) (string, error)
}

// resolveListScope parses optional ?ownerType & ?ownerId query params and
// verifies the caller has read access to the resolved scope.
func resolveListScope(c *gin.Context, user store.User, members MembershipStore) (store.OwnerScope, bool) {
	ownerType := strings.TrimSpace(c.DefaultQuery("ownerType", store.OwnerTypeUser))
	ownerID := strings.TrimSpace(c.Query("ownerId"))

	switch ownerType {
	case store.OwnerTypeUser:
		if ownerID != "" && ownerID != user.ID {
			response.Error(c, http.StatusForbidden, "FORBIDDEN", "scope not accessible")
			return store.OwnerScope{}, false
		}
		return store.UserScope(user.ID), true

	case store.OwnerTypeHousehold:
		if ownerID == "" || !uuidPattern.MatchString(ownerID) {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"ownerId must be a household UUID when ownerType is household")
			return store.OwnerScope{}, false
		}
		if !requireHouseholdMember(c, members, ownerID, user.ID) {
			return store.OwnerScope{}, false
		}
		return store.HouseholdScope(ownerID), true

	default:
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"ownerType must be user or household")
		return store.OwnerScope{}, false
	}
}

// resolveWriteOwner resolves the target owner scope on POST (existing == nil) or
// PATCH (existing != nil) for accounts and categories, and verifies the caller
// is permitted to manage resources in that destination scope.
func resolveWriteOwner(
	c *gin.Context,
	user store.User,
	existing *store.OwnerScope,
	ownerType *string,
	ownerUserID optionalValue[string],
	ownerHouseholdID optionalValue[string],
	members MembershipStore,
) (store.OwnerScope, bool) {
	hasOwnerPatch := ownerType != nil || ownerUserID.Set || ownerHouseholdID.Set
	if existing != nil && !hasOwnerPatch {
		return *existing, true
	}

	resolvedType := store.OwnerTypeUser
	if existing != nil {
		resolvedType = existing.OwnerType
	}
	if ownerType != nil && strings.TrimSpace(*ownerType) != "" {
		resolvedType = strings.TrimSpace(*ownerType)
	} else if ownerType == nil && ownerHouseholdID.Set && trimmedPtr(ownerHouseholdID.Value) != nil {
		resolvedType = store.OwnerTypeHousehold
	}

	userIDVal := optionalTrimmed(ownerUserID)
	householdIDVal := optionalTrimmed(ownerHouseholdID)

	switch resolvedType {
	case store.OwnerTypeUser:
		if householdIDVal != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"ownerHouseholdId must be empty when ownerType is user")
			return store.OwnerScope{}, false
		}
		targetUserID := user.ID
		if userIDVal != nil {
			if *userIDVal != user.ID {
				response.Error(c, http.StatusForbidden, "FORBIDDEN",
					"cannot assign personal ownership to another user")
				return store.OwnerScope{}, false
			}
			targetUserID = *userIDVal
		}
		return store.UserScope(targetUserID), true

	case store.OwnerTypeHousehold:
		if userIDVal != nil {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"ownerUserId must be empty when ownerType is household")
			return store.OwnerScope{}, false
		}
		var targetHouseholdID string
		switch {
		case householdIDVal != nil:
			targetHouseholdID = *householdIDVal
		case !ownerHouseholdID.Set && existing != nil && existing.OwnerType == store.OwnerTypeHousehold:
			targetHouseholdID = existing.OwnerID
		default:
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"ownerHouseholdId is required when ownerType is household")
			return store.OwnerScope{}, false
		}
		if !uuidPattern.MatchString(targetHouseholdID) {
			response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
				"ownerHouseholdId must be a UUID")
			return store.OwnerScope{}, false
		}
		if !requireHouseholdManager(c, members, targetHouseholdID, user.ID) {
			return store.OwnerScope{}, false
		}
		return store.HouseholdScope(targetHouseholdID), true

	default:
		response.Error(c, http.StatusBadRequest, "VALIDATION_ERROR",
			"ownerType must be user or household")
		return store.OwnerScope{}, false
	}
}

// authorizeRead verifies the caller may read a resource owned by scope.
// Foreign personal rows reply via notFound (404) so existence is not leaked;
// shared household rows reply 403 for non-members.
func authorizeRead(
	c *gin.Context, userID string, scope store.OwnerScope,
	members MembershipStore, notFound func(*gin.Context),
) bool {
	if scope.OwnerType == store.OwnerTypeUser {
		if scope.OwnerID == userID {
			return true
		}
		notFound(c)
		return false
	}
	return requireHouseholdMember(c, members, scope.OwnerID, userID)
}

// authorizeTxWrite verifies the caller may create/edit/delete transactions or
// transfers on an account owned by scope. Household members (all roles) may
// write transactions on shared accounts per architecture §Authorization.
func authorizeTxWrite(
	c *gin.Context, userID string, scope store.OwnerScope,
	members MembershipStore, notFound func(*gin.Context),
) bool {
	return authorizeRead(c, userID, scope, members, notFound)
}

// authorizeManage verifies the caller may create/edit/delete accounts or
// categories owned by scope (personal owner, or household owner/admin).
func authorizeManage(
	c *gin.Context, userID string, scope store.OwnerScope,
	members MembershipStore, notFound func(*gin.Context),
) bool {
	if scope.OwnerType == store.OwnerTypeUser {
		if scope.OwnerID == userID {
			return true
		}
		notFound(c)
		return false
	}
	return requireHouseholdManager(c, members, scope.OwnerID, userID)
}

// canAccessScope reports whether userID has read/tx-write access to scope,
// returning forbidden=true specifically when scope is a household the user does
// not belong to.
func canAccessScope(
	ctx context.Context, userID string, scope store.OwnerScope, members MembershipStore,
) (allowed bool, forbidden bool, err error) {
	if scope.OwnerType == store.OwnerTypeUser {
		return scope.OwnerID == userID, false, nil
	}
	_, err = members.GetHouseholdRole(ctx, scope.OwnerID, userID)
	if errors.Is(err, store.ErrNotHouseholdMember) {
		return false, true, nil
	}
	if err != nil {
		return false, false, err
	}
	return true, false, nil
}

func requireHouseholdMember(c *gin.Context, members MembershipStore, householdID, userID string) bool {
	_, err := members.GetHouseholdRole(c.Request.Context(), householdID, userID)
	if errors.Is(err, store.ErrNotHouseholdMember) {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "not a member of this household")
		return false
	}
	if err != nil {
		_ = c.Error(err)
		response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to verify household membership")
		return false
	}
	return true
}

func requireHouseholdManager(c *gin.Context, members MembershipStore, householdID, userID string) bool {
	role, err := members.GetHouseholdRole(c.Request.Context(), householdID, userID)
	if errors.Is(err, store.ErrNotHouseholdMember) {
		response.Error(c, http.StatusForbidden, "FORBIDDEN", "not a member of this household")
		return false
	}
	if err != nil {
		_ = c.Error(err)
		response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to verify household membership")
		return false
	}
	if role != store.RoleOwner && role != store.RoleAdmin {
		response.Error(c, http.StatusForbidden, "FORBIDDEN",
			"only household owners and admins can perform this action")
		return false
	}
	return true
}

func isManageRole(role string) bool {
	return role == store.RoleOwner || role == store.RoleAdmin
}
