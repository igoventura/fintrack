package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/igoventura/fintrack/backend/internal/reconcile"
	"github.com/igoventura/fintrack/backend/internal/store"
	"github.com/igoventura/fintrack/backend/migrations"
)

func TestReconciliationPostgresIntegration(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("set TEST_DATABASE_URL to run Postgres integration test")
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

	user, err := db.EnsureUser(ctx, "sub-p06-test", "p06@example.com", "P06 User")
	if err != nil {
		t.Fatalf("ensure user: %v", err)
	}
	scope := store.UserScope(user.ID)

	acc, err := db.CreateAccount(ctx, scope, store.AccountFields{
		Name:     "Nubank Checking",
		Type:     "checking",
		Currency: "BRL",
	})
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	str := func(s string) *string { return &s }

	// Manual 1: will auto-match synced 1 by amount + date (±2 days).
	m1, err := db.CreateTransaction(ctx, user.ID, store.TransactionFields{
		AccountID:   acc.ID,
		Amount:      -5000,
		Currency:    "BRL",
		Date:        "2026-11-10",
		Description: str("Padaria"),
		Type:        "expense",
		Status:      "posted",
	})
	if err != nil {
		t.Fatalf("create m1: %v", err)
	}

	// Manual 2: will be suggested for synced 2 by description similarity (12 days apart).
	m2, err := db.CreateTransaction(ctx, user.ID, store.TransactionFields{
		AccountID:   acc.ID,
		Amount:      -12000,
		Currency:    "BRL",
		Date:        "2026-11-01",
		Description: str("Supermercado Pao de Acucar"),
		Type:        "expense",
		Status:      "posted",
	})
	if err != nil {
		t.Fatalf("create m2: %v", err)
	}

	// Synced 1: matches m1 (amount_date).
	if _, err := db.UpsertSyncedTransaction(ctx, store.SyncedTransactionFields{
		AccountID:   acc.ID,
		ExternalID:  "ext-s1",
		Amount:      -5000,
		Currency:    "BRL",
		Date:        "2026-11-12",
		Description: str("PADARIA CENTRAL"),
		Type:        "expense",
		Status:      "posted",
	}); err != nil {
		t.Fatalf("upsert s1: %v", err)
	}

	// Synced 2: suggests m2 (description).
	if _, err := db.UpsertSyncedTransaction(ctx, store.SyncedTransactionFields{
		AccountID:   acc.ID,
		ExternalID:  "ext-s2",
		Amount:      -12000,
		Currency:    "BRL",
		Date:        "2026-11-13",
		Description: str("Supermercado Pão de Açúcar"),
		Type:        "expense",
		Status:      "posted",
	}); err != nil {
		t.Fatalf("upsert s2: %v", err)
	}

	// Synced 3: unmatched.
	s3, err := db.UpsertSyncedTransaction(ctx, store.SyncedTransactionFields{
		AccountID:   acc.ID,
		ExternalID:  "ext-s3",
		Amount:      -3500,
		Currency:    "BRL",
		Date:        "2026-11-15",
		Description: str("Coffee Shop"),
		Type:        "expense",
		Status:      "posted",
	})
	if err != nil {
		t.Fatalf("upsert s3: %v", err)
	}

	engine := reconcile.NewEngine(db, reconcile.Config{})
	res, err := engine.RunAccount(ctx, acc.ID)
	if err != nil {
		t.Fatalf("RunAccount: %v", err)
	}
	if res.Matched != 1 || res.Suggested != 1 || res.Unmatched != 1 {
		t.Fatalf("expected 1/1/1, got %+v", res)
	}

	// ListTransactions must dedupe the auto-matched synced row (s1):
	// 5 total rows created - 1 matched synced = 4 visible.
	txs, total, err := db.ListTransactions(ctx, scope, store.TransactionQuery{Limit: 50})
	if err != nil || total != 4 || len(txs) != 4 {
		t.Fatalf("expected 4 deduped transactions (m1,m2,s2,s3), got total=%d len=%d err=%v", total, len(txs), err)
	}

	// Suggestions must contain 1 row pointing at m2.
	sugs, sugTotal, err := db.ListReconciliationMatches(ctx, scope, store.ReconcileStatusSuggested, 50, 0)
	if err != nil || sugTotal != 1 || len(sugs) != 1 || sugs[0].ManualTransactionID == nil || *sugs[0].ManualTransactionID != m2.ID {
		t.Fatalf("expected 1 suggestion for m2, got total=%d sugs=%+v err=%v", sugTotal, sugs, err)
	}

	// Confirm suggestion -> now 3 visible transactions (m1, m2, s3).
	confirmed, err := db.ConfirmReconciliationMatch(ctx, sugs[0].ID)
	if err != nil || confirmed.Status != store.ReconcileStatusMatched {
		t.Fatalf("confirm suggestion: %+v err=%v", confirmed, err)
	}
	_, totalAfterConfirm, err := db.ListTransactions(ctx, scope, store.TransactionQuery{Limit: 50})
	if err != nil || totalAfterConfirm != 3 {
		t.Fatalf("expected 3 deduped transactions after confirm, got %d err=%v", totalAfterConfirm, err)
	}

	// Unmatched must contain only s3.
	unm, unmTotal, err := db.ListUnmatchedSynced(ctx, scope, 50, 0)
	if err != nil || unmTotal != 1 || len(unm) != 1 || unm[0].ID != s3.ID {
		t.Fatalf("expected unmatched=[s3], got total=%d unm=%+v err=%v", unmTotal, unm, err)
	}

	// Ignore s3 -> disappears from unmatched and stays ignored on re-run.
	if _, err := db.IgnoreSyncedTransaction(ctx, s3.ID); err != nil {
		t.Fatalf("ignore s3: %v", err)
	}
	if _, err := engine.RunAccount(ctx, acc.ID); err != nil {
		t.Fatalf("re-run after ignore: %v", err)
	}
	_, unmAfterIgnore, err := db.ListUnmatchedSynced(ctx, scope, 50, 0)
	if err != nil || unmAfterIgnore != 0 {
		t.Fatalf("expected 0 unmatched after ignore, got %d err=%v", unmAfterIgnore, err)
	}

	// Unignore s3 -> returns to unmatched.
	if err := db.UnignoreSyncedTransaction(ctx, s3.ID); err != nil {
		t.Fatalf("unignore s3: %v", err)
	}
	_, unmAfterUnignore, err := db.ListUnmatchedSynced(ctx, scope, 50, 0)
	if err != nil || unmAfterUnignore != 1 {
		t.Fatalf("expected 1 unmatched after unignore, got %d err=%v", unmAfterUnignore, err)
	}

	// Ensure m1 is still matched.
	matched, matTotal, err := db.ListReconciliationMatches(ctx, scope, store.ReconcileStatusMatched, 50, 0)
	if err != nil || matTotal != 2 || len(matched) != 2 {
		t.Fatalf("expected 2 matched rows, got total=%d err=%v", matTotal, err)
	}
	_ = m1
}
