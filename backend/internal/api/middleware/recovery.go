package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/response"
)

// Recovery turns a panic into a 500 error envelope and logs the stack.
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	if logger == nil {
		logger = slog.Default()
	}
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				attrs := []any{
					slog.Any("panic", rec),
					slog.String("method", c.Request.Method),
					slog.String("path", c.Request.URL.Path),
					slog.String("request_id", RequestIDFrom(c)),
					slog.String("stack", string(debug.Stack())),
				}
				if uid := UserIDFrom(c); uid != "" {
					attrs = append(attrs, slog.String("user_id", uid))
				}
				logger.Error("panic recovered", attrs...)
				response.Error(c, http.StatusInternalServerError, response.CodeInternal, "unexpected server error")
				c.Abort()
			}
		}()
		c.Next()
	}
}
