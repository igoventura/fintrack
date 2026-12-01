package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/api/response"
	"github.com/igoventura/fintrack/backend/internal/logging"
)

func TestRequestIDGeneratesPassthroughAndSanitizes(t *testing.T) {
	r := gin.New()
	r.Use(middleware.RequestID())
	r.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, middleware.RequestIDFrom(c))
	})

	// Generated when absent.
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, httptest.NewRequest(http.MethodGet, "/ping", nil))
	id1 := w1.Header().Get(middleware.HeaderRequestID)
	if len(id1) != 32 || w1.Body.String() != id1 {
		t.Fatalf("expected 32-char generated id, got header=%q body=%q", id1, w1.Body.String())
	}

	// Reused when valid.
	req2 := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req2.Header.Set(middleware.HeaderRequestID, "req-abc-123")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if got := w2.Header().Get(middleware.HeaderRequestID); got != "req-abc-123" {
		t.Fatalf("expected passthrough id, got %q", got)
	}

	// Replaced when containing whitespace/control chars or exceeding 128 chars.
	for _, bad := range []string{"bad id with spaces", "bad\nid", strings.Repeat("a", 129)} {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		req.Header.Set(middleware.HeaderRequestID, bad)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		got := w.Header().Get(middleware.HeaderRequestID)
		if got == bad || len(got) != 32 {
			t.Fatalf("expected malformed id %q to be replaced, got %q", bad, got)
		}
	}
}

func TestAccessLogIncludesRequestIDAndPropagatesContextLogger(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.AccessLog(logger))
	r.GET("/ok", func(c *gin.Context) {
		logging.FromContext(c.Request.Context()).Info("handler-event")
		c.Status(http.StatusOK)
	})
	r.GET("/bad", func(c *gin.Context) {
		response.Error(c, http.StatusBadRequest, response.CodeValidation, "nope")
	})

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req.Header.Set(middleware.HeaderRequestID, "trace-42")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 JSON log lines, got %d: %s", len(lines), buf.String())
	}

	var handlerRec, accessRec map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &handlerRec); err != nil {
		t.Fatalf("unmarshal handler log: %v", err)
	}
	if handlerRec["msg"] != "handler-event" || handlerRec["request_id"] != "trace-42" {
		t.Fatalf("expected request_id on context logger, got %+v", handlerRec)
	}

	if err := json.Unmarshal([]byte(lines[1]), &accessRec); err != nil {
		t.Fatalf("unmarshal access log: %v", err)
	}
	if accessRec["msg"] != "request" || accessRec["request_id"] != "trace-42" || accessRec["level"] != "INFO" {
		t.Fatalf("unexpected access log: %+v", accessRec)
	}

	// 4xx logs at WARN level.
	buf.Reset()
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/bad", nil))
	var warnRec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &warnRec); err != nil {
		t.Fatalf("unmarshal warn log: %v", err)
	}
	if warnRec["level"] != "WARN" || warnRec["status"] != float64(http.StatusBadRequest) {
		t.Fatalf("expected WARN 400 log, got %+v", warnRec)
	}
}

func TestRecoveryReturnsStandardErrorEnvelopeAndLogsRequestID(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.Recovery(logger))
	r.GET("/boom", func(_ *gin.Context) {
		panic("kaboom")
	})

	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	req.Header.Set(middleware.HeaderRequestID, "panic-req-1")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	var body struct {
		Error response.ErrorBody `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	if body.Error.Code != response.CodeInternal {
		t.Fatalf("expected error code %q, got %q", response.CodeInternal, body.Error.Code)
	}

	var logRec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &logRec); err != nil {
		t.Fatalf("unmarshal recovery log: %v", err)
	}
	if logRec["request_id"] != "panic-req-1" || logRec["msg"] != "panic recovered" {
		t.Fatalf("unexpected recovery log: %+v", logRec)
	}
}
