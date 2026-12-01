package auth_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/igoventura/fintrack/backend/internal/auth"
)

const (
	testIssuer   = "http://127.0.0.1:54321/auth/v1"
	testAudience = "authenticated"
)

type jwksServer struct {
	mu   sync.Mutex
	keys map[string]*ecdsa.PrivateKey
	hits int
}

func newJWKSServer(t *testing.T) (*jwksServer, *httptest.Server) {
	t.Helper()
	keys := &jwksServer{keys: make(map[string]*ecdsa.PrivateKey)}
	mux := http.NewServeMux()
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, _ *http.Request) {
		keys.mu.Lock()
		defer keys.mu.Unlock()
		keys.hits++
		out := struct {
			Keys []map[string]string `json:"keys"`
		}{}
		for kid, key := range keys.keys {
			encoded, err := key.PublicKey.Bytes()
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			size := (key.Curve.Params().BitSize + 7) / 8
			out.Keys = append(out.Keys, map[string]string{
				"kty": "EC",
				"kid": kid,
				"alg": "ES256",
				"use": "sig",
				"crv": "P-256",
				"x":   base64.RawURLEncoding.EncodeToString(encoded[1 : 1+size]),
				"y":   base64.RawURLEncoding.EncodeToString(encoded[1+size:]),
			})
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return keys, srv
}

func (s *jwksServer) add(t *testing.T, kid string) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	s.mu.Lock()
	s.keys[kid] = key
	s.mu.Unlock()
	return key
}

func (s *jwksServer) set(kid string, key *ecdsa.PrivateKey) {
	s.mu.Lock()
	s.keys = map[string]*ecdsa.PrivateKey{kid: key}
	s.mu.Unlock()
}

func signES256(t *testing.T, key *ecdsa.PrivateKey, kid string, claims jwt.MapClaims) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	if kid != "" {
		token.Header["kid"] = kid
	}
	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func baseClaims() jwt.MapClaims {
	now := time.Now()
	return jwt.MapClaims{
		"iss":   testIssuer,
		"aud":   testAudience,
		"sub":   "user-123",
		"email": "igo@example.com",
		"user_metadata": map[string]any{
			"full_name": "Igo Ventura",
		},
		"iat": now.Unix(),
		"exp": now.Add(time.Hour).Unix(),
	}
}

func newVerifier(t *testing.T, jwksURL, hs256Secret string) *auth.Verifier {
	t.Helper()
	v, err := auth.NewVerifier(auth.VerifierConfig{
		Issuer:      testIssuer,
		Audience:    testAudience,
		JWKSURL:     jwksURL,
		HS256Secret: hs256Secret,
		CacheTTL:    time.Hour,
	})
	if err != nil {
		t.Fatalf("new verifier: %v", err)
	}
	return v
}

func TestVerifyValidES256(t *testing.T) {
	keys, srv := newJWKSServer(t)
	key := keys.add(t, "kid-1")
	v := newVerifier(t, srv.URL+"/jwks", "")

	claims, err := v.Verify(context.Background(), signES256(t, key, "kid-1", baseClaims()))
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if claims.Subject != "user-123" || claims.Email != "igo@example.com" {
		t.Errorf("claims = %+v", claims)
	}
	if claims.DisplayName != "Igo Ventura" {
		t.Errorf("display name = %q, want Igo Ventura", claims.DisplayName)
	}
}

func TestVerifyRejectsBadTokens(t *testing.T) {
	keys, srv := newJWKSServer(t)
	key := keys.add(t, "kid-1")
	other := keys.add(t, "kid-2")
	v := newVerifier(t, srv.URL+"/jwks", "")

	tests := map[string]string{
		"wrong issuer": func() string {
			c := baseClaims()
			c["iss"] = "http://evil.example/auth/v1"
			return signES256(t, key, "kid-1", c)
		}(),
		"wrong audience": func() string {
			c := baseClaims()
			c["aud"] = "service_role"
			return signES256(t, key, "kid-1", c)
		}(),
		"expired": func() string {
			c := baseClaims()
			c["exp"] = time.Now().Add(-2 * time.Minute).Unix()
			return signES256(t, key, "kid-1", c)
		}(),
		"missing email": func() string {
			c := baseClaims()
			delete(c, "email")
			return signES256(t, key, "kid-1", c)
		}(),
		"bad signature":    signES256(t, other, "kid-1", baseClaims()),
		"unknown kid":      signES256(t, other, "kid-unknown", baseClaims()),
		"malformed token":  "not-a-jwt",
		"tampered payload": signES256(t, key, "kid-1", baseClaims()) + "x",
	}

	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := v.Verify(context.Background(), raw)
			if !errors.Is(err, auth.ErrInvalidToken) {
				t.Fatalf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestVerifyRefetchesOnKeyRotation(t *testing.T) {
	keys, srv := newJWKSServer(t)
	first := keys.add(t, "kid-1")
	v := newVerifier(t, srv.URL+"/jwks", "")

	// Warm the cache with kid-1.
	if _, err := v.Verify(context.Background(), signES256(t, first, "kid-1", baseClaims())); err != nil {
		t.Fatalf("warm Verify: %v", err)
	}

	rotated, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	keys.set("kid-2", rotated)

	if _, err := v.Verify(context.Background(), signES256(t, rotated, "kid-2", baseClaims())); err != nil {
		t.Fatalf("Verify after rotation: %v", err)
	}

	keys.mu.Lock()
	hits := keys.hits
	keys.mu.Unlock()
	if hits < 2 {
		t.Errorf("JWKS fetched %d times, want at least 2 after rotation", hits)
	}
}

func TestVerifyHS256Fallback(t *testing.T) {
	const secret = "super-secret-project-key"
	v := newVerifier(t, "", secret)

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, baseClaims())
	raw, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	claims, err := v.Verify(context.Background(), raw)
	if err != nil {
		t.Fatalf("Verify HS256: %v", err)
	}
	if claims.Subject != "user-123" {
		t.Errorf("subject = %q", claims.Subject)
	}

	// HS256 must not be accepted when only a JWKS is configured.
	keys, srv := newJWKSServer(t)
	keys.add(t, "kid-1")
	jwksOnly := newVerifier(t, srv.URL+"/jwks", "")
	if _, err := jwksOnly.Verify(context.Background(), raw); !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestVerifyUnknownKidFetches(t *testing.T) {
	keys, srv := newJWKSServer(t)
	key := keys.add(t, "kid-1")
	v := newVerifier(t, srv.URL+"/jwks", "")

	// Warm the cache with a valid token.
	if _, err := v.Verify(context.Background(), signES256(t, key, "kid-1", baseClaims())); err != nil {
		t.Fatalf("warm Verify: %v", err)
	}

	// New key appears; the cache TTL has not elapsed but the kid is unknown.
	newKey := keys.add(t, "kid-2")
	if _, err := v.Verify(context.Background(), signES256(t, newKey, "kid-2", baseClaims())); err != nil {
		t.Fatalf("Verify new kid: %v", err)
	}
}

func TestNewVerifierRequiresConfig(t *testing.T) {
	if _, err := auth.NewVerifier(auth.VerifierConfig{Audience: "a", JWKSURL: "http://x"}); err == nil {
		t.Error("expected error for missing issuer")
	}
	if _, err := auth.NewVerifier(auth.VerifierConfig{Issuer: "i", JWKSURL: "http://x"}); err == nil {
		t.Error("expected error for missing audience")
	}
	if _, err := auth.NewVerifier(auth.VerifierConfig{Issuer: "i", Audience: "a"}); err == nil {
		t.Error("expected error without JWKS URL or secret")
	}
}
