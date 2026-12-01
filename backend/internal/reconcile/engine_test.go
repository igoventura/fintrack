package reconcile_test

import (
	"context"
	"testing"

	"github.com/igoventura/fintrack/backend/internal/reconcile"
	"github.com/igoventura/fintrack/backend/internal/store"
)

type fakeEngineStore struct {
	synced      []store.Transaction
	manual      []store.Transaction
	matched     []store.ReconciliationMatch
	suggestions map[string][]store.SuggestionInput
}

func newFakeEngineStore(synced, manual []store.Transaction) *fakeEngineStore {
	return &fakeEngineStore{
		synced:      synced,
		manual:      manual,
		suggestions: make(map[string][]store.SuggestionInput),
	}
}

func (f *fakeEngineStore) ListPendingSyncedForAccount(_ context.Context, _ string) ([]store.Transaction, error) {
	return f.synced, nil
}

func (f *fakeEngineStore) ListUnmatchedManualForAccount(_ context.Context, _ string) ([]store.Transaction, error) {
	return f.manual, nil
}

func (f *fakeEngineStore) SaveAutoMatch(_ context.Context, syncedTxID, manualTxID, method string, confidence float64) (store.ReconciliationMatch, error) {
	mid := manualTxID
	m := store.ReconciliationMatch{
		ID:                  "m-" + syncedTxID,
		ManualTransactionID: &mid,
		SyncedTransactionID: syncedTxID,
		Confidence:          confidence,
		Method:              method,
		Status:              store.ReconcileStatusMatched,
	}
	f.matched = append(f.matched, m)
	delete(f.suggestions, syncedTxID)
	return m, nil
}

func (f *fakeEngineStore) ReplaceSuggestions(_ context.Context, syncedTxID string, sugs []store.SuggestionInput) error {
	if len(sugs) == 0 {
		delete(f.suggestions, syncedTxID)
		return nil
	}
	f.suggestions[syncedTxID] = append([]store.SuggestionInput(nil), sugs...)
	return nil
}

func strPtr(s string) *string { return &s }

func TestEngine_ExternalIDAutoMatchIncludingTransfers(t *testing.T) {
	st := newFakeEngineStore(
		[]store.Transaction{
			{
				ID: "s1", AccountID: "a1", Amount: -10000, Date: "2026-11-20",
				Type: "transfer", Status: "posted", Source: "synced", ExternalID: strPtr("ext-1"),
			},
		},
		[]store.Transaction{
			{
				ID: "m1", AccountID: "a1", Amount: -10000, Date: "2026-11-01",
				Type: "transfer", Status: "posted", Source: "manual", ExternalID: strPtr("ext-1"),
			},
		},
	)

	res, err := reconcile.NewEngine(st, reconcile.Config{}).RunAccount(context.Background(), "a1")
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 1 || len(st.matched) != 1 {
		t.Fatalf("expected 1 auto-match, got res=%+v matched=%+v", res, st.matched)
	}
	if st.matched[0].Method != store.ReconcileMethodExternalID || st.matched[0].Confidence != 1.0 {
		t.Fatalf("unexpected match: %+v", st.matched[0])
	}
}

func TestEngine_AmountDateWindowEdges(t *testing.T) {
	st := newFakeEngineStore(
		[]store.Transaction{
			// Exactly 3 days apart -> auto-match.
			{ID: "s-in", AccountID: "a1", Amount: -5000, Date: "2026-11-13", Description: strPtr("Coffee"), Type: "expense", Status: "posted", Source: "synced"},
			// 4 days apart, different description -> unmatched.
			{ID: "s-out", AccountID: "a1", Amount: -7500, Date: "2026-11-14", Description: strPtr("Pharmacy"), Type: "expense", Status: "posted", Source: "synced"},
		},
		[]store.Transaction{
			{ID: "m-in", AccountID: "a1", Amount: -5000, Date: "2026-11-10", Description: strPtr("Cafe"), Type: "expense", Status: "posted", Source: "manual"},
			{ID: "m-out", AccountID: "a1", Amount: -7500, Date: "2026-11-10", Description: strPtr("Gym"), Type: "expense", Status: "posted", Source: "manual"},
		},
	)

	res, err := reconcile.NewEngine(st, reconcile.Config{DateWindowDays: 3}).RunAccount(context.Background(), "a1")
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 1 || res.Unmatched != 1 || res.Suggested != 0 {
		t.Fatalf("unexpected result: %+v", res)
	}
	if st.matched[0].SyncedTransactionID != "s-in" || *st.matched[0].ManualTransactionID != "m-in" || st.matched[0].Method != store.ReconcileMethodAmountDate {
		t.Fatalf("unexpected match: %+v", st.matched[0])
	}
}

