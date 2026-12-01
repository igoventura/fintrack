package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/igoventura/fintrack/backend/internal/api"
	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/auth"
	"github.com/igoventura/fintrack/backend/internal/openfinance"
	openfinancemock "github.com/igoventura/fintrack/backend/internal/openfinance/mock"
	"github.com/igoventura/fintrack/backend/internal/reconcile"
	"github.com/igoventura/fintrack/backend/internal/store"
	"github.com/igoventura/fintrack/backend/migrations"
)

// tokenUserVerifier maps bearer tokens directly to test user identities for
// full-stack HTTP + Postgres integration testing without requiring an external
// JWKS server.
type tokenUserVerifier struct {
	tokens map[string]auth.Claims
}

func (v tokenUserVerifier) Verify(_ context.Context, raw string) (auth.Claims, error) {
	claims, ok := v.tokens[raw]
	if !ok {
		return auth.Claims{}, auth.ErrInvalidToken
	}
	return claims, nil
}

func TestAPIPostgresIntegration(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set TEST_DATABASE_URL to run full API + Postgres integration test")
	}

	ctx := context.Background()
	db, err := store.Open(ctx, dbURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(ctx, migrations.FS); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	verifier := tokenUserVerifier{
		tokens: map[string]auth.Claims{
			"tok-alice": {Subject: "sub-it-alice", Email: "alice-it@example.com", DisplayName: "Alice"},
			"tok-bob":   {Subject: "sub-it-bob", Email: "bob-it@example.com", DisplayName: "Bob"},
		},
	}

	reconciler := reconcile.NewEngine(db, reconcile.Config{})
	syncer := openfinance.NewSyncService(openfinancemock.New(), db).WithReconciler(reconciler)

	router := api.NewRouter(api.RouterConfig{
		Logger:         slog.New(slog.NewTextHandler(io.Discard, nil)),
		StartedAt:      time.Now().UTC(),
		AuthMiddleware: middleware.Auth(verifier, db),
		Accounts:       db,
		Transactions:   db,
		Categories:     db,
		Transfers:      db,
		Households:     db,
		Connections:    db,
		Investments:    db,
		Syncer:         syncer,
		Reconcile:      db,
	})

	do := func(token, method, path string, payload any) *httptest.ResponseRecorder {
		t.Helper()
		var body io.Reader
		if payload != nil {
			b, err := json.Marshal(payload)
			if err != nil {
				t.Fatalf("marshal %s %s: %v", method, path, err)
			}
			body = bytes.NewReader(b)
		}
		req := httptest.NewRequest(method, path, body)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		req.Header.Set(middleware.HeaderRequestID, "it-req-1")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if got := w.Header().Get(middleware.HeaderRequestID); got != "it-req-1" {
			t.Fatalf("%s %s: expected X-Request-Id it-req-1, got %q", method, path, got)
		}
		return w
	}

	// 1. Health + unauthenticated guard + /me provisioning for Alice and Bob.
	if w := do("", http.MethodGet, "/api/health", nil); w.Code != http.StatusOK {
		t.Fatalf("health: status %d body %s", w.Code, w.Body.String())
	}
	if w := do("", http.MethodGet, "/api/v1/me", nil); w.Code != http.StatusUnauthorized {
		t.Fatalf("unauth /me: status %d", w.Code)
	}
	if w := do("tok-alice", http.MethodGet, "/api/v1/me", nil); w.Code != http.StatusOK {
		t.Fatalf("alice /me: status %d body %s", w.Code, w.Body.String())
	}
	if w := do("tok-bob", http.MethodGet, "/api/v1/me", nil); w.Code != http.StatusOK {
		t.Fatalf("bob /me: status %d body %s", w.Code, w.Body.String())
	}

	// 2. Accounts CRUD + pagination + foreign isolation (404).
	w := do("tok-alice", http.MethodPost, "/api/v1/accounts", map[string]any{
		"name": "Checking", "type": "checking", "currency": "BRL", "balance": 100000,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create checking: %d %s", w.Code, w.Body.String())
	}
	var checking store.Account
	_ = json.Unmarshal(w.Body.Bytes(), &checking)

	w = do("tok-alice", http.MethodPost, "/api/v1/accounts", map[string]any{
		"name": "Savings", "type": "savings", "currency": "BRL", "balance": 50000,
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create savings: %d %s", w.Code, w.Body.String())
	}
	var savings store.Account
	_ = json.Unmarshal(w.Body.Bytes(), &savings)

	// Bob cannot read Alice's personal account (404, non-enumerable).
	if w := do("tok-bob", http.MethodGet, "/api/v1/accounts/"+checking.ID, nil); w.Code != http.StatusNotFound {
		t.Fatalf("bob foreign personal account: expected 404, got %d", w.Code)
	}

	// Pagination: limit=1&offset=0 returns 1 item with total>=2.
	w = do("tok-alice", http.MethodGet, "/api/v1/accounts?limit=1&offset=0", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("list accounts: %d %s", w.Code, w.Body.String())
	}
	var accList struct {
		Data []store.Account `json:"data"`
		Meta struct {
			Limit  int   `json:"limit"`
			Offset int   `json:"offset"`
			Total  int64 `json:"total"`
		} `json:"meta"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &accList)
	if len(accList.Data) != 1 || accList.Meta.Limit != 1 || accList.Meta.Total < 2 {
		t.Fatalf("unexpected paginated accounts: len=%d meta=%+v", len(accList.Data), accList.Meta)
	}

	// 3. Categories + Transactions + Transfers (atomic create, 409 on direct leg patch, delete pair).
	w = do("tok-alice", http.MethodPost, "/api/v1/categories", map[string]any{"name": "Groceries"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create category: %d %s", w.Code, w.Body.String())
	}
	var cat store.Category
	_ = json.Unmarshal(w.Body.Bytes(), &cat)

	w = do("tok-alice", http.MethodPost, "/api/v1/transactions", map[string]any{
		"accountId":   checking.ID,
		"amount":      -12550,
		"date":        "2026-11-20",
		"description": "Supermarket",
		"categoryId":  cat.ID,
		"type":        "expense",
		"status":      "posted",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create tx: %d %s", w.Code, w.Body.String())
	}

	w = do("tok-alice", http.MethodPost, "/api/v1/transfers", map[string]any{
		"fromAccountId": checking.ID,
		"toAccountId":   savings.ID,
		"amount":        25000,
		"currency":      "BRL",
		"date":          "2026-11-21",
		"description":   "Monthly save",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create transfer: %d %s", w.Code, w.Body.String())
	}
	var xfer store.Transfer
	_ = json.Unmarshal(w.Body.Bytes(), &xfer)

	// Patching a transfer leg directly must return 409 CONFLICT.
	if w := do("tok-alice", http.MethodPatch, "/api/v1/transactions/"+xfer.FromTransactionID, map[string]any{
		"description": "illegal edit",
	}); w.Code != http.StatusConflict {
		t.Fatalf("patch transfer leg: expected 409, got %d %s", w.Code, w.Body.String())
	}

	if w := do("tok-alice", http.MethodDelete, "/api/v1/transfers/"+xfer.ID, nil); w.Code != http.StatusNoContent {
		t.Fatalf("delete transfer: expected 204, got %d %s", w.Code, w.Body.String())
	}

	// 4. Household creation, member role enforcement, and 409 delete guard.
	w = do("tok-alice", http.MethodPost, "/api/v1/households", map[string]any{"name": "Casa"})
	if w.Code != http.StatusCreated {
		t.Fatalf("create household: %d %s", w.Code, w.Body.String())
	}
	var hh store.Household
	_ = json.Unmarshal(w.Body.Bytes(), &hh)

	// Bob is not a member yet -> 403.
	if w := do("tok-bob", http.MethodGet, "/api/v1/households/"+hh.ID, nil); w.Code != http.StatusForbidden {
		t.Fatalf("bob non-member household: expected 403, got %d", w.Code)
	}

	// Alice adds Bob as member.
	if w := do("tok-alice", http.MethodPost, "/api/v1/households/"+hh.ID+"/members", map[string]any{
		"email": "bob-it@example.com", "role": "member",
	}); w.Code != http.StatusCreated {
		t.Fatalf("add bob: %d %s", w.Code, w.Body.String())
	}

	// Bob (member) cannot create shared accounts -> 403.
	if w := do("tok-bob", http.MethodPost, "/api/v1/accounts", map[string]any{
		"name": "Shared", "type": "checking", "currency": "BRL",
		"ownerType": "household", "ownerHouseholdId": hh.ID,
	}); w.Code != http.StatusForbidden {
		t.Fatalf("bob member create shared account: expected 403, got %d", w.Code)
	}

	// Alice (owner) creates shared account -> household delete blocked with 409.
	if w := do("tok-alice", http.MethodPost, "/api/v1/accounts", map[string]any{
		"name": "Shared", "type": "checking", "currency": "BRL",
		"ownerType": "household", "ownerHouseholdId": hh.ID,
	}); w.Code != http.StatusCreated {
		t.Fatalf("alice create shared account: %d %s", w.Code, w.Body.String())
	}
	if w := do("tok-alice", http.MethodDelete, "/api/v1/households/"+hh.ID, nil); w.Code != http.StatusConflict {
		t.Fatalf("delete household with active account: expected 409, got %d", w.Code)
	}

	// 5. Open finance mock connect + sync + investments + reconciliation endpoints.
	if w := do("tok-alice", http.MethodPost, "/api/v1/connections/connect-token", nil); w.Code != http.StatusOK {
		t.Fatalf("connect-token: %d %s", w.Code, w.Body.String())
	}
	w = do("tok-alice", http.MethodPost, "/api/v1/connections", map[string]any{
		"externalItemId": "mock-it-item-1",
	})
	if w.Code != http.StatusCreated {
		t.Fatalf("create connection: %d %s", w.Code, w.Body.String())
	}
	if w := do("tok-alice", http.MethodGet, "/api/v1/investments", nil); w.Code != http.StatusOK {
		t.Fatalf("list investments: %d %s", w.Code, w.Body.String())
	}
	if w := do("tok-alice", http.MethodGet, "/api/v1/reconcile/unmatched", nil); w.Code != http.StatusOK {
		t.Fatalf("reconcile unmatched: %d %s", w.Code, w.Body.String())
	}

	// 6. Verify key query indexes exist in pg_indexes and Postgres accepts EXPLAIN on hot queries.
	for _, idx := range []string{
		"accounts_owner_user_idx",
		"accounts_owner_household_idx",
		"transactions_account_active_date_idx",
		"reconciliation_matches_synced_final_idx",
		"reconciliation_matches_manual_idx",
	} {
		var exists bool
		err := db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname = 'public' AND indexname = $1)`,
			idx,
		).Scan(&exists)
		if err != nil || !exists {
			t.Fatalf("expected index %q to exist (err=%v)", idx, err)
		}
	}

	rows, err := db.Pool().Query(ctx,
		`EXPLAIN SELECT id, amount, date FROM transactions WHERE account_id = $1 AND deleted_at IS NULL ORDER BY date DESC, created_at DESC LIMIT 50`,
		checking.ID,
	)
	if err != nil {
		t.Fatalf("EXPLAIN hot transaction query: %v", err)
	}
	defer rows.Close()
	var planLines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan EXPLAIN: %v", err)
		}
		planLines = append(planLines, line)
	}
	if len(planLines) == 0 || !strings.Contains(strings.Join(planLines, "\n"), "transactions") {
		t.Fatalf("unexpected EXPLAIN output: %v", planLines)
	}
}
