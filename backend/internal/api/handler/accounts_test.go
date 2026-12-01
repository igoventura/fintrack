package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/store"
)

const testAccountID = "11111111-1111-4111-8111-111111111111"

type fakeAccountStore struct {
	list    []store.Account
	total   int64
	getAcct store.Account
	err     error

	listUser     string
	getUser      string
	getID        string
	createUser   string
	createFields store.AccountFields
	updateUser   string
	updateID     string
	updateFields store.AccountFields
	deleteUser   string
	deleteID     string
	createCalled bool
	updateCalled bool
	deleteCalled bool
	listCalled   bool
	getCalled    bool
}

func (f *fakeAccountStore) ListAccounts(_ context.Context, userID string, _, _ int) ([]store.Account, int64, error) {
	f.listCalled = true
	f.listUser = userID
	return f.list, f.total, f.err
}

func (f *fakeAccountStore) GetAccount(_ context.Context, userID, id string) (store.Account, error) {
	f.getCalled = true
	f.getUser = userID
	f.getID = id
	if f.err != nil {
		return store.Account{}, f.err
	}
	return f.getAcct, nil
}

func (f *fakeAccountStore) CreateAccount(_ context.Context, userID string, fields store.AccountFields) (store.Account, error) {
	f.createCalled = true
	f.createUser = userID
	f.createFields = fields
	if f.err != nil {
		return store.Account{}, f.err
	}
	owner := userID
	return store.Account{
		ID:          testAccountID,
		Name:        fields.Name,
		Type:        fields.Type,
		Currency:    fields.Currency,
		Balance:     fields.Balance,
		OwnerType:   "user",
		OwnerUserID: &owner,
		Source:      "manual",
		Status:      "active",
	}, nil
}

func (f *fakeAccountStore) UpdateAccount(_ context.Context, userID, id string, fields store.AccountFields) (store.Account, error) {
	f.updateCalled = true
	f.updateUser = userID
	f.updateID = id
	f.updateFields = fields
	if f.err != nil {
		return store.Account{}, f.err
	}
	owner := userID
	return store.Account{
		ID:          id,
		Name:        fields.Name,
		Type:        fields.Type,
		Currency:    fields.Currency,
		Balance:     fields.Balance,
		OwnerType:   "user",
		OwnerUserID: &owner,
		Source:      "manual",
		Status:      "active",
	}, nil
}

func (f *fakeAccountStore) DeleteAccount(_ context.Context, userID, id string) error {
	f.deleteCalled = true
	f.deleteUser = userID
	f.deleteID = id
	return f.err
}

func testRouter(fake *fakeAccountStore, userID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if userID != "" {
			c.Set(middleware.ContextKeyUser, store.User{ID: userID, Email: "owner@example.com"})
			c.Set(middleware.ContextKeyUserID, userID)
		}
		c.Next()
	})
	r.GET("/accounts", ListAccounts(fake))
	r.POST("/accounts", CreateAccount(fake))
	r.GET("/accounts/:id", GetAccount(fake))
	r.PATCH("/accounts/:id", UpdateAccount(fake))
	r.DELETE("/accounts/:id", DeleteAccount(fake))
	return r
}

func do(t *testing.T, r *gin.Engine, method, path string, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func decodeErrorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error envelope: %v (body %q)", err, rec.Body.String())
	}
	return body.Error.Code
}

