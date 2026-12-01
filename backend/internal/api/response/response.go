// Package response writes the shared JSON envelopes used by the API
// (see docs/assets/api.md).
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorBody is the payload of the error envelope.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Error replies with the standard error envelope:
//
//	{ "error": { "code": "VALIDATION_ERROR", "message": "..." } }
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": ErrorBody{Code: code, Message: message}})
}

// NotFound is the default NoRoute handler.
func NotFound(c *gin.Context) {
	Error(c, http.StatusNotFound, "NOT_FOUND", "route not found")
}

// MethodNotAllowed is the default NoMethod handler.
func MethodNotAllowed(c *gin.Context) {
	Error(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
}
