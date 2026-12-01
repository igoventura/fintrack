package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/igoventura/fintrack/backend/internal/api"
	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/auth"
	"github.com/igoventura/fintrack/backend/internal/openfinance"
	openfinancemock "github.com/igoventura/fintrack/backend/internal/openfinance/mock"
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
}

func (s stubUsers) EnsureUser(context.Context, string, string, string) (store.User, error) {
	return s.user, s.err
}

type stubAccounts struct{}

func (stubAccounts) ListAccounts(context.Context, store.OwnerScope, int, int) ([]store.Account, int64, error) {
	return nil, 0, nil
}

func (stubAccounts) GetAccount(context.Context, string) (store.Account, error) {
	return store.Account{}, store.ErrAccountNotFound
}

func (stubAccounts) CreateAccount(context.Context, store.OwnerScope, store.AccountFields) (store.Account, error) {
	return store.Account{}, nil
}

func (stubAccounts) UpdateAccount(context.Context, string, store.OwnerScope, store.AccountFields) (store.Account, error) {
	return store.Account{}, store.ErrAccountNotFound
}

func (stubAccounts) DeleteAccount(context.Context, string) error {
	return store.ErrAccountNotFound
}

type stubTransactions struct{}

func (stubTransactions) ListTransactions(
	context.Context, store.OwnerScope, store.TransactionQuery,
) ([]store.Transaction, int64, error) {
	return nil, 0, nil
}

func (stubTransactions) ListTransactionTags(context.Context, store.OwnerScope) ([]string, error) {
	return []string{}, nil
}

func (stubTransactions) GetTransaction(context.Context, string) (store.Transaction, store.OwnerScope, error) {
	return store.Transaction{}, store.OwnerScope{}, store.ErrTransactionNotFound
}

func (stubTransactions) CreateTransaction(
	context.Context, string, store.TransactionFields,
) (store.Transaction, error) {
	return store.Transaction{}, nil
}

func (stubTransactions) UpdateTransaction(
	context.Context, string, store.TransactionFields,
) (store.Transaction, error) {
	return store.Transaction{}, store.ErrTransactionNotFound
}

func (stubTransactions) DeleteTransaction(context.Context, string) error {
	return store.ErrTransactionNotFound
}

type stubCategories struct{}

func (stubCategories) ListCategories(context.Context, store.OwnerScope, int, int) ([]store.Category, int64, error) {
	return nil, 0, nil
}

func (stubCategories) GetCategory(context.Context, string) (store.Category, error) {
	return store.Category{}, store.ErrCategoryNotFound
}

func (stubCategories) CreateCategory(
	context.Context, store.OwnerScope, store.CategoryFields,
) (store.Category, error) {
	return store.Category{}, nil
}

func (stubCategories) UpdateCategory(
	context.Context, string, store.OwnerScope, store.CategoryFields,
) (store.Category, error) {
	return store.Category{}, store.ErrCategoryNotFound
}

func (stubCategories) DeleteCategory(context.Context, string) error {
	return store.ErrCategoryNotFound
}

type stubTransfers struct{}

func (stubTransfers) CreateTransfer(
	context.Context, string, store.TransferFields,
) (store.Transfer, error) {
	return store.Transfer{}, nil
}

func (stubTransfers) GetTransferOwners(context.Context, string) ([]store.OwnerScope, error) {
	return nil, store.ErrTransferNotFound
}

func (stubTransfers) DeleteTransfer(context.Context, string) error {
	return store.ErrTransferNotFound
}

type stubHouseholds struct{}

func (stubHouseholds) GetHouseholdRole(context.Context, string, string) (string, error) {
	return "", store.ErrNotHouseholdMember
}

func (stubHouseholds) ListHouseholds(context.Context, string, int, int) ([]store.Household, int64, error) {
	return nil, 0, nil
}

func (stubHouseholds) GetHousehold(context.Context, string) (store.Household, error) {
	return store.Household{}, store.ErrHouseholdNotFound
}

func (stubHouseholds) CreateHousehold(context.Context, string, string) (store.Household, error) {
	return store.Household{}, nil
}

func (stubHouseholds) UpdateHousehold(context.Context, string, string) (store.Household, error) {
	return store.Household{}, store.ErrHouseholdNotFound
}

func (stubHouseholds) DeleteHousehold(context.Context, string) error {
	return store.ErrHouseholdNotFound
}

func (stubHouseholds) ListHouseholdMembers(context.Context, string, int, int) ([]store.HouseholdMember, int64, error) {
	return nil, 0, nil
}

func (stubHouseholds) AddHouseholdMemberByEmail(context.Context, string, string, string) (store.HouseholdMember, error) {
	return store.HouseholdMember{}, store.ErrUserNotFound
}

func (stubHouseholds) UpdateHouseholdMemberRole(context.Context, string, string, string) (store.HouseholdMember, error) {
	return store.HouseholdMember{}, store.ErrMemberNotFound
}

func (stubHouseholds) RemoveHouseholdMember(context.Context, string, string) error {
	return store.ErrMemberNotFound
}

type stubConnections struct{}

func (stubConnections) ListConnections(context.Context, string, int, int) ([]store.Connection, int64, error) {
	return nil, 0, nil
}

func (stubConnections) GetConnection(context.Context, string, string) (store.Connection, error) {
	return store.Connection{}, store.ErrConnectionNotFound
}

