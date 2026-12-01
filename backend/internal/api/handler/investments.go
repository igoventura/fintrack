package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/store"
)

// InvestmentStore is the read-only persistence contract used by investment handlers.
type InvestmentStore interface {
	ListInvestments(ctx context.Context, scope store.OwnerScope, limit, offset int) ([]store.Investment, int64, error)
}

// ListInvestments handles GET /api/v1/investments.
func ListInvestments(st InvestmentStore, members MembershipStore) gin.HandlerFunc {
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

		investments, total, err := st.ListInvestments(c.Request.Context(), scope, limit, offset)
		if err != nil {
			_ = c.Error(err)
			response.Error(c, http.StatusInternalServerError, "INTERNAL", "failed to list investments")
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": investments,
			"meta": gin.H{
				"limit":  limit,
				"offset": offset,
				"total":  total,
			},
		})
	}
}
