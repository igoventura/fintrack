package openfinance

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/igoventura/fintrack/backend/internal/store"
)

// ErrConnectionDisconnected is returned when attempting to sync a disconnected connection.
var ErrConnectionDisconnected = errors.New("connection is disconnected")

// SyncStore is the persistence contract used by SyncService.
type SyncStore interface {
	UpdateConnectionSync(ctx context.Context, id, status string, institutionName *string, syncedAt *time.Time) (store.Connection, error)
	UpsertSyncedAccount(ctx context.Context, scope store.OwnerScope, f store.SyncedAccountFields) (store.Account, error)
	UpsertSyncedTransaction(ctx context.Context, f store.SyncedTransactionFields) (store.Transaction, error)
	UpsertSyncedInvestment(ctx context.Context, scope store.OwnerScope, f store.SyncedInvestmentFields) (store.Investment, error)
}

// Reconciler runs matching for an account after its synced transactions are upserted.
type Reconciler interface {
	ReconcileAccount(ctx context.Context, accountID string) error
}

// SyncResult summarizes the records upserted during a sync run.
type SyncResult struct {
	Accounts     int `json:"accounts"`
	Transactions int `json:"transactions"`
	Investments  int `json:"investments"`
}

// SyncService orchestrates provider-neutral idempotent syncs for a Connection.
type SyncService struct {
	provider   Provider
	store      SyncStore
	reconciler Reconciler
	now        func() time.Time
}

