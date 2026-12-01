package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/store"
)

type fakeReconcileStore struct {
	txs        map[string]store.Transaction
	txScopes   map[string]store.OwnerScope
	matches    map[string]store.ReconciliationMatch
	matchScope map[string]store.OwnerScope
}

func newFakeReconcileStore() *fakeReconcileStore {
	return &fakeReconcileStore{
		txs:        make(map[string]store.Transaction),
		txScopes:   make(map[string]store.OwnerScope),
		matches:    make(map[string]store.ReconciliationMatch),
		matchScope: make(map[string]store.OwnerScope),
	}
}

func (f *fakeReconcileStore) ListUnmatchedSynced(_ context.Context, scope store.OwnerScope, _, _ int) ([]store.Transaction, int64, error) {
	referenced := make(map[string]bool)
	for _, m := range f.matches {
		referenced[m.SyncedTransactionID] = true
	}
	var out []store.Transaction
	for id, tx := range f.txs {
		if f.txScopes[id] == scope && tx.Source == "synced" && tx.Status == "posted" && tx.Type != "transfer" && !referenced[id] {
			out = append(out, tx)
		}
	}
	return out, int64(len(out)), nil
}

func (f *fakeReconcileStore) ListReconciliationMatches(_ context.Context, scope store.OwnerScope, status string, _, _ int) ([]store.ReconciliationMatch, int64, error) {
	var out []store.ReconciliationMatch
	for id, m := range f.matches {
		if f.matchScope[id] != scope {
			continue
		}
		if status != "" && m.Status != status {
			continue
		}
		out = append(out, m)
	}
	return out, int64(len(out)), nil
}

func (f *fakeReconcileStore) GetReconciliationMatch(_ context.Context, id string) (store.ReconciliationMatch, store.OwnerScope, error) {
	m, ok := f.matches[id]
	if !ok {
		return store.ReconciliationMatch{}, store.OwnerScope{}, store.ErrReconcileMatchNotFound
	}
	return m, f.matchScope[id], nil
}

func (f *fakeReconcileStore) ConfirmReconciliationMatch(_ context.Context, id string) (store.ReconciliationMatch, error) {
	m, ok := f.matches[id]
	if !ok {
		return store.ReconciliationMatch{}, store.ErrReconcileMatchNotFound
	}
	if m.Status != store.ReconcileStatusSuggested {
		return store.ReconciliationMatch{}, store.ErrReconcileConflict
	}
	m.Status = store.ReconcileStatusMatched
	f.matches[id] = m
	return m, nil
}

func (f *fakeReconcileStore) CreateManualMatch(_ context.Context, syncedTxID, manualTxID string) (store.ReconciliationMatch, error) {
	for _, m := range f.matches {
		if m.SyncedTransactionID == syncedTxID && (m.Status == store.ReconcileStatusMatched || m.Status == store.ReconcileStatusIgnored) {
			return store.ReconciliationMatch{}, store.ErrReconcileConflict
		}
		if m.ManualTransactionID != nil && *m.ManualTransactionID == manualTxID && m.Status == store.ReconcileStatusMatched {
			return store.ReconciliationMatch{}, store.ErrReconcileConflict
		}
	}
	mid := manualTxID
	st := f.txs[syncedTxID]
	mt := f.txs[manualTxID]
	m := store.ReconciliationMatch{
		ID:                  "44444444-4444-4444-4444-444444444444",
		ManualTransactionID: &mid,
		SyncedTransactionID: syncedTxID,
		Confidence:          1.0,
		Method:              store.ReconcileMethodManual,
		Status:              store.ReconcileStatusMatched,
		Manual:              &mt,
		Synced:              &st,
	}
	f.matches[m.ID] = m
	f.matchScope[m.ID] = f.txScopes[syncedTxID]
	return m, nil
}

func (f *fakeReconcileStore) IgnoreSyncedTransaction(_ context.Context, syncedTxID string) (store.ReconciliationMatch, error) {
	for _, m := range f.matches {
		if m.SyncedTransactionID == syncedTxID && m.Status == store.ReconcileStatusMatched {
			return store.ReconciliationMatch{}, store.ErrReconcileConflict
		}
		if m.SyncedTransactionID == syncedTxID && m.Status == store.ReconcileStatusIgnored {
			return m, nil
		}
	}
	st := f.txs[syncedTxID]
	m := store.ReconciliationMatch{
		ID:                  "55555555-5555-5555-5555-555555555555",
		SyncedTransactionID: syncedTxID,
		Confidence:          0,
		Method:              store.ReconcileMethodManual,
		Status:              store.ReconcileStatusIgnored,
		Synced:              &st,
	}
	f.matches[m.ID] = m
	f.matchScope[m.ID] = f.txScopes[syncedTxID]
	return m, nil
}

func (f *fakeReconcileStore) UnignoreSyncedTransaction(_ context.Context, syncedTxID string) error {
	for id, m := range f.matches {
		if m.SyncedTransactionID == syncedTxID && m.Status == store.ReconcileStatusIgnored {
			delete(f.matches, id)
			delete(f.matchScope, id)
			return nil
		}
	}
	return store.ErrReconcileMatchNotFound
}

