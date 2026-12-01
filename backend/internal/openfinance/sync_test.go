package openfinance_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/igoventura/fintrack/backend/internal/openfinance"
	"github.com/igoventura/fintrack/backend/internal/openfinance/mock"
	"github.com/igoventura/fintrack/backend/internal/store"
)

type fakeSyncStore struct {
	conn        store.Connection
	accounts    map[string]store.Account
	txs         map[string]store.Transaction
	investments map[string]store.Investment
}

func newFakeSyncStore(conn store.Connection) *fakeSyncStore {
	return &fakeSyncStore{
		conn:        conn,
		accounts:    map[string]store.Account{},
		txs:         map[string]store.Transaction{},
		investments: map[string]store.Investment{},
	}
}

func (f *fakeSyncStore) UpdateConnectionSync(_ context.Context, id, status string, institutionName *string, syncedAt *time.Time) (store.Connection, error) {
	if f.conn.ID != id {
		return store.Connection{}, store.ErrConnectionNotFound
	}
	f.conn.Status = status
	if institutionName != nil {
		f.conn.InstitutionName = institutionName
	}
	if syncedAt != nil {
		f.conn.LastSyncedAt = syncedAt
	}
	return f.conn, nil
}

func (f *fakeSyncStore) UpsertSyncedAccount(_ context.Context, scope store.OwnerScope, fields store.SyncedAccountFields) (store.Account, error) {
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	ext := fields.ExternalAccountID
	connID := fields.ConnectionID
	acc := store.Account{
		ID:                "acc-" + ext,
		Name:              fields.Name,
		Type:              fields.Type,
		Currency:          fields.Currency,
		Institution:       fields.Institution,
		AccountNumber:     fields.AccountNumber,
		Balance:           fields.Balance,
		CreditCard:        fields.CreditCard,
		OwnerType:         ownerType,
		OwnerUserID:       ownerUserID,
		OwnerHouseholdID:  ownerHouseholdID,
		Source:            "synced",
		ExternalAccountID: &ext,
		ConnectionID:      &connID,
		Status:            "active",
	}
	f.accounts[ext] = acc
	return acc, nil
}

func (f *fakeSyncStore) UpsertSyncedTransaction(_ context.Context, fields store.SyncedTransactionFields) (store.Transaction, error) {
	key := fields.AccountID + ":" + fields.ExternalID
	ext := fields.ExternalID
	tx := store.Transaction{
		ID:          "tx-" + key,
		AccountID:   fields.AccountID,
		Amount:      fields.Amount,
		Currency:    fields.Currency,
		Date:        fields.Date,
		Description: fields.Description,
		Type:        fields.Type,
		Status:      fields.Status,
		Source:      "synced",
		ExternalID:  &ext,
		PostedAt:    fields.PostedAt,
		Installment: fields.Installment,
	}
	f.txs[key] = tx
	return tx, nil
}

func (f *fakeSyncStore) UpsertSyncedInvestment(_ context.Context, scope store.OwnerScope, fields store.SyncedInvestmentFields) (store.Investment, error) {
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	ext := fields.ExternalID
	connID := fields.ConnectionID
	inv := store.Investment{
		ID:               "inv-" + ext,
		Type:             fields.Type,
		Subtype:          fields.Subtype,
		Name:             fields.Name,
		Code:             fields.Code,
		ISIN:             fields.ISIN,
		Quantity:         fields.Quantity,
		Amount:           fields.Amount,
		Balance:          fields.Balance,
		Currency:         fields.Currency,
		Status:           fields.Status,
		OwnerType:        ownerType,
		OwnerUserID:      ownerUserID,
		OwnerHouseholdID: ownerHouseholdID,
		Source:           "synced",
		ExternalID:       &ext,
		ConnectionID:     &connID,
	}
	f.investments[ext] = inv
	return inv, nil
}

