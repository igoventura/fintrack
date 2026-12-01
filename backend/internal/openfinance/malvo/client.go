// Package malvo implements openfinance.Provider against the Malvo REST API
// (https://docs.malvo.io/). All Malvo-specific JSON payloads, statuses, sign
// conventions, and webhook signatures stay inside this package.
package malvo

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/igoventura/fintrack/backend/internal/openfinance"
)

const (
	defaultBaseURL       = "https://api.malvo.io"
	defaultWidgetBaseURL = "https://malvo.io/connect"
	apiKeyTTL            = 110 * time.Minute // Malvo API keys live 2 hours; refresh early.
	maxPages             = 100
)

// Config configures the Malvo adapter.
type Config struct {
	BaseURL       string
	WidgetBaseURL string
	ClientID      string
	ClientSecret  string
	WebhookSecret string
	HTTPClient    *http.Client
	Now           func() time.Time
}

// Client is a Malvo open-finance adapter implementing openfinance.Provider.
type Client struct {
	baseURL       string
	widgetBaseURL string
	clientID      string
	clientSecret  string
	webhookSecret string
	httpClient    *http.Client
	now           func() time.Time

	mu          sync.Mutex
	apiKey      string
	apiKeyUntil time.Time
}

// New constructs a Malvo adapter. Empty credentials are allowed at startup so
// the API boots cleanly; live provider calls will return openfinance.ErrNotConfigured.
func New(cfg Config) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	widgetURL := strings.TrimRight(strings.TrimSpace(cfg.WidgetBaseURL), "/")
	if widgetURL == "" {
		widgetURL = defaultWidgetBaseURL
	}
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	return &Client{
		baseURL:       baseURL,
		widgetBaseURL: widgetURL,
		clientID:      strings.TrimSpace(cfg.ClientID),
		clientSecret:  strings.TrimSpace(cfg.ClientSecret),
		webhookSecret: strings.TrimSpace(cfg.WebhookSecret),
		httpClient:    httpClient,
		now:           nowFn,
	}
}

// Name returns the adapter identifier ("malvo").
func (c *Client) Name() string { return "malvo" }

// CreateConnectToken requests a short-lived connect token from POST /connect_token.
func (c *Client) CreateConnectToken(ctx context.Context, clientUserID string) (openfinance.ConnectToken, error) {
	payload := map[string]any{}
	if strings.TrimSpace(clientUserID) != "" {
		payload["clientUserId"] = clientUserID
	}

	var resp struct {
		AccessToken string `json:"accessToken"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/connect_token", payload, &resp); err != nil {
		return openfinance.ConnectToken{}, err
	}
	if resp.AccessToken == "" {
		return openfinance.ConnectToken{}, fmt.Errorf("malvo: empty accessToken in /connect_token response")
	}

	return openfinance.ConnectToken{
		Provider:    c.Name(),
		AccessToken: resp.AccessToken,
		WidgetURL:   c.widgetBaseURL + "?token=" + url.QueryEscape(resp.AccessToken),
	}, nil
}

// GetItem fetches an item's institution name and normalized connection status.
func (c *Client) GetItem(ctx context.Context, externalItemID string) (openfinance.Item, error) {
	var resp malvoItem
	if err := c.doJSON(ctx, http.MethodGet, "/items/"+url.PathEscape(externalItemID), nil, &resp); err != nil {
		return openfinance.Item{}, err
	}
	institution := ""
	if resp.Connector != nil {
		institution = strings.TrimSpace(resp.Connector.Name)
	}
	return openfinance.Item{
		ExternalID:      resp.ID,
		InstitutionName: institution,
		Status:          mapItemStatus(resp.Status),
	}, nil
}

// ListAccounts fetches and normalizes all accounts belonging to externalItemID.
func (c *Client) ListAccounts(ctx context.Context, externalItemID string) ([]openfinance.Account, error) {
	path := "/accounts?itemId=" + url.QueryEscape(externalItemID)
	var resp struct {
		Results []malvoAccount `json:"results"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return nil, err
	}

	out := make([]openfinance.Account, 0, len(resp.Results))
	for _, a := range resp.Results {
		out = append(out, mapAccount(a))
	}
	return out, nil
}

