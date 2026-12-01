// Package mock provides a deterministic in-memory openfinance.Provider for local
// development and UI testing before live Malvo sandbox credentials are configured.
package mock

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/igoventura/fintrack/backend/internal/openfinance"
)

// Provider is a deterministic mock open-finance adapter.
type Provider struct {
	now func() time.Time
}

// New constructs a mock open-finance provider.
func New() *Provider {
	return &Provider{now: func() time.Time { return time.Now().UTC() }}
}

// Name returns "mock".
func (p *Provider) Name() string { return "mock" }

// CreateConnectToken returns a mock token with no external widget URL.
func (p *Provider) CreateConnectToken(_ context.Context, clientUserID string) (openfinance.ConnectToken, error) {
	return openfinance.ConnectToken{
		Provider:    p.Name(),
		AccessToken: "mock-token-" + clientUserID,
		WidgetURL:   "",
	}, nil
}

// GetItem returns a mock connected institution derived from externalItemID.
func (p *Provider) GetItem(_ context.Context, externalItemID string) (openfinance.Item, error) {
	inst := "Nubank"
	if strings.Contains(strings.ToLower(externalItemID), "inter") {
		inst = "Banco Inter"
	}
	return openfinance.Item{
		ExternalID:      externalItemID,
		InstitutionName: inst,
		Status:          "connected",
	}, nil
}

// ListAccounts returns deterministic checking and credit-card accounts for the item.
func (p *Provider) ListAccounts(_ context.Context, externalItemID string) ([]openfinance.Account, error) {
	if strings.Contains(strings.ToLower(externalItemID), "inter") {
		inst := "Banco Inter"
		num := "•••• 9012"
		return []openfinance.Account{
			{
				ExternalID:    externalItemID + "-checking",
				Name:          "Inter Checking",
				Type:          "checking",
				Currency:      "BRL",
				Institution:   &inst,
				AccountNumber: &num,
				Balance:       342050,
			},
		}, nil
	}

	inst := "Nubank"
	chkNum := "•••• 1234"
	ccNum := "•••• 5678"
	brand := "MASTERCARD"
	level := "PLATINUM"
	limit := int64(500000)
	avail := int64(420000)
	due := "2026-12-10"
	closeDate := "2026-12-03"
	minPay := int64(15000)

	return []openfinance.Account{
		{
			ExternalID:    externalItemID + "-checking",
			Name:          "Nubank Checking",
			Type:          "checking",
			Currency:      "BRL",
			Institution:   &inst,
			AccountNumber: &chkNum,
			Balance:       125000,
		},
		{
			ExternalID:    externalItemID + "-cc",
			Name:          "Nubank Card",
			Type:          "credit_card",
			Currency:      "BRL",
			Institution:   &inst,
			AccountNumber: &ccNum,
			Balance:       -80000,
			CreditCard: &openfinance.CreditCard{
				Brand:          &brand,
				Level:          &level,
				Limit:          &limit,
				AvailableLimit: &avail,
				DueDate:        &due,
				CloseDate:      &closeDate,
				MinimumPayment: &minPay,
			},
		},
	}, nil
}

// ListTransactions returns deterministic posted, installment, and scheduled transactions.
func (p *Provider) ListTransactions(_ context.Context, externalAccountID, accountType string) ([]openfinance.Transaction, error) {
	now := p.now()
	postedDate := now.AddDate(0, 0, -2).Format("2006-01-02")
	futureDate := now.AddDate(0, 0, 15).Format("2006-01-02")
	postedAt := now.AddDate(0, 0, -2)

	if accountType == "credit_card" {
		d1 := "Laptop Store"
		d2 := "Laptop Store (upcoming)"
		totalAmt := int64(144000)
		groupID := "buy-laptop"
		billID := "bill-1"
		return []openfinance.Transaction{
			{
				ExternalID:  externalAccountID + "-tx-1",
				Amount:      -12000,
				Currency:    "BRL",
				Date:        postedDate,
				Description: &d1,
				Type:        "expense",
				Status:      "posted",
				PostedAt:    &postedAt,
				Installment: &openfinance.Installment{
					Number:      3,
					Total:       12,
					TotalAmount: &totalAmt,
					GroupID:     &groupID,
					BillID:      &billID,
				},
			},
			{
				ExternalID:  externalAccountID + "-tx-2",
				Amount:      -12000,
				Currency:    "BRL",
				Date:        futureDate,
				Description: &d2,
				Type:        "expense",
				Status:      "scheduled",
				Installment: &openfinance.Installment{
					Number:      4,
					Total:       12,
					TotalAmount: &totalAmt,
					GroupID:     &groupID,
				},
			},
		}, nil
	}

	d1 := "Supermarket"
	d2 := "Salary"
	return []openfinance.Transaction{
		{
			ExternalID:  externalAccountID + "-tx-1",
			Amount:      -15490,
			Currency:    "BRL",
			Date:        postedDate,
			Description: &d1,
			Type:        "expense",
			Status:      "posted",
			PostedAt:    &postedAt,
		},
		{
			ExternalID:  externalAccountID + "-tx-2",
			Amount:      850000,
			Currency:    "BRL",
			Date:        postedDate,
			Description: &d2,
			Type:        "income",
			Status:      "posted",
			PostedAt:    &postedAt,
		},
	}, nil
}

// ListInvestments returns deterministic mock investment positions.
func (p *Provider) ListInvestments(_ context.Context, externalItemID string) ([]openfinance.Investment, error) {
	if strings.Contains(strings.ToLower(externalItemID), "inter") {
		return nil, nil
	}
	subETF := "ETF"
	code := "ISUS11"
	isin := "BRISUSCTF007"
	qty := 10.0
	inst := "Nubank"

	subCDB := "CDB"
	cdbCode := "CDB-NU-100"
	cdbQty := 1.0

	return []openfinance.Investment{
		{
			ExternalID:  externalItemID + "-inv-1",
			Type:        "ETF",
			Subtype:     &subETF,
			Name:        "ISUS11 ETF",
			Code:        &code,
			ISIN:        &isin,
			Institution: &inst,
			Quantity:    &qty,
			Amount:      200000,
			Balance:     218500,
			Currency:    "BRL",
			Status:      "active",
		},
		{
			ExternalID:  externalItemID + "-inv-2",
			Type:        "FIXED_INCOME",
			Subtype:     &subCDB,
			Name:        "CDB Liquidez Diária",
			Code:        &cdbCode,
			Institution: &inst,
			Quantity:    &cdbQty,
			Amount:      500000,
			Balance:     524000,
			Currency:    "BRL",
			Status:      "active",
		},
	}, nil
}

// DeleteItem is a no-op for the mock provider.
func (p *Provider) DeleteItem(_ context.Context, _ string) error { return nil }

// ParseWebhook parses a JSON webhook body without signature verification in mock mode.
func (p *Provider) ParseWebhook(_ http.Header, body []byte) (openfinance.WebhookEvent, error) {
	var payload struct {
		Event  string `json:"event"`
		ItemID string `json:"itemId"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return openfinance.WebhookEvent{}, err
	}
	return openfinance.WebhookEvent{Event: payload.Event, ExternalItemID: payload.ItemID}, nil
}