func TestSyncServiceIdempotentAndAppliesOwnerScope(t *testing.T) {
	hhID := "hh-1"
	conn := store.Connection{
		ID:               "conn-1",
		UserID:           "user-1",
		Provider:         "mock",
		ExternalItemID:   "item-nubank",
		OwnerType:        store.OwnerTypeHousehold,
		OwnerHouseholdID: &hhID,
		Status:           store.ConnectionStatusConnected,
	}
	st := newFakeSyncStore(conn)
	svc := openfinance.NewSyncService(mock.New(), st)

	updated, res, err := svc.SyncConnection(context.Background(), conn)
	if err != nil {
		t.Fatalf("first SyncConnection: %v", err)
	}
	if updated.Status != store.ConnectionStatusConnected || updated.LastSyncedAt == nil {
		t.Fatalf("expected connected + lastSyncedAt, got %+v", updated)
	}
	if res.Accounts != 2 || res.Transactions != 4 || res.Investments != 2 {
		t.Fatalf("unexpected sync counts: %+v", res)
	}

	// Re-sync must be idempotent (no duplicate accounts/txs/investments).
	_, _, err = svc.SyncConnection(context.Background(), updated)
	if err != nil {
		t.Fatalf("second SyncConnection: %v", err)
	}
	if len(st.accounts) != 2 || len(st.txs) != 4 || len(st.investments) != 2 {
		t.Fatalf("expected idempotent map sizes 2/4/2, got %d/%d/%d", len(st.accounts), len(st.txs), len(st.investments))
	}

	// Verify household owner scope was applied to synced accounts and investments.
	for _, acc := range st.accounts {
		if acc.OwnerType != store.OwnerTypeHousehold || acc.OwnerHouseholdID == nil || *acc.OwnerHouseholdID != hhID {
			t.Fatalf("expected household owner on account, got %+v", acc)
		}
		if acc.ConnectionID == nil || *acc.ConnectionID != conn.ID {
			t.Fatalf("expected connectionId on account, got %+v", acc)
		}
	}
	for _, inv := range st.investments {
		if inv.OwnerType != store.OwnerTypeHousehold || inv.OwnerHouseholdID == nil || *inv.OwnerHouseholdID != hhID {
			t.Fatalf("expected household owner on investment, got %+v", inv)
		}
	}
}

func TestSyncServiceRejectsDisconnectedConnection(t *testing.T) {
	uID := "user-1"
	conn := store.Connection{
		ID:             "conn-2",
		UserID:         uID,
		Provider:       "mock",
		ExternalItemID: "item-1",
		OwnerType:      store.OwnerTypeUser,
		OwnerUserID:    &uID,
		Status:         store.ConnectionStatusDisconnected,
	}
	svc := openfinance.NewSyncService(mock.New(), newFakeSyncStore(conn))
	if _, _, err := svc.SyncConnection(context.Background(), conn); !errors.Is(err, openfinance.ErrConnectionDisconnected) {
		t.Fatalf("expected ErrConnectionDisconnected, got %v", err)
	}
}

type fakeReconciler struct {
	accountIDs []string
}

func (f *fakeReconciler) ReconcileAccount(_ context.Context, accountID string) error {
	f.accountIDs = append(f.accountIDs, accountID)
	return nil
}

func TestSyncServiceRunsReconcilerPerAccount(t *testing.T) {
	uID := "user-1"
	conn := store.Connection{
		ID:             "conn-3",
		UserID:         uID,
		Provider:       "mock",
		ExternalItemID: "item-1",
		OwnerType:      store.OwnerTypeUser,
		OwnerUserID:    &uID,
		Status:         store.ConnectionStatusConnected,
	}
	rec := &fakeReconciler{}
	svc := openfinance.NewSyncService(mock.New(), newFakeSyncStore(conn)).WithReconciler(rec)
	if _, _, err := svc.SyncConnection(context.Background(), conn); err != nil {
		t.Fatalf("SyncConnection: %v", err)
	}
	if len(rec.accountIDs) != 2 {
		t.Fatalf("expected reconciler called for 2 accounts, got %v", rec.accountIDs)
	}
}
