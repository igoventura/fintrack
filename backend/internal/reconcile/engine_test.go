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

func TestEngine_SignMismatchAndEmptyDescriptionsNeverMatch(t *testing.T) {
	st := newFakeEngineStore(
		[]store.Transaction{
			// Opposite sign of manual tx (+5000 vs -5000): must never match.
			{ID: "s-sign", AccountID: "a1", Amount: 5000, Date: "2026-11-10", Description: strPtr("Refund"), Type: "income", Status: "posted", Source: "synced"},
			// Same amount, 15 days apart, both descriptions empty: must remain unmatched (no description suggestion).
			{ID: "s-empty", AccountID: "a1", Amount: -8000, Date: "2026-11-25", Description: strPtr("   "), Type: "expense", Status: "posted", Source: "synced"},
		},
		[]store.Transaction{
			{ID: "m-sign", AccountID: "a1", Amount: -5000, Date: "2026-11-10", Description: strPtr("Refund"), Type: "expense", Status: "posted", Source: "manual"},
			{ID: "m-empty", AccountID: "a1", Amount: -8000, Date: "2026-11-10", Description: nil, Type: "expense", Status: "posted", Source: "manual"},
		},
	)

	res, err := reconcile.NewEngine(st, reconcile.Config{}).RunAccount(context.Background(), "a1")
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 0 || res.Suggested != 0 || res.Unmatched != 2 {
		t.Fatalf("expected 0 matched, 0 suggested, 2 unmatched, got %+v", res)
	}
}

func TestEngine_SymmetricNegativeDateWindowAndPunctuationNormalization(t *testing.T) {
	st := newFakeEngineStore(
		[]store.Transaction{
			// Synced date is 3 days BEFORE manual date -> still within ±3d window.
			{ID: "s-before", AccountID: "a1", Amount: -1999, Date: "2026-11-07", Description: strPtr("Netflix.com"), Type: "expense", Status: "posted", Source: "synced"},
			// 12 days apart, punctuation/case differences -> description suggestion.
			{ID: "s-punct", AccountID: "a1", Amount: -4590, Date: "2026-11-22", Description: strPtr("IFOOD *RESTAURANTE - SP"), Type: "expense", Status: "posted", Source: "synced"},
		},
		[]store.Transaction{
			{ID: "m-before", AccountID: "a1", Amount: -1999, Date: "2026-11-10", Description: strPtr("Streaming"), Type: "expense", Status: "posted", Source: "manual"},
			{ID: "m-punct", AccountID: "a1", Amount: -4590, Date: "2026-11-10", Description: strPtr("iFood Restaurante SP"), Type: "expense", Status: "posted", Source: "manual"},
		},
	)

	res, err := reconcile.NewEngine(st, reconcile.Config{}).RunAccount(context.Background(), "a1")
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 1 || res.Suggested != 1 || res.Unmatched != 0 {
		t.Fatalf("expected 1 matched, 1 suggested, 0 unmatched, got %+v", res)
	}
	if st.matched[0].SyncedTransactionID != "s-before" || *st.matched[0].ManualTransactionID != "m-before" {
		t.Fatalf("unexpected match: %+v", st.matched[0])
	}
	if len(st.suggestions["s-punct"]) != 1 || st.suggestions["s-punct"][0].ManualTransactionID != "m-punct" {
		t.Fatalf("unexpected suggestion: %+v", st.suggestions["s-punct"])
	}
}