func TestEngine_MultipleAmountDateCandidatesEmitSuggestions(t *testing.T) {
	st := newFakeEngineStore(
		[]store.Transaction{
			{ID: "s1", AccountID: "a1", Amount: -2500, Date: "2026-11-15", Description: strPtr("Uber"), Type: "expense", Status: "posted", Source: "synced"},
		},
		[]store.Transaction{
			{ID: "m1", AccountID: "a1", Amount: -2500, Date: "2026-11-14", Description: strPtr("Uber 1"), Type: "expense", Status: "posted", Source: "manual"},
			{ID: "m2", AccountID: "a1", Amount: -2500, Date: "2026-11-16", Description: strPtr("Uber 2"), Type: "expense", Status: "posted", Source: "manual"},
		},
	)

	res, err := reconcile.NewEngine(st, reconcile.Config{}).RunAccount(context.Background(), "a1")
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 0 || res.Suggested != 2 {
		t.Fatalf("expected 0 matched and 2 suggestions, got %+v", res)
	}
	if len(st.suggestions["s1"]) != 2 {
		t.Fatalf("expected 2 suggestions for s1, got %+v", st.suggestions["s1"])
	}
}

func TestEngine_DescriptionSimilarityProducesSuggestionOnly(t *testing.T) {
	st := newFakeEngineStore(
		[]store.Transaction{
			// 10 days apart (outside ±3d window), same amount, similar description -> suggestion only.
			{ID: "s1", AccountID: "a1", Amount: -12000, Date: "2026-11-25", Description: strPtr("Supermercado Pão de Açúcar"), Type: "expense", Status: "posted", Source: "synced"},
		},
		[]store.Transaction{
			{ID: "m1", AccountID: "a1", Amount: -12000, Date: "2026-11-10", Description: strPtr("Supermercado Pao de Acucar"), Type: "expense", Status: "posted", Source: "manual"},
		},
	)

	res, err := reconcile.NewEngine(st, reconcile.Config{}).RunAccount(context.Background(), "a1")
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 0 || res.Suggested != 1 {
		t.Fatalf("expected 0 matched and 1 suggestion, got %+v", res)
	}
	sugs := st.suggestions["s1"]
	if len(sugs) != 1 || sugs[0].Method != store.ReconcileMethodDescription || sugs[0].Confidence < 0.99 {
		t.Fatalf("unexpected description suggestion: %+v", sugs)
	}
}

func TestEngine_ExcludesScheduledAndTransfersWithoutExternalID(t *testing.T) {
	st := newFakeEngineStore(
		[]store.Transaction{
			{ID: "s-sched", AccountID: "a1", Amount: -1000, Date: "2026-12-10", Type: "expense", Status: "scheduled", Source: "synced"},
			{ID: "s-xfer", AccountID: "a1", Amount: -5000, Date: "2026-11-10", Type: "transfer", Status: "posted", Source: "synced"},
			{ID: "s-ok", AccountID: "a1", Amount: -3000, Date: "2026-11-10", Type: "expense", Status: "posted", Source: "synced"},
		},
		[]store.Transaction{
			{ID: "m-sched", AccountID: "a1", Amount: -3000, Date: "2026-11-10", Type: "expense", Status: "scheduled", Source: "manual"},
			{ID: "m-xfer", AccountID: "a1", Amount: -5000, Date: "2026-11-10", Type: "transfer", Status: "posted", Source: "manual"},
		},
	)

	res, err := reconcile.NewEngine(st, reconcile.Config{}).RunAccount(context.Background(), "a1")
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 0 || res.Suggested != 0 || res.Unmatched != 2 {
		t.Fatalf("expected 0 matched, 0 suggested, 2 unmatched (transfer + s-ok), got %+v", res)
	}
}

func TestEngine_ManualCandidateMatchedOnlyOncePerRun(t *testing.T) {
	st := newFakeEngineStore(
		[]store.Transaction{
			{ID: "s1", AccountID: "a1", Amount: -4200, Date: "2026-11-10", Type: "expense", Status: "posted", Source: "synced"},
			{ID: "s2", AccountID: "a1", Amount: -4200, Date: "2026-11-11", Type: "expense", Status: "posted", Source: "synced"},
		},
		[]store.Transaction{
			{ID: "m1", AccountID: "a1", Amount: -4200, Date: "2026-11-10", Type: "expense", Status: "posted", Source: "manual"},
		},
	)

	res, err := reconcile.NewEngine(st, reconcile.Config{}).RunAccount(context.Background(), "a1")
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 1 || res.Unmatched != 1 {
		t.Fatalf("expected 1 matched and 1 unmatched, got %+v", res)
	}
}