func TestListAccountsScopesToCaller(t *testing.T) {
	fake := &fakeAccountStore{list: []store.Account{{ID: testAccountID, OwnerType: "user"}}, total: 1}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/accounts?limit=10&offset=0", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.listUser != "u-1" {
		t.Errorf("list scoped to user %q, want u-1", fake.listUser)
	}

	var body struct {
		Data []store.Account `json:"data"`
		Meta struct {
			Limit  int   `json:"limit"`
			Offset int   `json:"offset"`
			Total  int64 `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Data) != 1 || body.Meta.Total != 1 || body.Meta.Limit != 10 {
		t.Errorf("body = %+v", body)
	}
}

func TestListAccountsRejectsForeignScope(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/accounts?ownerId=u-2", "")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if code := decodeErrorCode(t, rec); code != "FORBIDDEN" {
		t.Errorf("error.code = %q, want FORBIDDEN", code)
	}
	if fake.listCalled {
		t.Error("store must not be called for a foreign scope")
	}
}

func TestListAccountsRejectsHouseholdScopeForNow(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/accounts?ownerType=household", "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if fake.listCalled {
		t.Error("store must not be called for an unsupported scope")
	}
}

func TestListAccountsRejectsBadPagination(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/accounts?limit=0", "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestCreateAccountValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing fields", `{}`},
		{"missing type", `{"name":"Checking","currency":"BRL"}`},
		{"bad type", `{"name":"Checking","type":"crypto","currency":"BRL"}`},
		{"bad currency", `{"name":"Checking","type":"checking","currency":"BR"}`},
		{"blank name", `{"name":"   ","type":"checking","currency":"BRL"}`},
		{"household owner", `{"name":"Checking","type":"checking","currency":"BRL","ownerType":"household"}`},
		{"credit limit on checking", `{"name":"Checking","type":"checking","currency":"BRL","creditLimit":100}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeAccountStore{}
			r := testRouter(fake, "u-1")

			rec := do(t, r, http.MethodPost, "/accounts", tc.body)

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

func TestCreateAccountOwnsWithCaller(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPost, "/accounts",
		`{"name":"  Checking  ","type":"checking","currency":"brl","balance":125000}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.createUser != "u-1" {
		t.Errorf("created for user %q, want u-1", fake.createUser)
	}
	if fake.createFields.Name != "Checking" || fake.createFields.Currency != "BRL" {
		t.Errorf("fields = %+v", fake.createFields)
	}

	var body store.Account
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.OwnerType != "user" || body.OwnerUserID == nil || *body.OwnerUserID != "u-1" {
		t.Errorf("owner = %s/%v, want user/u-1", body.OwnerType, body.OwnerUserID)
	}
}

func TestCreateCreditCardKeepsLimit(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPost, "/accounts",
		`{"name":"Card","type":"credit_card","currency":"BRL","creditLimit":500000,"balance":-80000}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.createFields.CreditLimit == nil || *fake.createFields.CreditLimit != 500000 {
		t.Errorf("creditLimit = %v, want 500000", fake.createFields.CreditLimit)
	}
	if fake.createFields.Balance != -80000 {
		t.Errorf("balance = %d, want -80000", fake.createFields.Balance)
	}
}

func TestGetAccountHidesOtherUsersAccounts(t *testing.T) {
	fake := &fakeAccountStore{err: store.ErrAccountNotFound}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/accounts/"+testAccountID, "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.getUser != "u-1" || fake.getID != testAccountID {
		t.Errorf("lookup = %q/%q, want u-1/%s", fake.getUser, fake.getID, testAccountID)
	}
}

func TestGetAccountRejectsMalformedID(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/accounts/not-a-uuid", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.getCalled {
		t.Error("store must not be called with a malformed id")
	}
}

func TestUpdateAccountMergesPatchAndScopes(t *testing.T) {
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Old", Type: "checking", Currency: "BRL",
			OwnerType: "user", Source: "manual", Status: "active",
		},
	}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID, `{"name":"  New  "}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if !fake.updateCalled || fake.updateUser != "u-1" || fake.updateID != testAccountID {
		t.Errorf("update = %v %q/%q", fake.updateCalled, fake.updateUser, fake.updateID)
	}
	if fake.updateFields.Name != "New" || fake.updateFields.Type != "checking" {
		t.Errorf("fields = %+v", fake.updateFields)
	}
}

func TestUpdateAccountClearsCreditLimitWhenLeavingCreditCard(t *testing.T) {
	limit := int64(500000)
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Card", Type: "credit_card", Currency: "BRL",
			CreditLimit: &limit, OwnerType: "user", Source: "manual", Status: "active",
		},
	}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID, `{"type":"checking"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateFields.Type != "checking" || fake.updateFields.CreditLimit != nil {
		t.Errorf("fields = %+v, want checking with nil creditLimit", fake.updateFields)
	}
}

func TestUpdateAccountClearsNullableFields(t *testing.T) {
	limit := int64(500000)
	institution := "Nubank"
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Card", Type: "credit_card", Currency: "BRL",
			Institution: &institution, CreditLimit: &limit,
			OwnerType: "user", Source: "manual", Status: "active",
		},
	}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID,
		`{"institution":null,"creditLimit":null}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateFields.Institution != nil {
		t.Errorf("institution = %v, want nil", fake.updateFields.Institution)
	}
	if fake.updateFields.CreditLimit != nil {
		t.Errorf("creditLimit = %v, want nil", fake.updateFields.CreditLimit)
	}
}

func TestUpdateAccountKeepsOmittedNullableFields(t *testing.T) {
	limit := int64(500000)
	institution := "Nubank"
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Card", Type: "credit_card", Currency: "BRL",
			Institution: &institution, CreditLimit: &limit,
			OwnerType: "user", Source: "manual", Status: "active",
		},
	}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID, `{"name":"Renamed"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateFields.Institution == nil || *fake.updateFields.Institution != "Nubank" {
		t.Errorf("institution = %v, want Nubank", fake.updateFields.Institution)
	}
	if fake.updateFields.CreditLimit == nil || *fake.updateFields.CreditLimit != 500000 {
		t.Errorf("creditLimit = %v, want 500000", fake.updateFields.CreditLimit)
	}
}

func TestUpdateAccountRejectsForeignAccount(t *testing.T) {
	fake := &fakeAccountStore{err: store.ErrAccountNotFound}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID, `{"name":"New"}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.updateCalled {
		t.Error("store update must not be called for a foreign account")
	}
}

func TestDeleteAccountScopesAndSoftDeletes(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodDelete, "/accounts/"+testAccountID, "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if fake.deleteUser != "u-1" || fake.deleteID != testAccountID {
		t.Errorf("delete = %q/%q, want u-1/%s", fake.deleteUser, fake.deleteID, testAccountID)
	}
}

func TestDeleteAccountNotFound(t *testing.T) {
	fake := &fakeAccountStore{err: store.ErrAccountNotFound}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodDelete, "/accounts/"+testAccountID, "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteAccountRejectsMalformedID(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodDelete, "/accounts/nope", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.deleteCalled {
		t.Error("store must not be called with a malformed id")
	}
}

func TestAccountsRequireUserInContext(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "")

	rec := do(t, r, http.MethodGet, "/accounts", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if fake.listCalled {
		t.Error("store must not be called without an authenticated user")
	}
}
