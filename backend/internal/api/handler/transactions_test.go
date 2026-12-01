package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/store"
)

const (
	testTransactionID = "22222222-2222-4222-8222-222222222222"
	testCategoryID    = "33333333-3333-4333-8333-333333333333"
)

type fakeTransactionStore struct {
	list     []store.Transaction
	tags     []string
	total    int64
	getTx    store.Transaction
	getScope store.OwnerScope
	err      error
	query    store.TransactionQuery
	fields   store.TransactionFields
	scope    store.OwnerScope
	userID   string
	getID    string
	updateID string
	deleteID string

	listCalled     bool
	listTagsCalled bool
	getCalled      bool
	createCalled   bool
	updateCalled   bool
	deleteCalled   bool
}

func (f *fakeTransactionStore) ListTransactions(
	_ context.Context, scope store.OwnerScope, q store.TransactionQuery,
) ([]store.Transaction, int64, error) {
	f.listCalled = true
	f.scope = scope
	f.query = q
	return f.list, f.total, f.err
}

func (f *fakeTransactionStore) ListTransactionTags(
	_ context.Context, scope store.OwnerScope,
) ([]string, error) {
	f.listTagsCalled = true
	f.scope = scope
	return f.tags, f.err
}

func (f *fakeTransactionStore) GetTransaction(
	_ context.Context, id string,
) (store.Transaction, store.OwnerScope, error) {
	f.getCalled = true
	f.getID = id
	if f.err != nil {
		return store.Transaction{}, store.OwnerScope{}, f.err
	}
	scope := f.getScope
	if scope.OwnerType == "" {
		scope = store.UserScope("u-1")
	}
	return f.getTx, scope, nil
}

func (f *fakeTransactionStore) CreateTransaction(
	_ context.Context, userID string, fields store.TransactionFields,
) (store.Transaction, error) {
	f.createCalled = true
	f.userID = userID
	f.fields = fields
	if f.err != nil {
		return store.Transaction{}, f.err
	}
	return store.Transaction{
		ID:        testTransactionID,
		AccountID: fields.AccountID,
		Amount:    fields.Amount,
		Currency:  fields.Currency,
		Date:      fields.Date,
		Type:      fields.Type,
		Status:    fields.Status,
		Source:    "manual",
		Tags:      fields.Tags,
	}, nil
}

func (f *fakeTransactionStore) UpdateTransaction(
	_ context.Context, id string, fields store.TransactionFields,
) (store.Transaction, error) {
	f.updateCalled = true
	f.updateID = id
	f.fields = fields
	if f.err != nil {
		return store.Transaction{}, f.err
	}
	return store.Transaction{
		ID:        id,
		AccountID: fields.AccountID,
		Amount:    fields.Amount,
		Currency:  fields.Currency,
		Date:      fields.Date,
		Type:      fields.Type,
		Status:    fields.Status,
		Source:    "manual",
		Tags:      fields.Tags,
	}, nil
}

func (f *fakeTransactionStore) DeleteTransaction(_ context.Context, id string) error {
	f.deleteCalled = true
	f.deleteID = id
	return f.err
}

func testTransactionRouter(
	txs TransactionStore, accounts AccountStore, categories CategoryStore, userID string,
) *gin.Engine {
	return testTransactionRouterWithMembers(txs, accounts, categories, &fakeTransferStore{}, &fakeMembershipStore{}, userID)
}

func testTransactionRouterWithMembers(
	txs TransactionStore, accounts AccountStore, categories CategoryStore,
	transfers TransferStore, members MembershipStore, userID string,
) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if userID != "" {
			c.Set(middleware.ContextKeyUser, store.User{ID: userID, Email: "owner@example.com"})
			c.Set(middleware.ContextKeyUserID, userID)
		}
		c.Next()
	})
	r.GET("/transactions", ListTransactions(txs, members))
	r.GET("/transactions/tags", ListTransactionTags(txs, members))
	r.POST("/transactions", CreateTransaction(txs, accounts, categories, members))
	r.GET("/transactions/:id", GetTransaction(txs, members))
	r.PATCH("/transactions/:id", UpdateTransaction(txs, accounts, categories, members))
	r.DELETE("/transactions/:id", DeleteTransaction(txs, transfers, members))
	return r
}

