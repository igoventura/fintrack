// Package response writes the shared JSON envelopes used by the API
// (see docs/assets/api.md).
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Canonical API error codes shared across middleware and handlers.
const (
	CodeValidation       = "VALIDATION_ERROR"
	CodeUnauthenticated  = "UNAUTHENTICATED"
	CodeForbidden        = "FORBIDDEN"
	CodeNotFound         = "NOT_FOUND"
	CodeConflict         = "CONFLICT"
	CodeMethodNotAllowed = "METHOD_NOT_ALLOWED"
	CodeInternal         = "INTERNAL"
)

// ErrorBody is the payload of the error envelope.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ListMeta is the pagination metadata returned by list endpoints.
type ListMeta struct {
	Limit  int   `json:"limit"`
	Offset int   `json:"offset"`
	Total  int64 `json:"total"`
}

// Error replies with the standard error envelope:
//
//	{ "error": { "code": "VALIDATION_ERROR", "message": "..." } }
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": ErrorBody{Code: code, Message: message}})
}

// List replies with the standard paginated list envelope:
//
//	{ "data": [...], "meta": { "limit": 50, "offset": 0, "total": 123 } }
//
// A nil slice is normalized to an empty JSON array so callers never receive null.
func List[T any](c *gin.Context, data []T, limit, offset int, total int64) {
	if data == nil {
		data = make([]T, 0)
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": ListMeta{
			Limit:  limit,
			Offset: offset,
			Total:  total,
		},
	})
}

// NotFound is the default NoRoute handler.
func NotFound(c *gin.Context) {
	Error(c, http.StatusNotFound, CodeNotFound, "route not found")
}

// MethodNotAllowed is the default NoMethod handler.
func MethodNotAllowed(c *gin.Context) {
	Error(c, http.StatusMethodNotAllowed, CodeMethodNotAllowed, "method not allowed")
}