// ListTransactions fetches all transactions for externalAccountID using cursor
// pagination on GET /v2/transactions. Malvo returns `next` as a query string
// (e.g. "?accountId=...&after=...") when more pages exist.
func (c *Client) ListTransactions(ctx context.Context, externalAccountID, accountType string) ([]openfinance.Transaction, error) {
	today := c.now().Format("2006-01-02")
	var out []openfinance.Transaction

	params := url.Values{}
	params.Set("accountId", externalAccountID)
	params.Set("pageSize", "100")
	nextPath := "/v2/transactions?" + params.Encode()

	for range maxPages {
		var resp struct {
			Results []malvoTransaction `json:"results"`
			Next    *string            `json:"next"`
		}
		if err := c.doJSON(ctx, http.MethodGet, nextPath, nil, &resp); err != nil {
			return nil, err
		}
		for _, tx := range resp.Results {
			out = append(out, mapTransaction(tx, accountType, today))
		}
		if resp.Next == nil {
			break
		}
		n := strings.TrimSpace(*resp.Next)
		if n == "" {
			break
		}
		var candidate string
		switch {
		case strings.HasPrefix(n, "?"):
			candidate = "/v2/transactions" + n
		case strings.HasPrefix(n, "/"):
			candidate = n
		default:
			p := url.Values{}
			p.Set("accountId", externalAccountID)
			p.Set("pageSize", "100")
			p.Set("after", n)
			candidate = "/v2/transactions?" + p.Encode()
		}
		if candidate == nextPath {
			break
		}
		nextPath = candidate
	}
	return out, nil
}

// ListInvestments fetches all investment positions for externalItemID (paginated).
func (c *Client) ListInvestments(ctx context.Context, externalItemID string) ([]openfinance.Investment, error) {
	var out []openfinance.Investment
	for page := 1; page <= maxPages; page++ {
		params := url.Values{}
		params.Set("itemId", externalItemID)
		params.Set("page", strconv.Itoa(page))
		params.Set("pageSize", "100")

		var resp struct {
			Page       int               `json:"page"`
			TotalPages int               `json:"totalPages"`
			Results    []malvoInvestment `json:"results"`
		}
		if err := c.doJSON(ctx, http.MethodGet, "/investments?"+params.Encode(), nil, &resp); err != nil {
			return nil, err
		}
		for _, inv := range resp.Results {
			out = append(out, mapInvestment(inv))
		}
		if resp.TotalPages <= page || len(resp.Results) == 0 {
			break
		}
	}
	return out, nil
}

// DeleteItem revokes an item at Malvo via DELETE /items/{id}.
func (c *Client) DeleteItem(ctx context.Context, externalItemID string) error {
	err := c.doJSON(ctx, http.MethodDelete, "/items/"+url.PathEscape(externalItemID), nil, nil)
	if errors.Is(err, openfinance.ErrItemNotFound) {
		return nil
	}
	return err
}