func brlAccount() store.Account {
	owner := "u-1"
	return store.Account{ID: testAccountID, Currency: "BRL", OwnerType: "user", OwnerUserID: &owner}
}

func TestListTransactionsScopesAndPassesFilters(t *testing.T) {
	fake := &fakeTransactionStore{list: []store.Transaction{{ID: testTransactionID}}, total: 1}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodGet, "/transactions?accountId="+testAccountID+
		"&type=expense&status=posted&search=food&from=2026-01-01&to=2026-12-31"+
		"&includeScheduled=true&limit=10&offset=20", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.scope != store.UserScope("u-1") {
		t.Errorf("scoped to %+v, want user/u-1", fake.scope)
	}
	q := fake.query
	if q.AccountID != testAccountID || q.Type != "expense" || q.Status != "posted" ||
		q.Search != "food" || q.From != "2026-01-01" || q.To != "2026-12-31" ||
		!q.IncludeScheduled || q.Limit != 10 || q.Offset != 20 {
		t.Errorf("query = %+v", q)
	}

	var body struct {
		Data []store.Transaction `json:"data"`
		Meta struct {
			Limit  int   `json:"limit"`
			Offset int   `json:"offset"`
			Total  int64 `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Data) != 1 || body.Meta.Total != 1 || body.Meta.Offset != 20 {
		t.Errorf("body = %+v", body)
	}
}

func TestListTransactionsRejectsBadFilters(t *testing.T) {
	cases := []string{
		"/transactions?ownerType=household",
		"/transactions?accountId=not-a-uuid",
		"/transactions?accountIds=" + testAccountID + ",not-a-uuid",
		"/transactions?categoryId=not-a-uuid",
		"/transactions?categoryIds=not-a-uuid",
		"/transactions?type=bogus",
		"/transactions?status=bogus",
		"/transactions?from=2026-13-01",
		"/transactions?to=10/12/2026",
		"/transactions?from=2026-12-31&to=2026-01-01",
		"/transactions?includeScheduled=maybe",
		"/transactions?limit=0",
	}
	for _, path := range cases {
		t.Run(path, func(t *testing.T) {
			fake := &fakeTransactionStore{}
			r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

			rec := do(t, r, http.MethodGet, path, "")

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
			}
			if fake.listCalled {
				t.Error("store must not be called for invalid filters")
			}
		})
	}
}

func TestListTransactionsRejectsForeignScope(t *testing.T) {
	fake := &fakeTransactionStore{}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodGet, "/transactions?ownerId=u-2", "")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if fake.listCalled {
		t.Error("store must not be called for a foreign scope")
	}
}

func TestListTransactionsParsesMultiValueFilters(t *testing.T) {
	fake := &fakeTransactionStore{list: []store.Transaction{}, total: 0}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	acct2 := "22222222-2222-2222-2222-222222222222"
	cat2 := "33333333-3333-3333-3333-333333333333"
	rec := do(t, r, http.MethodGet, "/transactions?accountIds="+testAccountID+","+acct2+","+testAccountID+
		"&categoryIds="+testCategoryID+","+cat2+
		"&tags=food,%20travel%20,food,", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	q := fake.query
	if len(q.AccountIDs) != 2 || q.AccountIDs[0] != testAccountID || q.AccountIDs[1] != acct2 {
		t.Errorf("AccountIDs = %v, want [%s %s]", q.AccountIDs, testAccountID, acct2)
	}
	if len(q.CategoryIDs) != 2 || q.CategoryIDs[0] != testCategoryID || q.CategoryIDs[1] != cat2 {
		t.Errorf("CategoryIDs = %v, want [%s %s]", q.CategoryIDs, testCategoryID, cat2)
	}
	if len(q.Tags) != 2 || q.Tags[0] != "food" || q.Tags[1] != "travel" {
		t.Errorf("Tags = %v, want [food travel]", q.Tags)
	}
}

func TestListTransactionsRejectsTooManyMultiValueItems(t *testing.T) {
	fake := &fakeTransactionStore{}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	tags := make([]string, 51)
	for i := range tags {
		tags[i] = fmt.Sprintf("tag-%d", i)
	}
	rec := do(t, r, http.MethodGet, "/transactions?tags="+strings.Join(tags, ","), "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.listCalled {
		t.Error("store must not be called when filter exceeds limit")
	}
}

func TestListTransactionTagsScopesToUserAndHousehold(t *testing.T) {
	t.Run("user scope", func(t *testing.T) {
		fake := &fakeTransactionStore{tags: []string{"food", "travel"}}
		r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

		rec := do(t, r, http.MethodGet, "/transactions/tags", "")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
		}
		if !fake.listTagsCalled || fake.scope != store.UserScope("u-1") {
			t.Errorf("called=%v scope=%+v", fake.listTagsCalled, fake.scope)
		}
		var body struct {
			Data []string `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body.Data) != 2 || body.Data[0] != "food" || body.Data[1] != "travel" {
			t.Errorf("data = %v, want [food travel]", body.Data)
		}
	})

	t.Run("household member", func(t *testing.T) {
		fake := &fakeTransactionStore{tags: []string{"shared"}}
		members := &fakeMembershipStore{roles: map[string]map[string]string{testHouseholdID: {"u-1": "member"}}}
		r := testTransactionRouterWithMembers(fake, &fakeAccountStore{}, &fakeCategoryStore{}, &fakeTransferStore{}, members, "u-1")

		rec := do(t, r, http.MethodGet, "/transactions/tags?ownerType=household&ownerId="+testHouseholdID, "")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
		}
		if fake.scope != store.HouseholdScope(testHouseholdID) {
			t.Errorf("scope = %+v, want household/%s", fake.scope, testHouseholdID)
		}
	})

	t.Run("household non-member forbidden", func(t *testing.T) {
		fake := &fakeTransactionStore{}
		r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

		rec := do(t, r, http.MethodGet, "/transactions/tags?ownerType=household&ownerId="+testHouseholdID, "")

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403 (body %s)", rec.Code, rec.Body.String())
		}
		if fake.listTagsCalled {
			t.Error("store must not be called for non-member")
		}
	})
}

func TestCreateTransactionValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing fields", `{}`},
		{"missing account", `{"amount":-1000,"date":"2026-11-30","type":"expense"}`},
		{"bad account", `{"accountId":"nope","amount":-1000,"date":"2026-11-30","type":"expense"}`},
		{"missing amount", `{"accountId":"` + testAccountID + `","date":"2026-11-30","type":"expense"}`},
		{"zero amount", `{"accountId":"` + testAccountID + `","amount":0,"date":"2026-11-30","type":"expense"}`},
		{"missing date", `{"accountId":"` + testAccountID + `","amount":-1000,"type":"expense"}`},
		{"bad date", `{"accountId":"` + testAccountID + `","amount":-1000,"date":"2026-02-30","type":"expense"}`},
		{"missing type", `{"accountId":"` + testAccountID + `","amount":-1000,"date":"2026-11-30"}`},
		{"transfer type", `{"accountId":"` + testAccountID + `","amount":-1000,"date":"2026-11-30","type":"transfer"}`},
		{"bad status", `{"accountId":"` + testAccountID + `","amount":-1000,"date":"2026-11-30","type":"expense","status":"done"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTransactionStore{}
			accounts := &fakeAccountStore{getAcct: brlAccount()}
			r := testTransactionRouter(fake, accounts, &fakeCategoryStore{}, "u-1")

			rec := do(t, r, http.MethodPost, "/transactions", tc.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
			}
			if code := decodeErrorCode(t, rec); code != "VALIDATION_ERROR" {
				t.Errorf("error.code = %q, want VALIDATION_ERROR", code)
			}
			if fake.createCalled {
				t.Error("store must not be called when validation fails")
			}
		})
	}
}

func TestCreateTransactionDerivesCurrencyAndNormalizes(t *testing.T) {
	owner := "u-1"
	fake := &fakeTransactionStore{}
	accounts := &fakeAccountStore{getAcct: brlAccount()}
	categories := &fakeCategoryStore{
		getCat: store.Category{ID: testCategoryID, Name: "Food", OwnerType: "user", OwnerUserID: &owner},
	}
	r := testTransactionRouter(fake, accounts, categories, "u-1")

	rec := do(t, r, http.MethodPost, "/transactions", `{
		"accountId":"`+testAccountID+`",
		"amount":-12000,
		"currency":"brl",
		"date":"2026-11-30",
		"description":"  Supermarket  ",
		"categoryId":"`+testCategoryID+`",
		"type":"expense",
		"status":"pending",
		"note":"  weekly  ",
		"tags":["  food ","", "weekly"]
	}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	f := fake.fields
	if f.AccountID != testAccountID || f.Currency != "BRL" || f.Amount != -12000 {
		t.Errorf("fields = %+v", f)
	}
	if f.Description == nil || *f.Description != "Supermarket" {
		t.Errorf("description = %v", f.Description)
	}
	if f.Note == nil || *f.Note != "weekly" {
		t.Errorf("note = %v", f.Note)
	}
	if f.CategoryID == nil || *f.CategoryID != testCategoryID {
		t.Errorf("categoryId = %v", f.CategoryID)
	}
	if f.Status != "pending" || len(f.Tags) != 2 || f.Tags[0] != "food" || f.Tags[1] != "weekly" {
		t.Errorf("fields = %+v", f)
	}
}

