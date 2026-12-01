// Package auth verifies Supabase-issued JWTs. It fetches the project's JWKS
// (asymmetric signing keys, the default) and keeps the legacy HS256 project
// secret as a fallback (see decisions.md → JWT verification).
package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims are the identity fields the API needs from a verified token.
type Claims struct {
	Subject     string
	Email       string
	DisplayName string
}

// VerifierConfig configures a Verifier.
type VerifierConfig struct {
	// Issuer must match the token `iss` (for local Supabase usually ends in
	// /auth/v1).
	Issuer string
	// Audience must be present in the token `aud` claim (Supabase: authenticated).
	Audience string
	// JWKSURL is the project's JSON Web Key Set endpoint.
	JWKSURL string
	// HS256Secret enables the legacy shared-secret fallback when non-empty.
	HS256Secret string
	// HTTPClient fetches the JWKS. Optional; defaults to a 10s-timeout client.
	HTTPClient *http.Client
	// CacheTTL controls how long fetched keys are reused. Optional; default 15m.
	CacheTTL time.Duration
}

// ErrInvalidToken is returned for any token that cannot be authenticated.
var ErrInvalidToken = errors.New("invalid token")

// Verifier validates tokens and exposes their identity claims.
type Verifier struct {
	issuer      string
	audience    string
	jwksURL     string
	hs256Secret []byte
	client      *http.Client
	cacheTTL    time.Duration

	// mu guards the key cache; a refresh happens under the lock so concurrent
	// requests do not stampede the JWKS endpoint.
	mu        sync.Mutex
	keys      map[string]any
	fetchedAt time.Time
}

// NewVerifier validates the configuration and returns a verifier.
func NewVerifier(cfg VerifierConfig) (*Verifier, error) {
	cfg.Issuer = strings.TrimRight(strings.TrimSpace(cfg.Issuer), "/")
	if cfg.Issuer == "" {
		return nil, errors.New("auth: issuer is required")
	}
	if strings.TrimSpace(cfg.Audience) == "" {
		return nil, errors.New("auth: audience is required")
	}
	if cfg.JWKSURL == "" && cfg.HS256Secret == "" {
		return nil, errors.New("auth: either a JWKS URL or an HS256 secret is required")
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 10 * time.Second}
	}
	if cfg.CacheTTL <= 0 {
		cfg.CacheTTL = 15 * time.Minute
	}

	return &Verifier{
		issuer:      cfg.Issuer,
		audience:    cfg.Audience,
		jwksURL:     cfg.JWKSURL,
		hs256Secret: []byte(cfg.HS256Secret),
		client:      cfg.HTTPClient,
		cacheTTL:    cfg.CacheTTL,
		keys:        make(map[string]any),
	}, nil
}