// ParseWebhook verifies the Malvo-Signature header (t=<unix>,v1=<hex>) using
// HMAC-SHA256 over "{t}.{raw body}" and parses the event payload.
func (c *Client) ParseWebhook(headers http.Header, body []byte) (openfinance.WebhookEvent, error) {
	if c.webhookSecret == "" {
		return openfinance.WebhookEvent{}, openfinance.ErrNotConfigured
	}

	sigHeader := headers.Get("Malvo-Signature")
	timestamp, sigHex, ok := parseSignatureHeader(sigHeader)
	if !ok {
		return openfinance.WebhookEvent{}, openfinance.ErrInvalidSignature
	}

	mac := hmac.New(sha256.New, []byte(c.webhookSecret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)
	expected := mac.Sum(nil)

	provided, err := hex.DecodeString(sigHex)
	if err != nil || !hmac.Equal(expected, provided) {
		return openfinance.WebhookEvent{}, openfinance.ErrInvalidSignature
	}

	var payload struct {
		Event  string `json:"event"`
		ItemID string `json:"itemId"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return openfinance.WebhookEvent{}, fmt.Errorf("malvo: decode webhook body: %w", err)
	}
	if payload.Event == "" || payload.ItemID == "" {
		return openfinance.WebhookEvent{}, fmt.Errorf("malvo: webhook missing event or itemId")
	}

	return openfinance.WebhookEvent{
		Event:          payload.Event,
		ExternalItemID: payload.ItemID,
	}, nil
}

func (c *Client) authenticate(ctx context.Context, forceRefresh bool) (string, error) {
	if c.clientID == "" || c.clientSecret == "" {
		return "", openfinance.ErrNotConfigured
	}

	c.mu.Lock()
	if !forceRefresh && c.apiKey != "" && c.now().Before(c.apiKeyUntil) {
		key := c.apiKey
		c.mu.Unlock()
		return key, nil
	}
	c.mu.Unlock()

	bodyBytes, err := json.Marshal(map[string]string{
		"clientId":     c.clientID,
		"clientSecret": c.clientSecret,
	})
	if err != nil {
		return "", fmt.Errorf("malvo: encode auth request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/auth", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("malvo: build auth request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "fintrack/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("malvo: auth request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("malvo: read auth response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("malvo: auth returned %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var authResp struct {
		APIKey string `json:"apiKey"`
	}
	if err := json.Unmarshal(raw, &authResp); err != nil {
		return "", fmt.Errorf("malvo: decode auth response: %w", err)
	}
	if authResp.APIKey == "" {
		return "", fmt.Errorf("malvo: empty apiKey in /auth response")
	}

	c.mu.Lock()
	c.apiKey = authResp.APIKey
	c.apiKeyUntil = c.now().Add(apiKeyTTL)
	c.mu.Unlock()

	return authResp.APIKey, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody any, out any) error {
	key, err := c.authenticate(ctx, false)
	if err != nil {
		return err
	}

	status, raw, err := c.sendJSON(ctx, method, path, key, reqBody)
	if err != nil {
		return err
	}
	if status == http.StatusUnauthorized {
		key, err = c.authenticate(ctx, true)
		if err != nil {
			return err
		}
		status, raw, err = c.sendJSON(ctx, method, path, key, reqBody)
		if err != nil {
			return err
		}
	}

	if status == http.StatusNotFound {
		return openfinance.ErrItemNotFound
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("malvo: %s %s returned %d: %s", method, path, status, strings.TrimSpace(string(raw)))
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("malvo: decode %s %s: %w", method, path, err)
	}
	return nil
}

func (c *Client) sendJSON(ctx context.Context, method, path, apiKey string, reqBody any) (int, []byte, error) {
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return 0, nil, fmt.Errorf("malvo: encode request: %w", err)
		}
		bodyReader = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return 0, nil, fmt.Errorf("malvo: build request: %w", err)
	}
	req.Header.Set("X-API-KEY", apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "fintrack/1.0")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("malvo: %s %s failed: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return resp.StatusCode, nil, fmt.Errorf("malvo: read %s %s: %w", method, path, err)
	}
	return resp.StatusCode, raw, nil
}

// --- Malvo wire types (never exported outside package malvo) ----------------

type malvoItem struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	Connector *struct {
		Name string `json:"name"`
	} `json:"connector"`
}

type malvoCreditData struct {
	Brand                *string      `json:"brand"`
	Level                *string      `json:"level"`
	CreditLimit          *json.Number `json:"creditLimit"`
	AvailableCreditLimit *json.Number `json:"availableCreditLimit"`
	BalanceDueDate       *string      `json:"balanceDueDate"`
	BalanceCloseDate     *string      `json:"balanceCloseDate"`
	MinimumPayment       *json.Number `json:"minimumPayment"`
}

type malvoAccount struct {
	ID           string           `json:"id"`
	Type         string           `json:"type"`
	Subtype      string           `json:"subtype"`
	Name         string           `json:"name"`
	Number       *string          `json:"number"`
	Balance      json.Number      `json:"balance"`
	CurrencyCode string           `json:"currencyCode"`
	BankData     *struct{}        `json:"bankData"`
	CreditData   *malvoCreditData `json:"creditData"`
}

type malvoCreditCardMetadata struct {
	InstallmentNumber *int         `json:"installmentNumber"`
	TotalInstallments *int         `json:"totalInstallments"`
	TotalAmount       *json.Number `json:"totalAmount"`
	BillID            *string      `json:"billId"`
	PurchaseDate      *string      `json:"purchaseDate"`
}

type malvoTransaction struct {
	ID                 string                   `json:"id"`
	Description        *string                  `json:"description"`
	CurrencyCode       string                   `json:"currencyCode"`
	Amount             json.Number              `json:"amount"`
	Date               string                   `json:"date"`
	Status             string                   `json:"status"`
	CreditCardMetadata *malvoCreditCardMetadata `json:"creditCardMetadata"`
}

type malvoInvestment struct {
	ID          string  `json:"id"`
	Type        string  `json:"type"`
	Subtype     *string `json:"subtype"`
	Name        string  `json:"name"`
	Code        *string `json:"code"`
	ISIN        *string `json:"isin"`
	Issuer      *string `json:"issuer"`
	Institution *struct {
		Name string `json:"name"`
	} `json:"institution"`
	Quantity     *float64    `json:"quantity"`
	Amount       json.Number `json:"amount"`
	Balance      json.Number `json:"balance"`
	CurrencyCode string      `json:"currencyCode"`
	Status       string      `json:"status"`
}

// --- Mapping helpers --------------------------------------------------------

func mapItemStatus(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "UPDATED", "PARTIAL_SUCCESS", "OUTDATED":
		return "connected"
	case "UPDATING", "LOGIN_IN_PROGRESS", "WAITING_USER_INPUT":
		return "syncing"
	case "LOGIN_ERROR", "ERROR", "ACCOUNT_NEEDS_ACTION", "INVALID_CREDENTIALS":
		return "error"
	default:
		return "connected"
	}
}

func mapAccount(a malvoAccount) openfinance.Account {
	typ := mapAccountType(a.Type, a.Subtype)
	balance := toMinorUnits(a.Balance)
	// Fintrack stores credit-card debt as negative; Open Finance Brazil returns positive debt.
	if typ == "credit_card" && balance > 0 {
		balance = -balance
	}

	currency := strings.ToUpper(strings.TrimSpace(a.CurrencyCode))
	if len(currency) != 3 {
		currency = "BRL"
	}

	var cc *openfinance.CreditCard
	if typ == "credit_card" && a.CreditData != nil {
		cc = &openfinance.CreditCard{
			Brand:          trimPtr(a.CreditData.Brand),
			Level:          trimPtr(a.CreditData.Level),
			Limit:          toMinorUnitsPtr(a.CreditData.CreditLimit),
			AvailableLimit: toMinorUnitsPtr(a.CreditData.AvailableCreditLimit),
			DueDate:        dateOnlyPtr(a.CreditData.BalanceDueDate),
			CloseDate:      dateOnlyPtr(a.CreditData.BalanceCloseDate),
			MinimumPayment: toMinorUnitsPtr(a.CreditData.MinimumPayment),
		}
	}

	return openfinance.Account{
		ExternalID:    a.ID,
		Name:          strings.TrimSpace(a.Name),
		Type:          typ,
		Currency:      currency,
		AccountNumber: trimPtr(a.Number),
		Balance:       balance,
		CreditCard:    cc,
	}
}

func mapAccountType(typ, subtype string) string {
	t := strings.ToUpper(strings.TrimSpace(typ))
	st := strings.ToUpper(strings.TrimSpace(subtype))
	switch {
	case t == "CREDIT" || st == "CREDIT_CARD":
		return "credit_card"
	case st == "SAVINGS_ACCOUNT":
		return "savings"
	case st == "CHECKING_ACCOUNT" || t == "BANK":
		return "checking"
	case t == "INVESTMENT":
		return "investment"
	default:
		return "other"
	}
}

func mapTransaction(tx malvoTransaction, accountType, today string) openfinance.Transaction {
	amount := toMinorUnits(tx.Amount)
	// Malvo credit-card transactions use positive amounts for purchases and negative
	// amounts for payments/refunds; invert to match Fintrack's signed convention.
	if accountType == "credit_card" {
		amount = -amount
	}

	txType := "expense"
	if amount > 0 {
		txType = "income"
	}

	dateStr := dateOnly(tx.Date)
	if dateStr == "" {
		dateStr = today
	}

	status := "posted"
	var postedAt *time.Time
	switch {
	case dateStr > today:
		status = "scheduled"
	case strings.EqualFold(strings.TrimSpace(tx.Status), "PENDING"):
		status = "pending"
	default:
		if parsed, err := time.Parse(time.RFC3339, tx.Date); err == nil {
			u := parsed.UTC()
			postedAt = &u
		} else if parsed, err := time.Parse("2006-01-02", dateStr); err == nil {
			u := parsed.UTC()
			postedAt = &u
		}
	}

	var inst *openfinance.Installment
	if tx.CreditCardMetadata != nil &&
		tx.CreditCardMetadata.InstallmentNumber != nil &&
		tx.CreditCardMetadata.TotalInstallments != nil &&
		*tx.CreditCardMetadata.InstallmentNumber > 0 &&
		*tx.CreditCardMetadata.TotalInstallments > 0 &&
		*tx.CreditCardMetadata.InstallmentNumber <= *tx.CreditCardMetadata.TotalInstallments {
		var groupID *string
		if tx.CreditCardMetadata.PurchaseDate != nil && tx.Description != nil {
			g := dateOnly(*tx.CreditCardMetadata.PurchaseDate) + ":" + strings.TrimSpace(*tx.Description)
			groupID = &g
		}
		inst = &openfinance.Installment{
			Number:      *tx.CreditCardMetadata.InstallmentNumber,
			Total:       *tx.CreditCardMetadata.TotalInstallments,
			TotalAmount: toMinorUnitsPtr(tx.CreditCardMetadata.TotalAmount),
			GroupID:     groupID,
			BillID:      trimPtr(tx.CreditCardMetadata.BillID),
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(tx.CurrencyCode))
	if len(currency) != 3 {
		currency = ""
	}

	return openfinance.Transaction{
		ExternalID:  tx.ID,
		Amount:      amount,
		Currency:    currency,
		Date:        dateStr,
		Description: trimPtr(tx.Description),
		Type:        txType,
		Status:      status,
		PostedAt:    postedAt,
		Installment: inst,
	}
}

func mapInvestment(inv malvoInvestment) openfinance.Investment {
	typ := strings.ToUpper(strings.TrimSpace(inv.Type))
	switch typ {
	case "SECURITY", "MUTUAL_FUND", "FIXED_INCOME", "ETF", "EQUITY", "OTHER":
	default:
		typ = "OTHER"
	}

	status := "active"
	switch strings.ToUpper(strings.TrimSpace(inv.Status)) {
	case "REDEEMED", "TOTAL_WITHDRAWAL", "CLOSED":
		status = "redeemed"
	}

	currency := strings.ToUpper(strings.TrimSpace(inv.CurrencyCode))
	if len(currency) != 3 {
		currency = "BRL"
	}

	var instName *string
	if inv.Institution != nil && strings.TrimSpace(inv.Institution.Name) != "" {
		n := strings.TrimSpace(inv.Institution.Name)
		instName = &n
	}

	return openfinance.Investment{
		ExternalID:  inv.ID,
		Type:        typ,
		Subtype:     trimPtr(inv.Subtype),
		Name:        strings.TrimSpace(inv.Name),
		Code:        trimPtr(inv.Code),
		ISIN:        trimPtr(inv.ISIN),
		Issuer:      trimPtr(inv.Issuer),
		Institution: instName,
		Quantity:    inv.Quantity,
		Amount:      toMinorUnits(inv.Amount),
		Balance:     toMinorUnits(inv.Balance),
		Currency:    currency,
		Status:      status,
	}
}

// toMinorUnits converts a decimal JSON number into integer minor units (cents)
// using exact rational arithmetic with half-away-from-zero rounding so binary
// floating-point representation errors (e.g. 1.005 * 100 = 100.49999999999999)
// never occur.
func toMinorUnits(v json.Number) int64 {
	s := strings.TrimSpace(string(v))
	if s == "" {
		return 0
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return 0
	}
	r.Mul(r, big.NewRat(100, 1))
	num, den := r.Num(), r.Denom()
	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	absRem2 := new(big.Int).Mul(new(big.Int).Abs(rem), big.NewInt(2))
	if absRem2.Cmp(den) >= 0 {
		if num.Sign() < 0 {
			q.Sub(q, big.NewInt(1))
		} else {
			q.Add(q, big.NewInt(1))
		}
	}
	return q.Int64()
}

func toMinorUnitsPtr(v *json.Number) *int64 {
	if v == nil || strings.TrimSpace(string(*v)) == "" {
		return nil
	}
	n := toMinorUnits(*v)
	return &n
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}

func dateOnly(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 10 {
		candidate := s[:10]
		if _, err := time.Parse("2006-01-02", candidate); err == nil {
			return candidate
		}
	}
	return ""
}

func dateOnlyPtr(s *string) *string {
	if s == nil {
		return nil
	}
	d := dateOnly(*s)
	if d == "" {
		return nil
	}
	return &d
}

func parseSignatureHeader(header string) (timestamp, sigHex string, ok bool) {
	for _, part := range strings.Split(header, ",") {
		k, v, found := strings.Cut(strings.TrimSpace(part), "=")
		if !found {
			continue
		}
		switch strings.TrimSpace(k) {
		case "t":
			timestamp = strings.TrimSpace(v)
		case "v1":
			sigHex = strings.TrimSpace(v)
		}
	}
	return timestamp, sigHex, timestamp != "" && sigHex != ""
}