func TestCreateTransactionDefaultsStatusToPosted(t *testing.T) {
	fake := &fakeTransactionStore{}
	accounts := &fakeAccountStore{getAcct: brlAccount()}
	r := testTransactionRouter(fake, accounts, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodPost, "/transactions",
		`{"accountId":"`+testAccountID+`","amount":4500,"date":"2026-11-30","type":"income"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.fields.Status != "posted" {
		t.Errorf("status = %q, want posted", fake.fields.Status)
	}
	if fake.fields.Currency != "BRL" {
		t.Errorf("currency = %q, want BRL", fake.fields.Currency)
	}
}

func TestCreateTransactionRejectsCurrencyMismatch(t *testing.T) {
	fake := &fakeTransactionStore{}
	accounts := &fakeAccountStore{getAcct: brlAccount()}
	r := testTransactionRouter(fake, accounts, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodPost, "/transactions",
		`{"accountId":"`+testAccountID+`","amount":-1000,"currency":"USD","date":"2026-11-30","type":"expense"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.createCalled {
		t.Error("store must not be called with a mismatched currency")
	}
}

func TestCreateTransactionRejectsForeignAccount(t *testing.T) {
	fake := &fakeTransactionStore{}
	accounts := &fakeAccountStore{err: store.ErrAccountNotFound}
	r := testTransactionRouter(fake, accounts, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodPost, "/transactions",
		`{"accountId":"`+testAccountID+`","amount":-1000,"date":"2026-11-30","type":"expense"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.createCalled {
		t.Error("store must not be called for a foreign account")
	}
}

func TestCreateTransactionRejectsForeignCategory(t *testing.T) {
	fake := &fakeTransactionStore{}
	accounts := &fakeAccountStore{getAcct: brlAccount()}
	categories := &fakeCategoryStore{err: store.ErrCategoryNotFound}
	r := testTransactionRouter(fake, accounts, categories, "u-1")

	rec := do(t, r, http.MethodPost, "/transactions",
		`{"accountId":"`+testAccountID+`","amount":-1000,"date":"2026-11-30","type":"expense","categoryId":"`+testCategoryID+`"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.createCalled {
		t.Error("store must not be called for a foreign category")
	}
}

func TestGetTransactionHidesForeignRows(t *testing.T) {
	fake := &fakeTransactionStore{getScope: store.UserScope("u-2")}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodGet, "/transactions/"+testTransactionID, "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.getID != testTransactionID {
		t.Errorf("lookup = %q", fake.getID)
	}
}

func TestGetTransactionRejectsMalformedID(t *testing.T) {
	fake := &fakeTransactionStore{}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodGet, "/transactions/nope", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.getCalled {
		t.Error("store must not be called with a malformed id")
	}
}

func existingTransaction() store.Transaction {
	return store.Transaction{
		ID:         testTransactionID,
		AccountID:  testAccountID,
		Amount:     -12000,
		Currency:   "BRL",
		Date:       "2026-11-30",
		Type:       "expense",
		Status:     "posted",
		Source:     "manual",
		Tags:       []string{"food"},
		CategoryID: strPtr(testCategoryID),
	}
}

func TestUpdateTransactionMergesPatch(t *testing.T) {
	fake := &fakeTransactionStore{getTx: existingTransaction(), getScope: store.UserScope("u-1")}
	accounts := &fakeAccountStore{getAcct: brlAccount()}
	r := testTransactionRouter(fake, accounts, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodPatch, "/transactions/"+testTransactionID,
		`{"description":"  Rent  ","categoryId":null,"status":"scheduled"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if !fake.updateCalled || fake.updateID != testTransactionID {
		t.Errorf("update = %v %q", fake.updateCalled, fake.updateID)
	}
	f := fake.fields
	if f.AccountID != testAccountID || f.Amount != -12000 || f.Currency != "BRL" {
		t.Errorf("fields = %+v", f)
	}
	if f.Description == nil || *f.Description != "Rent" {
		t.Errorf("description = %v", f.Description)
	}
	if f.CategoryID != nil {
		t.Errorf("categoryId = %v, want nil", f.CategoryID)
	}
	if f.Status != "scheduled" {
		t.Errorf("status = %q, want scheduled", f.Status)
	}
}

func TestUpdateTransactionKeepsOmittedFields(t *testing.T) {
	owner := "u-1"
	fake := &fakeTransactionStore{getTx: existingTransaction(), getScope: store.UserScope("u-1")}
	accounts := &fakeAccountStore{getAcct: brlAccount()}
	categories := &fakeCategoryStore{
		getCat: store.Category{ID: testCategoryID, Name: "Food", OwnerType: "user", OwnerUserID: &owner},
	}
	r := testTransactionRouter(fake, accounts, categories, "u-1")

	rec := do(t, r, http.MethodPatch, "/transactions/"+testTransactionID, `{"note":"kept"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.fields.CategoryID == nil || *fake.fields.CategoryID != testCategoryID {
		t.Errorf("categoryId = %v, want %s", fake.fields.CategoryID, testCategoryID)
	}
	if fake.fields.Description != nil {
		t.Errorf("description = %v, want nil", fake.fields.Description)
	}
	if len(fake.fields.Tags) != 1 || fake.fields.Tags[0] != "food" {
		t.Errorf("tags = %v", fake.fields.Tags)
	}
}

func TestUpdateTransactionRejectsTransferLegs(t *testing.T) {
	leg := existingTransaction()
	leg.TransferID = strPtr("transfer-1")
	fake := &fakeTransactionStore{getTx: leg, getScope: store.UserScope("u-1")}
	r := testTransactionRouter(fake, &fakeAccountStore{getAcct: brlAccount()}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodPatch, "/transactions/"+testTransactionID, `{"amount":-1}`)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateCalled {
		t.Error("store must not update a transfer leg")
	}
}

func TestUpdateTransactionRejectsForeignRow(t *testing.T) {
	fake := &fakeTransactionStore{err: store.ErrTransactionNotFound}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodPatch, "/transactions/"+testTransactionID, `{"amount":-1}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.updateCalled {
		t.Error("store update must not be called for a foreign row")
	}
}

func TestDeleteTransactionScopes(t *testing.T) {
	fake := &fakeTransactionStore{getTx: existingTransaction(), getScope: store.UserScope("u-1")}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodDelete, "/transactions/"+testTransactionID, "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if fake.deleteID != testTransactionID {
		t.Errorf("delete = %q", fake.deleteID)
	}
}

func TestDeleteTransactionNotFound(t *testing.T) {
	fake := &fakeTransactionStore{err: store.ErrTransactionNotFound}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodDelete, "/transactions/"+testTransactionID, "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteTransactionRejectsMalformedID(t *testing.T) {
	fake := &fakeTransactionStore{}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "u-1")

	rec := do(t, r, http.MethodDelete, "/transactions/nope", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.deleteCalled {
		t.Error("store must not be called with a malformed id")
	}
}

func TestTransactionsRequireUserInContext(t *testing.T) {
	fake := &fakeTransactionStore{}
	r := testTransactionRouter(fake, &fakeAccountStore{}, &fakeCategoryStore{}, "")

	rec := do(t, r, http.MethodGet, "/transactions", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if fake.listCalled {
		t.Error("store must not be called without an authenticated user")
	}
}

func strPtr(v string) *string { return &v }
