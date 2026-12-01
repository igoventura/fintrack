package middleware_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/handler"
	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/auth"
	"github.com/igoventura/fintrack/backend/internal/store"
)

type stubVerifier struct {
	claims auth.Claims
	err    error
}

func (s stubVerifier) Verify(context.Context, string) (auth.Claims, error) {
	return s.claims, s.err
}

type stubUsers struct {
	user store.User
	err  error

	gotSupabaseID string
	gotEmail      string
	gotName       string
}

func (s *stubUsers) EnsureUser(_ context.Context, supabaseID, email, displayName string) (store.User, error) {
	s.gotSupabaseID = supabaseID
	s.gotEmail = email
	s.gotName = displayName
	return s.user, s.err
}

func newEngine(verifier middleware.TokenVerifier, users middleware.UserProvisioner) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.Auth(verifier, users))
	r.GET("/me", handler.Me())
	return r
}

func TestAuthRejectsMissingAndMalformedTokens(t *testing.T) {
	users := &stubUsers{}
	r := newEngine(stubVerifier{err: errors.New("bad token")}, users)

	for _, header := range []string{"", "Bearer", "Basic abc", "Bearer  "} {
		t.Run("header="+header, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/me", nil)
			if header != "" {
				req.Header.Set("Authorization", header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", w.Code)
			}
			if got := w.Header().Get("WWW-Authenticate"); got != "Bearer" {
				t.Errorf("WWW-Authenticate = %q", got)
			}
			var body struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if body.Error.Code != "UNAUTHENTICATED" {
				t.Errorf("error.code = %q", body.Error.Code)
			}
		})
	}
}

func TestAuthRejectsInvalidToken(t *testing.T) {
	users := &stubUsers{}
	r := newEngine(stubVerifier{err: auth.ErrInvalidToken}, users)

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer nope")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", w.Code)
	}
	if users.gotSupabaseID != "" {
		t.Error("provisioner must not be called for an invalid token")
	}
}

func TestAuthProvisionsAndInjectsUser(t *testing.T) {
	users := &stubUsers{user: store.User{
		ID: "u-1", SupabaseID: "sub-1", Email: "igo@example.com", DisplayName: "Igo",
	}}
	r := newEngine(stubVerifier{claims: auth.Claims{
		Subject: "sub-1", Email: "igo@example.com", DisplayName: "Igo",
	}}, users)

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "bearer valid-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", w.Code, w.Body.String())
	}
	if users.gotSupabaseID != "sub-1" || users.gotEmail != "igo@example.com" || users.gotName != "Igo" {
		t.Errorf("provisioned with %q %q %q", users.gotSupabaseID, users.gotEmail, users.gotName)
	}

	var body struct {
		ID          string `json:"id"`
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.ID != "u-1" || body.Email != "igo@example.com" || body.DisplayName != "Igo" {
		t.Errorf("body = %+v", body)
	}
}

func TestAuthProvisioningFailureIsInternalError(t *testing.T) {
	users := &stubUsers{err: errors.New("db down")}
	r := newEngine(stubVerifier{claims: auth.Claims{Subject: "sub-1", Email: "a@b.c"}}, users)

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
}