func (f *fakeReconcileStore) GetTransaction(_ context.Context, id string) (store.Transaction, store.OwnerScope, error) {
	tx, ok := f.txs[id]
	if !ok {
		return store.Transaction{}, store.OwnerScope{}, store.ErrTransactionNotFound
	}
	return tx, f.txScopes[id], nil
}

func newReconcileRouter(st *fakeReconcileStore, members MembershipStore, user store.User) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextKeyUser, user)
		c.Set(middleware.ContextKeyUserID, user.ID)
		c.Next()
	})
	g := r.Group("/api/v1/reconcile")
	g.GET("/unmatched", ListUnmatched(st, members))
	g.GET("/suggestions", ListSuggestions(st, members))
	g.GET("/matches", ListReconcileMatches(st, members))
	g.POST("/match", MatchReconciliation(st, members))
	g.POST("/ignore", IgnoreReconciliation(st, members))
	g.POST("/unignore", UnignoreReconciliation(st, members))
	return r
}

func TestReconcileHandlers_ConfirmManualIgnoreUnignore(t *testing.T) {
	user := store.User{ID: "11111111-1111-1111-1111-111111111111", Email: "u@example.com"}
	otherUser := store.User{ID: "99999999-9999-9999-9999-999999999999", Email: "other@example.com"}
	scope := store.UserScope(user.ID)

	st := newFakeReconcileStore()
	syncedID := "22222222-2222-2222-2222-222222222221"
	synced2ID := "22222222-2222-2222-2222-222222222222"
	manualID := "33333333-3333-3333-3333-333333333331"
	foreignSyncedID := "22222222-2222-2222-2222-222222222299"
	sugID := "66666666-6666-6666-6666-666666666661"

	st.txs[syncedID] = store.Transaction{ID: syncedID, Source: "synced", Status: "posted", Type: "expense", Amount: -1000}
	st.txScopes[syncedID] = scope
	st.txs[synced2ID] = store.Transaction{ID: synced2ID, Source: "synced", Status: "posted", Type: "expense", Amount: -2000}
	st.txScopes[synced2ID] = scope
	st.txs[manualID] = store.Transaction{ID: manualID, Source: "manual", Status: "posted", Type: "expense", Amount: -1000}
	st.txScopes[manualID] = scope
	st.txs[foreignSyncedID] = store.Transaction{ID: foreignSyncedID, Source: "synced", Status: "posted", Type: "expense", Amount: -500}
	st.txScopes[foreignSyncedID] = store.UserScope(otherUser.ID)

	st.matches[sugID] = store.ReconciliationMatch{
		ID:                  sugID,
		ManualTransactionID: &manualID,
		SyncedTransactionID: syncedID,
		Confidence:          0.9,
		Method:              store.ReconcileMethodAmountDate,
		Status:              store.ReconcileStatusSuggested,
	}
	st.matchScope[sugID] = scope

	r := newReconcileRouter(st, &fakeHouseholdStore{roles: map[string]map[string]string{}}, user)

	// 1. List unmatched returns only synced2ID (syncedID has a suggestion; foreignSyncedID is another user).
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/reconcile/unmatched", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("unmatched status=%d body=%s", w.Code, w.Body.String())
	}
	var unmResp struct {
		Data []store.Transaction `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &unmResp); err != nil {
		t.Fatalf("decode unmatched: %v", err)
	}
	if len(unmResp.Data) != 1 || unmResp.Data[0].ID != synced2ID {
		t.Fatalf("expected [%s], got %+v", synced2ID, unmResp.Data)
	}

	// 2. Confirm suggestion.
	body, err := json.Marshal(map[string]string{"matchId": sugID})
	if err != nil {
		t.Fatalf("marshal confirm: %v", err)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/reconcile/match", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("confirm match status=%d body=%s", w.Code, w.Body.String())
	}
	if st.matches[sugID].Status != store.ReconcileStatusMatched {
		t.Fatalf("expected matched, got %+v", st.matches[sugID])
	}

	// 3. Ignore synced2ID, then unignore it.
	body, err = json.Marshal(map[string]string{"syncedTransactionId": synced2ID})
	if err != nil {
		t.Fatalf("marshal ignore: %v", err)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/reconcile/ignore", bytes.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("ignore status=%d body=%s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/reconcile/unignore", bytes.NewReader(body)))
	if w.Code != http.StatusNoContent {
		t.Fatalf("unignore status=%d body=%s", w.Code, w.Body.String())
	}

	// 4. Foreign personal synced transaction returns 404 (does not leak existence).
	body, err = json.Marshal(map[string]string{"syncedTransactionId": foreignSyncedID})
	if err != nil {
		t.Fatalf("marshal foreign: %v", err)
	}
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/reconcile/ignore", bytes.NewReader(body)))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for foreign personal tx, got %d body=%s", w.Code, w.Body.String())
	}
}