// Verify parses raw and returns its claims. Any failure wraps ErrInvalidToken.
func (v *Verifier) Verify(ctx context.Context, raw string) (Claims, error) {
	if strings.TrimSpace(raw) == "" {
		return Claims{}, fmt.Errorf("%w: empty token", ErrInvalidToken)
	}

	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"RS256", "RS384", "RS512", "ES256", "ES384", "ES512", "HS256"}),
		jwt.WithIssuer(v.issuer),
		jwt.WithAudience(v.audience),
		jwt.WithExpirationRequired(),
		jwt.WithLeeway(30*time.Second),
	)

	token, err := parser.ParseWithClaims(raw, jwt.MapClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() == jwt.SigningMethodHS256.Alg() {
			if len(v.hs256Secret) == 0 {
				return nil, errors.New("HS256 tokens are not configured")
			}
			return v.hs256Secret, nil
		}
		kid, _ := t.Header["kid"].(string)
		return v.key(ctx, kid)
	})
	if err != nil {
		return Claims{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	if !token.Valid {
		return Claims{}, fmt.Errorf("%w: token is not valid", ErrInvalidToken)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, fmt.Errorf("%w: unexpected claims type", ErrInvalidToken)
	}

	subject, _ := claims["sub"].(string)
	if subject == "" {
		return Claims{}, fmt.Errorf("%w: missing sub", ErrInvalidToken)
	}
	email, _ := claims["email"].(string)
	if email == "" {
		return Claims{}, fmt.Errorf("%w: missing email", ErrInvalidToken)
	}

	return Claims{
		Subject:     subject,
		Email:       email,
		DisplayName: displayName(claims, email),
	}, nil
}

// key returns the public key for kid, refreshing the cache when it is missing
// or stale. On a refresh failure a previously cached key is still usable.
func (v *Verifier) key(ctx context.Context, kid string) (any, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	fresh := len(v.keys) > 0 && time.Since(v.fetchedAt) < v.cacheTTL
	if fresh {
		if k, ok := v.keys[kid]; ok {
			return k, nil
		}
		// Unknown kid may be a key rotation: fall through and refetch.
	}

	if err := v.fetchLocked(ctx); err != nil {
		if k, ok := v.keys[kid]; ok {
			return k, nil
		}
		return nil, err
	}

	if k, ok := v.keys[kid]; ok {
		return k, nil
	}
	// Tolerate tokens without a kid when the set contains exactly one key.
	if kid == "" && len(v.keys) == 1 {
		for _, k := range v.keys {
			return k, nil
		}
	}
	return nil, fmt.Errorf("unknown signing key %q", kid)
}

func (v *Verifier) fetchLocked(ctx context.Context) error {
	if v.jwksURL == "" {
		return errors.New("no JWKS URL configured")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.jwksURL, nil)
	if err != nil {
		return fmt.Errorf("build JWKS request: %w", err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch JWKS: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch JWKS: status %d", resp.StatusCode)
	}

	var set jwks
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&set); err != nil {
		return fmt.Errorf("decode JWKS: %w", err)
	}

	keys := make(map[string]any, len(set.Keys))
	for _, k := range set.Keys {
		pub, err := k.publicKey()
		if err != nil {
			return fmt.Errorf("parse JWKS key %q: %w", k.Kid, err)
		}
		keys[k.Kid] = pub
	}
	if len(keys) == 0 {
		return errors.New("JWKS contains no usable keys")
	}

	v.keys = keys
	v.fetchedAt = time.Now()
	return nil
}

func displayName(claims jwt.MapClaims, email string) string {
	if meta, ok := claims["user_metadata"].(map[string]any); ok {
		for _, field := range []string{"full_name", "name", "display_name", "preferred_username"} {
			if s, ok := meta[field].(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	if at := strings.IndexByte(email, '@'); at > 0 {
		return email[:at]
	}
	return ""
}

type jwks struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`

	// RSA
	N string `json:"n"`
	E string `json:"e"`

	// EC
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
}

func (k jwk) publicKey() (any, error) {
	if k.Use != "" && k.Use != "sig" {
		return nil, fmt.Errorf("unsupported key use %q", k.Use)
	}

	switch k.Kty {
	case "RSA":
		n, err := decodeBigInt(k.N)
		if err != nil {
			return nil, fmt.Errorf("n: %w", err)
		}
		e, err := decodeBigInt(k.E)
		if err != nil {
			return nil, fmt.Errorf("e: %w", err)
		}
		return &rsa.PublicKey{N: n, E: int(e.Int64())}, nil

	case "EC":
		curve, err := curveFor(k.Crv)
		if err != nil {
			return nil, err
		}
		size := (curve.Params().BitSize + 7) / 8
		x, err := decodeFixed(k.X, size)
		if err != nil {
			return nil, fmt.Errorf("x: %w", err)
		}
		y, err := decodeFixed(k.Y, size)
		if err != nil {
			return nil, fmt.Errorf("y: %w", err)
		}
		// SEC 1 uncompressed point: 0x04 || X || Y.
		point := make([]byte, 0, 1+2*size)
		point = append(point, 0x04)
		point = append(point, x...)
		point = append(point, y...)
		return ecdsa.ParseUncompressedPublicKey(curve, point)

	default:
		return nil, fmt.Errorf("unsupported key type %q", k.Kty)
	}
}

func curveFor(name string) (elliptic.Curve, error) {
	switch name {
	case "P-256":
		return elliptic.P256(), nil
	case "P-384":
		return elliptic.P384(), nil
	case "P-521":
		return elliptic.P521(), nil
	default:
		return nil, fmt.Errorf("unsupported curve %q", name)
	}
}

func decodeBigInt(s string) (*big.Int, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	return new(big.Int).SetBytes(b), nil
}

func decodeFixed(s string, size int) ([]byte, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	if len(b) > size {
		return nil, fmt.Errorf("expected at most %d bytes, got %d", size, len(b))
	}
	out := make([]byte, size)
	copy(out[size-len(b):], b)
	return out, nil
}