// NewSyncService constructs a SyncService backed by provider and store.
func NewSyncService(provider Provider, st SyncStore) *SyncService {
	return &SyncService{
		provider: provider,
		store:    st,
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// WithReconciler attaches a Reconciler that runs automatically after each sync.
func (s *SyncService) WithReconciler(r Reconciler) *SyncService {
	s.reconciler = r
	return s
}

// Provider returns the configured open-finance provider.
func (s *SyncService) Provider() Provider { return s.provider }

// SyncConnection pulls accounts, transactions, and investments from the provider
// and upserts them idempotently into the connection's owner scope.
func (s *SyncService) SyncConnection(ctx context.Context, conn store.Connection) (store.Connection, SyncResult, error) {
	if conn.Status == store.ConnectionStatusDisconnected {
		return conn, SyncResult{}, ErrConnectionDisconnected
	}

	if _, err := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusSyncing, nil, nil); err != nil {
		return conn, SyncResult{}, fmt.Errorf("mark connection syncing: %w", err)
	}

	var institutionName *string
	finalStatus := store.ConnectionStatusConnected

	if item, err := s.provider.GetItem(ctx, conn.ExternalItemID); err == nil {
		if item.InstitutionName != "" {
			name := item.InstitutionName
			institutionName = &name
		}
		if item.Status != "" {
			finalStatus = item.Status
		}
	} else if !errors.Is(err, ErrItemNotFound) {
		updated, _ := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusError, nil, nil)
		return updated, SyncResult{}, fmt.Errorf("get provider item: %w", err)
	}

	accounts, err := s.provider.ListAccounts(ctx, conn.ExternalItemID)
	if err != nil {
		updated, _ := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusError, institutionName, nil)
		return updated, SyncResult{}, fmt.Errorf("list provider accounts: %w", err)
	}

	scope := conn.OwnerScope()
	var result SyncResult

	for _, acc := range accounts {
		var cc *store.CreditCard
		if acc.CreditCard != nil {
			cc = &store.CreditCard{
				Brand:          acc.CreditCard.Brand,
				Level:          acc.CreditCard.Level,
				Limit:          acc.CreditCard.Limit,
				AvailableLimit: acc.CreditCard.AvailableLimit,
				DueDate:        acc.CreditCard.DueDate,
				CloseDate:      acc.CreditCard.CloseDate,
				MinimumPayment: acc.CreditCard.MinimumPayment,
			}
		}

		inst := acc.Institution
		if inst == nil && institutionName != nil {
			inst = institutionName
		}

		storedAcc, err := s.store.UpsertSyncedAccount(ctx, scope, store.SyncedAccountFields{
			ExternalAccountID: acc.ExternalID,
			ConnectionID:      conn.ID,
			Name:              acc.Name,
			Type:              acc.Type,
			Currency:          acc.Currency,
			Institution:       inst,
			AccountNumber:     acc.AccountNumber,
			Balance:           acc.Balance,
			CreditCard:        cc,
		})
		if err != nil {
			updated, _ := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusError, institutionName, nil)
			return updated, result, fmt.Errorf("upsert synced account %s: %w", acc.ExternalID, err)
		}
		result.Accounts++

		txs, err := s.provider.ListTransactions(ctx, acc.ExternalID, storedAcc.Type)
		if err != nil {
			updated, _ := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusError, institutionName, nil)
			return updated, result, fmt.Errorf("list provider transactions for %s: %w", acc.ExternalID, err)
		}
		for _, tx := range txs {
			var instMeta *store.Installment
			if tx.Installment != nil {
				instMeta = &store.Installment{
					Number:      tx.Installment.Number,
					Total:       tx.Installment.Total,
					TotalAmount: tx.Installment.TotalAmount,
					GroupID:     tx.Installment.GroupID,
					BillID:      tx.Installment.BillID,
				}
			}
			currency := tx.Currency
			if currency == "" {
				currency = storedAcc.Currency
			}
			if _, err := s.store.UpsertSyncedTransaction(ctx, store.SyncedTransactionFields{
				AccountID:   storedAcc.ID,
				ExternalID:  tx.ExternalID,
				Amount:      tx.Amount,
				Currency:    currency,
				Date:        tx.Date,
				Description: tx.Description,
				Type:        tx.Type,
				Status:      tx.Status,
				PostedAt:    tx.PostedAt,
				Installment: instMeta,
			}); err != nil {
				updated, _ := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusError, institutionName, nil)
				return updated, result, fmt.Errorf("upsert synced transaction %s: %w", tx.ExternalID, err)
			}
			result.Transactions++
		}
		if s.reconciler != nil {
			if err := s.reconciler.ReconcileAccount(ctx, storedAcc.ID); err != nil {
				updated, _ := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusError, institutionName, nil)
				return updated, result, fmt.Errorf("reconcile account %s: %w", storedAcc.ID, err)
			}
		}
	}

	investments, err := s.provider.ListInvestments(ctx, conn.ExternalItemID)
	if err != nil {
		updated, _ := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusError, institutionName, nil)
		return updated, result, fmt.Errorf("list provider investments: %w", err)
	}
	for _, inv := range investments {
		inst := inv.Institution
		if inst == nil && institutionName != nil {
			inst = institutionName
		}
		if _, err := s.store.UpsertSyncedInvestment(ctx, scope, store.SyncedInvestmentFields{
			ExternalID:   inv.ExternalID,
			ConnectionID: conn.ID,
			Type:         inv.Type,
			Subtype:      inv.Subtype,
			Name:         inv.Name,
			Code:         inv.Code,
			ISIN:         inv.ISIN,
			Issuer:       inv.Issuer,
			Institution:  inst,
			Quantity:     inv.Quantity,
			Amount:       inv.Amount,
			Balance:      inv.Balance,
			Currency:     inv.Currency,
			Status:       inv.Status,
		}); err != nil {
			updated, _ := s.store.UpdateConnectionSync(ctx, conn.ID, store.ConnectionStatusError, institutionName, nil)
			return updated, result, fmt.Errorf("upsert synced investment %s: %w", inv.ExternalID, err)
		}
		result.Investments++
	}

	now := s.now()
	updated, err := s.store.UpdateConnectionSync(ctx, conn.ID, finalStatus, institutionName, &now)
	if err != nil {
		return conn, result, fmt.Errorf("update connection synced: %w", err)
	}
	return updated, result, nil
}
