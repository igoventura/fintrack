package handler

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/openfinance"
	"github.com/igoventura/fintrack/backend/internal/openfinance/malvo"
	"github.com/igoventura/fintrack/backend/internal/openfinance/mock"
	"github.com/igoventura/fintrack/backend/internal/store"
)

type fakeConnectionStore struct {
	conns map[string]store.Connection
}

func newFakeConnectionStore() *fakeConnectionStore {
	return &fakeConnectionStore{conns: map[string]store.Connection{}}
}

func (f *fakeConnectionStore) ListConnections(_ context.Context, userID string, _, _ int) ([]store.Connection, int64, error) {
	out := make([]store.Connection, 0)
	for _, c := range f.conns {
		if c.UserID == userID {
			out = append(out, c)
		}
	}
	return out, int64(len(out)), nil
}

func (f *fakeConnectionStore) GetConnection(_ context.Context, userID, id string) (store.Connection, error) {
	c, ok := f.conns[id]
	if !ok || c.UserID != userID {
		return store.Connection{}, store.ErrConnectionNotFound
	}
	return c, nil
}

func (f *fakeConnectionStore) GetConnectionByExternalItemID(_ context.Context, provider, externalItemID string) (store.Connection, error) {
	for _, c := range f.conns {
		if c.Provider == provider && c.ExternalItemID == externalItemID {
			return c, nil
		}
	}
	return store.Connection{}, store.ErrConnectionNotFound
}

func (f *fakeConnectionStore) CreateConnection(_ context.Context, fields store.ConnectionCreateFields) (store.Connection, error) {
	for _, c := range f.conns {
		if c.ExternalItemID == fields.ExternalItemID {
			return store.Connection{}, store.ErrConnectionExists
		}
	}
	ownerType, ownerUserID, ownerHouseholdID := fields.Scope.OwnerColumns()
	conn := store.Connection{
		ID:               "11111111-1111-4111-8111-111111111111",
		UserID:           fields.UserID,
		Provider:         fields.Provider,
		ExternalItemID:   fields.ExternalItemID,
		InstitutionName:  fields.InstitutionName,
		OwnerType:        ownerType,
		OwnerUserID:      ownerUserID,
		OwnerHouseholdID: ownerHouseholdID,
		Status:           store.ConnectionStatusSyncing,
	}
	f.conns[conn.ID] = conn
	return conn, nil
}

func (f *fakeConnectionStore) DisconnectConnection(_ context.Context, userID, id string) (store.Connection, error) {
	c, ok := f.conns[id]
	if !ok || c.UserID != userID {
		return store.Connection{}, store.ErrConnectionNotFound
	}
	now := time.Now().UTC()
	c.Status = store.ConnectionStatusDisconnected
	c.DisconnectedAt = &now
	f.conns[id] = c
	return c, nil
}

type fakeSyncer struct {
	provider  openfinance.Provider
	syncCalls int
}

func (s *fakeSyncer) Provider() openfinance.Provider { return s.provider }

func (s *fakeSyncer) SyncConnection(_ context.Context, conn store.Connection) (store.Connection, openfinance.SyncResult, error) {
	s.syncCalls++
	now := time.Now().UTC()
	conn.Status = store.ConnectionStatusConnected
	conn.LastSyncedAt = &now
	return conn, openfinance.SyncResult{Accounts: 2, Transactions: 4, Investments: 2}, nil
}

type fakeInvestmentStore struct {
	items []store.Investment
}

func (f *fakeInvestmentStore) ListInvestments(_ context.Context, scope store.OwnerScope, _, _ int) ([]store.Investment, int64, error) {
	out := make([]store.Investment, 0)
	for _, inv := range f.items {
		if inv.OwnerType != scope.OwnerType {
			continue
		}
		if scope.OwnerType == store.OwnerTypeUser && inv.OwnerUserID != nil && *inv.OwnerUserID == scope.OwnerID {
			out = append(out, inv)
		}
		if scope.OwnerType == store.OwnerTypeHousehold && inv.OwnerHouseholdID != nil && *inv.OwnerHouseholdID == scope.OwnerID {
			out = append(out, inv)
		}
	}
	return out, int64(len(out)), nil
}

