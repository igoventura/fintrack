// Package middleware holds the HTTP middleware shared by every route: request
// id, access logging, and panic recovery. Auth middleware arrives in Part 01.
package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"
)

// HeaderRequestID is the header used to correlate a request across systems.
const HeaderRequestID = "X-Request-Id"

// ContextKeyRequestID is the gin context key holding the request id.
const ContextKeyRequestID = "request_id"

// ContextKeyUserID is the gin context key holding the authenticated user id.
// Set by the auth middleware (Part 01); read by the access log.
const ContextKeyUserID = "user_id"

const maxRequestIDLen = 128

// RequestID assigns an id to every request, reusing a valid inbound
// X-Request-Id header when present so callers can correlate their own logs.
// Malformed or overly long headers are replaced with a fresh generated id.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(HeaderRequestID)
		if !isSafeRequestID(id) {
			id = newID()
		}
		c.Set(ContextKeyRequestID, id)
		c.Header(HeaderRequestID, id)
		c.Next()
	}
}

func isSafeRequestID(id string) bool {
	if id == "" || len(id) > maxRequestIDLen {
		return false
	}
	for i := 0; i < len(id); i++ {
		ch := id[i]
		if ch <= 0x20 || ch >= 0x7f {
			return false
		}
	}
	return true
}

// RequestIDFrom returns the request id stored in the context, if any.
func RequestIDFrom(c *gin.Context) string {
	return c.GetString(ContextKeyRequestID)
}

// UserIDFrom returns the authenticated user id stored in the context, if any.
func UserIDFrom(c *gin.Context) string {
	return c.GetString(ContextKeyUserID)
}

// newID returns a 32-char hex id (128 bits of randomness).
func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(b[:])
}