func (stubConnections) GetConnectionByExternalItemID(context.Context, string, string) (store.Connection, error) {
	return store.Connection{}, store.ErrConnectionNotFound
}

func (stubConnections) CreateConnection(context.Context, store.ConnectionCreateFields) (store.Connection, error) {
	return store.Connection{}, nil
}

func (stubConnections) DisconnectConnection(context.Context, string, string) (store.Connection, error) {
	return store.Connection{}, store.ErrConnectionNotFound
}

type stubInvestments struct{}

func (stubInvestments) ListInvestments(context.Context, store.OwnerScope, int, int) ([]store.Investment, int64, error) {
	return nil, 0, nil
}

type stubSyncer struct{}

func (stubSyncer) Provider() openfinance.Provider { return openfinancemock.New() }

func (stubSyncer) SyncConnection(_ context.Context, conn store.Connection) (store.Connection, openfinance.SyncResult, error) {
	return conn, openfinance.SyncResult{}, nil
}

type stubReconcile struct{}

func (stubReconcile) ListUnmatchedSynced(context.Context, store.OwnerScope, int, int) ([]store.Transaction, int64, error) {
	return nil, 0, nil
}

func (stubReconcile) ListReconciliationMatches(context.Context, store.OwnerScope, string, int, int) ([]store.ReconciliationMatch, int64, error) {
	return nil, 0, nil
}

func (stubReconcile) GetReconciliationMatch(context.Context, string) (store.ReconciliationMatch, store.OwnerScope, error) {
	return store.ReconciliationMatch{}, store.OwnerScope{}, store.ErrReconcileMatchNotFound
}

func (stubReconcile) ConfirmReconciliationMatch(context.Context, string) (store.ReconciliationMatch, error) {
	return store.ReconciliationMatch{}, store.ErrReconcileMatchNotFound
}

func (stubReconcile) CreateManualMatch(context.Context, string, string) (store.ReconciliationMatch, error) {
	return store.ReconciliationMatch{}, nil
}

func (stubReconcile) IgnoreSyncedTransaction(context.Context, string) (store.ReconciliationMatch, error) {
	return store.ReconciliationMatch{}, nil
}

func (stubReconcile) UnignoreSyncedTransaction(context.Context, string) error {
	return store.ErrReconcileMatchNotFound
}

func (stubReconcile) GetTransaction(context.Context, string) (store.Transaction, store.OwnerScope, error) {
	return store.Transaction{}, store.OwnerScope{}, store.ErrTransactionNotFound
}

func newServer() *httptest.Server {
	return newServerWithAuth(stubVerifier{err: errors.New("unauthenticated")}, stubUsers{})
}

func newServerWithAuth(verifier middleware.TokenVerifier, users middleware.UserProvisioner) *httptest.Server {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return httptest.NewServer(api.NewRouter(api.RouterConfig{
		Logger:         logger,
		StartedAt:      time.Now(),
		AuthMiddleware: middleware.Auth(verifier, users),
		Accounts:       stubAccounts{},
		Transactions:   stubTransactions{},
		Categories:     stubCategories{},
		Transfers:      stubTransfers{},
		Households:     stubHouseholds{},
		Connections:    stubConnections{},
		Investments:    stubInvestments{},
		Syncer:         stubSyncer{},
		Reconcile:      stubReconcile{},
	}))
}

func TestHealth(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	for _, path := range []string{"/health", "/api/health"} {
		t.Run(path, func(t *testing.T) {
			resp, err := http.Get(srv.URL + path)
			if err != nil {
				t.Fatalf("GET %s: %v", path, err)
			}
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != http.StatusOK {
				t.Errorf("GET %s: status = %d, want 200", path, resp.StatusCode)
			}

			var body struct {
				Status string `json:"status"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("GET %s: decode: %v", path, err)
			}
			if body.Status != "ok" {
				t.Errorf("GET %s: status = %q, want ok", path, body.Status)
			}
			if resp.Header.Get("X-Request-Id") == "" {
				t.Errorf("GET %s: missing X-Request-Id header", path)
			}
		})
	}
}

func TestUnknownRouteReturnsErrorEnvelope(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/nope")
	if err != nil {
		t.Fatalf("GET /nope: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Error.Code != "NOT_FOUND" {
		t.Errorf("error.code = %q, want NOT_FOUND", body.Error.Code)
	}
}

func TestMeRequiresAuthentication(t *testing.T) {
	srv := newServer()
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/v1/me")
	if err != nil {
		t.Fatalf("GET /api/v1/me: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}

	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Error.Code != "UNAUTHENTICATED" {
		t.Errorf("error.code = %q, want UNAUTHENTICATED", body.Error.Code)
	}
}

func TestMeReturnsAuthenticatedUser(t *testing.T) {
	srv := newServerWithAuth(
		stubVerifier{claims: auth.Claims{Subject: "sub-1", Email: "igo@example.com"}},
		stubUsers{user: store.User{ID: "u-1", SupabaseID: "sub-1", Email: "igo@example.com", DisplayName: "Igo"}},
	)
	defer srv.Close()

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/me", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer token")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /api/v1/me: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	var body struct {
		ID          string `json:"id"`
		Email       string `json:"email"`
		DisplayName string `json:"displayName"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.ID != "u-1" || body.Email != "igo@example.com" || body.DisplayName != "Igo" {
		t.Errorf("body = %+v", body)
	}
}