func TestGetConnectionProvider(t *testing.T) {
	gin.SetMode(gin.TestMode)
	user := store.User{ID: "00000000-0000-4000-8000-000000000001", Email: "igo@example.com"}
	syncer := &fakeSyncer{provider: mock.New()}

	authed := gin.New()
	authed.Use(func(c *gin.Context) {
		c.Set(middleware.ContextKeyUser, user)
		c.Set(middleware.ContextKeyUserID, user.ID)
		c.Next()
	})
	authed.GET("/connections/provider", GetConnectionProvider(syncer))

	w := httptest.NewRecorder()
	authed.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/connections/provider", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("provider status = %d, want 200", w.Code)
	}
	var body struct {
		Provider string `json:"provider"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Provider != "mock" {
		t.Fatalf("provider = %q, want mock", body.Provider)
	}

	anon := gin.New()
	anon.GET("/connections/provider", GetConnectionProvider(syncer))
	w = httptest.NewRecorder()
	anon.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/connections/provider", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous provider status = %d, want 401", w.Code)
	}
}

func TestConnectionsLifecycleAndSync(t *testing.T) {
	gin.SetMode(gin.TestMode)
	user := store.User{ID: "00000000-0000-4000-8000-000000000001", Email: "igo@example.com"}
	st := newFakeConnectionStore()
	members := &fakeHouseholdStore{roles: map[string]map[string]string{}}
	syncer := &fakeSyncer{provider: mock.New()}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextKeyUser, user)
		c.Set(middleware.ContextKeyUserID, user.ID)
		c.Next()
	})
	r.POST("/connections/connect-token", CreateConnectToken(syncer))
	r.POST("/connections", CreateConnection(st, members, syncer))
	r.GET("/connections", ListConnections(st))
	r.POST("/connections/:id/sync", SyncConnection(st, syncer))
	r.DELETE("/connections/:id", DisconnectConnection(st, syncer))

	// Connect token
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/connections/connect-token", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("connect-token status = %d, want 200", w.Code)
	}

	// Create connection (triggers initial sync)
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/connections", bytes.NewBufferString(`{"externalItemId":"item-nubank","institutionName":"Nubank"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create connection status = %d, want 201: %s", w.Code, w.Body.String())
	}
	var created store.Connection
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.Status != store.ConnectionStatusConnected || syncer.syncCalls != 1 {
		t.Fatalf("expected connected after initial sync, got %+v (calls=%d)", created, syncer.syncCalls)
	}

	// Manual sync
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/connections/"+created.ID+"/sync", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || syncer.syncCalls != 2 {
		t.Fatalf("manual sync status = %d calls = %d", w.Code, syncer.syncCalls)
	}

	// Disconnect
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodDelete, "/connections/"+created.ID, nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("disconnect status = %d, want 200", w.Code)
	}

	// Sync after disconnect returns 409
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/connections/"+created.ID+"/sync", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusConflict {
		t.Fatalf("sync disconnected status = %d, want 409", w.Code)
	}
}

func TestWebhookSignatureAndSync(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "whsec_handler_test"
	provider := malvo.New(malvo.Config{WebhookSecret: secret})
	st := newFakeConnectionStore()
	uID := "00000000-0000-4000-8000-000000000001"
	st.conns["11111111-1111-4111-8111-111111111111"] = store.Connection{
		ID:             "11111111-1111-4111-8111-111111111111",
		UserID:         uID,
		Provider:       "malvo",
		ExternalItemID: "item-99",
		OwnerType:      store.OwnerTypeUser,
		OwnerUserID:    &uID,
		Status:         store.ConnectionStatusConnected,
	}
	syncer := &fakeSyncer{provider: provider}

	r := gin.New()
	r.POST("/webhooks/malvo", HandleWebhook(st, syncer))

	body := []byte(`{"event":"item/updated","itemId":"item-99"}`)
	ts := "1733060000"
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "." + string(body)))
	sig := hex.EncodeToString(mac.Sum(nil))

	// Invalid signature -> 401
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/malvo", bytes.NewReader(body))
	req.Header.Set("Malvo-Signature", "t="+ts+",v1=0000")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("invalid webhook status = %d, want 401", w.Code)
	}

	// Valid signature -> 200 and triggers sync
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/webhooks/malvo", bytes.NewReader(body))
	req.Header.Set("Malvo-Signature", "t="+ts+",v1="+sig)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || syncer.syncCalls != 1 {
		t.Fatalf("valid webhook status = %d calls = %d", w.Code, syncer.syncCalls)
	}
}

func TestListInvestmentsScopeAuthorization(t *testing.T) {
	gin.SetMode(gin.TestMode)
	user := store.User{ID: "00000000-0000-4000-8000-000000000001"}
	hhID := "00000000-0000-4000-8000-000000000099"
	invStore := &fakeInvestmentStore{
		items: []store.Investment{
			{ID: "i1", Name: "ISUS11", OwnerType: store.OwnerTypeUser, OwnerUserID: &user.ID, Currency: "BRL"},
			{ID: "i2", Name: "CDB Casa", OwnerType: store.OwnerTypeHousehold, OwnerHouseholdID: &hhID, Currency: "BRL"},
		},
	}
	members := &fakeHouseholdStore{roles: map[string]map[string]string{}}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextKeyUser, user)
		c.Set(middleware.ContextKeyUserID, user.ID)
		c.Next()
	})
	r.GET("/investments", ListInvestments(invStore, members))

	// Personal scope -> 1 item
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/investments", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("personal investments status = %d, want 200", w.Code)
	}

	// Household scope for non-member -> 403
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/investments?ownerType=household&ownerId="+hhID, nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("non-member household investments status = %d, want 403", w.Code)
	}
}
