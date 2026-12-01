// Package openfinance defines the provider-agnostic open-finance port and sync
// orchestration. Provider-specific types and HTTP details live in subpackages
// (such as openfinance/malvo) and never leak into domain or store packages.
package openfinance

import (
	"context"
	"errors"
	"net/http"
	"time"
)

var (
	// ErrNotConfigured is returned when the active provider has no credentials configured.
	ErrNotConfigured = errors.New("open finance provider is not configured")
	// ErrInvalidSignature is returned when a webhook fails signature verification.
	ErrInvalidSignature = errors.New("invalid webhook signature")
	// ErrItemNotFound is returned when the provider reports an item no longer exists.
	ErrItemNotFound = errors.New("provider item not found")
)

// ConnectToken is returned to the frontend so it can launch the provider's Connect widget.
type ConnectToken struct {
	Provider    string `json:"provider"`
	AccessToken string `json:"accessToken"`
	WidgetURL   string `json:"widgetUrl"`
}

// Item is the provider-neutral summary of a connected institution.
type Item struct {
	ExternalID      string
	InstitutionName string
	// Status is mapped to Fintrack's connection status: connected | syncing | error | disconnected.
	Status string
}

// CreditCard holds read-only credit-card metadata normalized from a provider.
type CreditCard struct {
	Brand          *string
	Level          *string
	Limit          *int64
	AvailableLimit *int64
	DueDate        *string
	CloseDate      *string
	MinimumPayment *int64
}

// Account is a provider-neutral account normalized to integer minor units.
type Account struct {
	ExternalID    string
	Name          string
	Type          string
	Currency      string
	Institution   *string
	AccountNumber *string
	Balance       int64
	CreditCard    *CreditCard
}

// Installment holds read-only credit-card installment metadata normalized from a provider.
type Installment struct {
	Number      int
	Total       int
	TotalAmount *int64
	GroupID     *string
	BillID      *string
}

// Transaction is a provider-neutral transaction normalized to signed integer minor units.
type Transaction struct {
	ExternalID  string
	Amount      int64
	Currency    string
	Date        string
	Description *string
	Type        string
	Status      string
	PostedAt    *time.Time
	Installment *Installment
}

// Investment is a provider-neutral read-only investment position.
type Investment struct {
	ExternalID  string
	Type        string
	Subtype     *string
	Name        string
	Code        *string
	ISIN        *string
	Issuer      *string
	Institution *string
	Quantity    *float64
	Amount      int64
	Balance     int64
	Currency    string
	Status      string
}

// WebhookEvent is a verified provider webhook notification.
type WebhookEvent struct {
	Event          string
	ExternalItemID string
}

// Provider is the port every open-finance adapter implements.
type Provider interface {
	Name() string
	CreateConnectToken(ctx context.Context, clientUserID string) (ConnectToken, error)
	GetItem(ctx context.Context, externalItemID string) (Item, error)
	ListAccounts(ctx context.Context, externalItemID string) ([]Account, error)
	ListTransactions(ctx context.Context, externalAccountID, accountType string) ([]Transaction, error)
	ListInvestments(ctx context.Context, externalItemID string) ([]Investment, error)
	DeleteItem(ctx context.Context, externalItemID string) error
	ParseWebhook(headers http.Header, body []byte) (WebhookEvent, error)
}
