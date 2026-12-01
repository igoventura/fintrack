package store_test

import (
	"context"
	"os"
	"testing"

	"github.com/igoventura/fintrack/backend/internal/openfinance"
	openfinancemock "github.com/igoventura/fintrack/backend/internal/openfinance/mock"
	"github.com/igoventura/fintrack/backend/internal/store"
	"github.com/igoventura/fintrack/backend/migrations"
)

func TestOpenFinanceSyncPostgresIntegration(t *testing.T) {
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

	user, err := db.EnsureUser(ctx, "sub-p05-test", "p05@example.com", "P05 User")
	if err != nil {
		t.Fatalf("ensure user: %v", err)
	}

	hh, err := db.CreateHousehold(ctx, user.ID, "Casa P05")
	if err != nil {
		t.Fatalf("create household: %v", err)
	}

	conn, err := db.CreateConnection(ctx, store.ConnectionCreateFields{
		UserID:         user.ID,
		Provider:       "mock",
		ExternalItemID: "item-nubank-pg-test",
		Scope:          store.HouseholdScope(hh.ID),
	})
	if err != nil {
		t.Fatalf("create connection: %v", err)
	}

	svc := openfinance.NewSyncService(openfinancemock.New(), db)
	updated, res, err := svc.SyncConnection(ctx, conn)
	if err != nil {
		t.Fatalf("first sync: %v", err)
	}
	if updated.Status != store.ConnectionStatusConnected || res.Accounts != 2 || res.Transactions != 4 || res.Investments != 2 {
		t.Fatalf("unexpected first sync: conn=%+v res=%+v", updated, res)
	}

	// Re-sync must be idempotent in Postgres (zero duplicate rows).
	if _, _, err := svc.SyncConnection(ctx, updated); err != nil {
		t.Fatalf("second sync: %v", err)
	}

	accounts, totalAcc, err := db.ListAccounts(ctx, store.HouseholdScope(hh.ID), 50, 0)
	if err != nil || totalAcc != 2 || len(accounts) != 2 {
		t.Fatalf("expected 2 household accounts, got total=%d len=%d err=%v", totalAcc, len(accounts), err)
	}

	var ccFound bool
	for _, a := range accounts {
		if a.ConnectionID == nil || *a.ConnectionID != conn.ID {
			t.Fatalf("expected connectionId=%s on account %+v", conn.ID, a)
		}
		if a.Type == "credit_card" && a.CreditCard != nil && a.CreditCard.Brand != nil && *a.CreditCard.Brand == "MASTERCARD" {
			ccFound = true
		}
	}
	if !ccFound {
		t.Fatalf("expected synced credit card with creditData, got %+v", accounts)
	}

	txs, totalTx, err := db.ListTransactions(ctx, store.HouseholdScope(hh.ID), store.TransactionQuery{
		IncludeScheduled: true,
		Limit:            50,
	})
	if err != nil || totalTx != 4 || len(txs) != 4 {
		t.Fatalf("expected 4 transactions including scheduled, got total=%d len=%d err=%v", totalTx, len(txs), err)
	}

	invs, totalInv, err := db.ListInvestments(ctx, store.HouseholdScope(hh.ID), 50, 0)
	if err != nil || totalInv != 2 || len(invs) != 2 {
		t.Fatalf("expected 2 investments, got total=%d len=%d err=%v", totalInv, len(invs), err)
	}

	// Disconnect must keep all imported data intact.
	disc, err := db.DisconnectConnection(ctx, user.ID, conn.ID)
	if err != nil || disc.Status != store.ConnectionStatusDisconnected || disc.DisconnectedAt == nil {
		t.Fatalf("disconnect failed: %+v err=%v", disc, err)
	}
	_, totalAccAfter, err := db.ListAccounts(ctx, store.HouseholdScope(hh.ID), 50, 0)
	if err != nil || totalAccAfter != 2 {
		t.Fatalf("expected accounts preserved after disconnect, got %d err=%v", totalAccAfter, err)
	}
}
