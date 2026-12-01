package malvo_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/igoventura/fintrack/backend/internal/openfinance"
	"github.com/igoventura/fintrack/backend/internal/openfinance/malvo"
)

func TestClientAuthConnectAccountsTransactionsInvestmentsAndDelete(t *testing.T) {
	var authCalls atomic.Int32
	var deletedItem string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/auth" {
			authCalls.Add(1)
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode /auth: %v", err)
			}
			if body["clientId"] != "cid" || body["clientSecret"] != "csec" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"apiKey":"test-api-key"}`))
			return
		}

		if r.Header.Get("X-API-KEY") != "test-api-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/connect_token":
			_, _ = w.Write([]byte(`{"accessToken":"ctok-123"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/items/item-1":
			_, _ = w.Write([]byte(`{"id":"item-1","status":"UPDATED","connector":{"name":"Nubank"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/accounts":
			_, _ = w.Write([]byte(`{
				"results": [
					{
						"id": "ext-acc-1",
						"type": "BANK",
						"subtype": "CHECKING_ACCOUNT",
						"name": "Conta Corrente",
						"number": "•••• 1234",
						"balance": 1250.55,
						"currencyCode": "BRL"
					},
					{
						"id": "ext-cc-1",
						"type": "CREDIT",
						"subtype": "CREDIT_CARD",
						"name": "Nubank Ultravioleta",
						"number": "•••• 5678",
						"balance": 840.25,
						"currencyCode": "BRL",
						"creditData": {
							"brand": "MASTERCARD",
							"level": "BLACK",
							"creditLimit": 5000.00,
							"availableCreditLimit": 4159.75,
							"balanceCloseDate": "2026-12-03T00:00:00Z",
							"balanceDueDate": "2026-12-10T00:00:00Z",
							"minimumPayment": 126.04
						}
					}
				]
			}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v2/transactions":
			after := r.URL.Query().Get("after")
			if after == "" {
				_, _ = w.Write([]byte(`{
					"results": [
						{
							"id": "tx-1",
							"description": "Laptop Store",
							"currencyCode": "BRL",
							"amount": 120.00,
							"date": "2026-11-28T14:00:00Z",
							"status": "POSTED",
							"creditCardMetadata": {
								"installmentNumber": 3,
								"totalInstallments": 12,
								"totalAmount": 1440.00,
								"billId": "bill-1",
								"purchaseDate": "2026-09-28T10:00:00Z"
							}
						}
					],
					"next": "?accountId=ext-cc-1&after=page-2"
				}`))
			} else {
				_, _ = w.Write([]byte(`{
					"results": [
						{
							"id": "tx-2",
							"description": "Future installment",
							"currencyCode": "BRL",
							"amount": 120.00,
							"date": "2026-12-28T14:00:00Z",
							"status": "POSTED"
						},
						{
							"id": "tx-3",
							"description": "Bill payment",
							"currencyCode": "BRL",
							"amount": -500.00,
							"date": "2026-11-20T12:00:00Z",
							"status": "POSTED"
						}
					],
					"next": null
				}`))
			}
		case r.Method == http.MethodGet && r.URL.Path == "/investments":
			_, _ = w.Write([]byte(`{
				"page": 1,
				"totalPages": 1,
				"results": [
					{
						"id": "inv-1",
						"type": "ETF",
						"subtype": "ETF",
						"name": "ISUS11",
						"code": "ISUS11",
						"isin": "BRISUSCTF007",
						"quantity": 10.5,
						"amount": 2000.00,
						"balance": 2150.75,
						"currencyCode": "BRL",
						"status": "ACTIVE"
					}
				]
			}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/items/item-1":
			deletedItem = "item-1"
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	fixedNow := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	client := malvo.New(malvo.Config{
		BaseURL:      srv.URL,
		ClientID:     "cid",
		ClientSecret: "csec",
		HTTPClient:   srv.Client(),
		Now:          func() time.Time { return fixedNow },
	})

	ctx := context.Background()

	tok, err := client.CreateConnectToken(ctx, "user-1")
	if err != nil {
		t.Fatalf("CreateConnectToken: %v", err)
	}
	if tok.Provider != "malvo" || tok.AccessToken != "ctok-123" || tok.WidgetURL != "https://malvo.io/connect?token=ctok-123" {
		t.Fatalf("unexpected connect token: %+v", tok)
	}

	item, err := client.GetItem(ctx, "item-1")
	if err != nil {
		t.Fatalf("GetItem: %v", err)
	}
	if item.InstitutionName != "Nubank" || item.Status != "connected" {
		t.Fatalf("unexpected item: %+v", item)
	}

	accounts, err := client.ListAccounts(ctx, "item-1")
	if err != nil {
		t.Fatalf("ListAccounts: %v", err)
	}
	if len(accounts) != 2 {
		t.Fatalf("expected 2 accounts, got %d", len(accounts))
	}
	if accounts[0].Type != "checking" || accounts[0].Balance != 125055 {
		t.Fatalf("unexpected checking account: %+v", accounts[0])
	}
	cc := accounts[1]
	if cc.Type != "credit_card" || cc.Balance != -84025 || cc.CreditCard == nil {
		t.Fatalf("unexpected credit card account: %+v", cc)
	}
	if *cc.CreditCard.Brand != "MASTERCARD" || *cc.CreditCard.Limit != 500000 || *cc.CreditCard.AvailableLimit != 415975 || *cc.CreditCard.DueDate != "2026-12-10" || *cc.CreditCard.CloseDate != "2026-12-03" || *cc.CreditCard.MinimumPayment != 12604 {
		t.Fatalf("unexpected credit card metadata: %+v", cc.CreditCard)
	}

	txs, err := client.ListTransactions(ctx, "ext-cc-1", "credit_card")
	if err != nil {
		t.Fatalf("ListTransactions: %v", err)
	}
	if len(txs) != 3 {
		t.Fatalf("expected 3 transactions across 2 cursor pages, got %d", len(txs))
	}
	if txs[0].Amount != -12000 || txs[0].Type != "expense" || txs[0].Status != "posted" || txs[0].Installment == nil {
		t.Fatalf("unexpected credit card purchase: %+v", txs[0])
	}
	if txs[0].Installment.Number != 3 || txs[0].Installment.Total != 12 || *txs[0].Installment.TotalAmount != 144000 || *txs[0].Installment.BillID != "bill-1" {
		t.Fatalf("unexpected installment metadata: %+v", txs[0].Installment)
	}
	if txs[1].Status != "scheduled" || txs[1].Date != "2026-12-28" {
		t.Fatalf("expected future transaction to be scheduled, got %+v", txs[1])
	}
	if txs[2].Amount != 50000 || txs[2].Type != "income" {
		t.Fatalf("expected credit card payment to be positive income, got %+v", txs[2])
	}

	invs, err := client.ListInvestments(ctx, "item-1")
	if err != nil {
		t.Fatalf("ListInvestments: %v", err)
	}
	if len(invs) != 1 || invs[0].Type != "ETF" || invs[0].Amount != 200000 || invs[0].Balance != 215075 || invs[0].Status != "active" {
		t.Fatalf("unexpected investments: %+v", invs)
	}

	if err := client.DeleteItem(ctx, "item-1"); err != nil {
		t.Fatalf("DeleteItem: %v", err)
	}
	if deletedItem != "item-1" {
		t.Fatalf("expected item-1 to be deleted")
	}

	if authCalls.Load() != 1 {
		t.Fatalf("expected /auth to be called once and cached, got %d", authCalls.Load())
	}
}

func TestParseWebhookSignature(t *testing.T) {
	secret := "whsec_test_secret"
	client := malvo.New(malvo.Config{WebhookSecret: secret})

	body := []byte(`{"event":"item/updated","itemId":"item-42"}`)
	ts := "1733060000"
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts + "." + string(body)))
	sig := hex.EncodeToString(mac.Sum(nil))

	headers := http.Header{}
	headers.Set("Malvo-Signature", "t="+ts+",v1="+sig)

	ev, err := client.ParseWebhook(headers, body)
	if err != nil {
		t.Fatalf("ParseWebhook valid: %v", err)
	}
	if ev.Event != "item/updated" || ev.ExternalItemID != "item-42" {
		t.Fatalf("unexpected webhook event: %+v", ev)
	}

	// Tampered signature must fail.
	headers.Set("Malvo-Signature", "t="+ts+",v1=deadbeef")
	if _, err := client.ParseWebhook(headers, body); !errors.Is(err, openfinance.ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestUnconfiguredReturnsErrNotConfigured(t *testing.T) {
	client := malvo.New(malvo.Config{})
	if _, err := client.CreateConnectToken(context.Background(), "u1"); !errors.Is(err, openfinance.ErrNotConfigured) {
		t.Fatalf("expected ErrNotConfigured, got %v", err)
	}
}

func TestMoneyConversionRoundingAndSignNormalization(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/auth":
			_, _ = w.Write([]byte(`{"apiKey":"k"}`))
		case r.URL.Path == "/v2/transactions" && r.URL.Query().Get("accountId") == "bank-1":
			// Classic binary float traps: 19.99, 0.29, -100.10, 0.005, -0.005, large amount.
			_, _ = w.Write([]byte(`{
				"results": [
					{"id":"m1","description":"19.99","currencyCode":"BRL","amount":-19.99,"date":"2026-11-10T10:00:00Z","status":"POSTED"},
					{"id":"m2","description":"0.29","currencyCode":"USD","amount":0.29,"date":"2026-11-10T10:00:00Z","status":"POSTED"},
					{"id":"m3","description":"-100.10","currencyCode":"BRL","amount":-100.10,"date":"2026-11-10T10:00:00Z","status":"POSTED"},
					{"id":"m4","description":"half cent pos","currencyCode":"BRL","amount":1.005,"date":"2026-11-10T10:00:00Z","status":"POSTED"},
					{"id":"m5","description":"half cent neg","currencyCode":"BRL","amount":-1.005,"date":"2026-11-10T10:00:00Z","status":"POSTED"},
					{"id":"m6","description":"large","currencyCode":"BRL","amount":98765432.10,"date":"2026-11-10T10:00:00Z","status":"POSTED"}
				]
			}`))
		case r.URL.Path == "/v2/transactions" && r.URL.Query().Get("accountId") == "cc-1":
			// Credit card: upstream positive = purchase (negated to expense); upstream negative = payment/refund (negated to positive income).
			_, _ = w.Write([]byte(`{
				"results": [
					{"id":"c1","description":"Card purchase","currencyCode":"BRL","amount":19.99,"date":"2026-11-10T10:00:00Z","status":"POSTED"},
					{"id":"c2","description":"Card refund","currencyCode":"BRL","amount":-19.99,"date":"2026-11-10T10:00:00Z","status":"POSTED"}
				]
			}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client := malvo.New(malvo.Config{
		BaseURL:      srv.URL,
		ClientID:     "cid",
		ClientSecret: "csec",
		HTTPClient:   srv.Client(),
		Now:          func() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) },
	})

	bankTxs, err := client.ListTransactions(context.Background(), "bank-1", "checking")
	if err != nil {
		t.Fatalf("ListTransactions bank: %v", err)
	}
	wantBank := []int64{-1999, 29, -10010, 101, -101, 9876543210}
	if len(bankTxs) != len(wantBank) {
		t.Fatalf("expected %d bank txs, got %d", len(wantBank), len(bankTxs))
	}
	for i, want := range wantBank {
		if bankTxs[i].Amount != want {
			t.Fatalf("bank tx[%d] (%s): got %d, want %d", i, bankTxs[i].ExternalID, bankTxs[i].Amount, want)
		}
	}

	ccTxs, err := client.ListTransactions(context.Background(), "cc-1", "credit_card")
	if err != nil {
		t.Fatalf("ListTransactions cc: %v", err)
	}
	if len(ccTxs) != 2 || ccTxs[0].Amount != -1999 || ccTxs[0].Type != "expense" || ccTxs[1].Amount != 1999 || ccTxs[1].Type != "income" {
		t.Fatalf("unexpected credit card sign normalization: %+v", ccTxs)
	}
}
