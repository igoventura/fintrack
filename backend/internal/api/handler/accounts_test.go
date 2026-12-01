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

const (
	testAccountID   = "11111111-1111-4111-8111-111111111111"
	testHouseholdID = "66666666-6666-4666-8666-666666666666"
	testUser1ID     = "77777777-7777-4777-8777-777777777777"
	testUser2ID     = "88888888-8888-4888-8888-888888888888"
)

type fakeMembershipStore struct {
	roles map[string]map[string]string // householdID -> userID -> role
	err   error
}

func (f *fakeMembershipStore) GetHouseholdRole(_ context.Context, householdID, userID string) (string, error) {
	if f == nil {
		return "", store.ErrNotHouseholdMember
	}
	if f.err != nil {
		return "", f.err
	}
	if members, ok := f.roles[householdID]; ok {
		if role, ok := members[userID]; ok {
			return role, nil
		}
	}
	return "", store.ErrNotHouseholdMember
}

type fakeAccountStore struct {
	list    []store.Account
	total   int64
	getAcct store.Account
	err     error

	listScope    store.OwnerScope
	getID        string
	createScope  store.OwnerScope
	createFields store.AccountFields
	updateScope  store.OwnerScope
	updateID     string
	updateFields store.AccountFields
	deleteID     string
	createCalled bool
	updateCalled bool
	deleteCalled bool
	listCalled   bool
	getCalled    bool
}

func (f *fakeAccountStore) ListAccounts(
	_ context.Context, scope store.OwnerScope, _, _ int,
) ([]store.Account, int64, error) {
	f.listCalled = true
	f.listScope = scope
	return f.list, f.total, f.err
}

func (f *fakeAccountStore) GetAccount(_ context.Context, id string) (store.Account, error) {
	f.getCalled = true
	f.getID = id
	if f.err != nil {
		return store.Account{}, f.err
	}
	return f.getAcct, nil
}

func (f *fakeAccountStore) CreateAccount(
	_ context.Context, scope store.OwnerScope, fields store.AccountFields,
) (store.Account, error) {
	f.createCalled = true
	f.createScope = scope
	f.createFields = fields
	if f.err != nil {
		return store.Account{}, f.err
	}
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	return store.Account{
		ID:               testAccountID,
		Name:             fields.Name,
		Type:             fields.Type,
		Currency:         fields.Currency,
		Balance:          fields.Balance,
		OwnerType:        ownerType,
		OwnerUserID:      ownerUserID,
		OwnerHouseholdID: ownerHouseholdID,
		Source:           "manual",
		Status:           "active",
	}, nil
}

func (f *fakeAccountStore) UpdateAccount(
	_ context.Context, id string, scope store.OwnerScope, fields store.AccountFields,
) (store.Account, error) {
	f.updateCalled = true
	f.updateScope = scope
	f.updateID = id
	f.updateFields = fields
	if f.err != nil {
		return store.Account{}, f.err
	}
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	return store.Account{
		ID:               id,
		Name:             fields.Name,
		Type:             fields.Type,
		Currency:         fields.Currency,
		Balance:          fields.Balance,
		OwnerType:        ownerType,
		OwnerUserID:      ownerUserID,
		OwnerHouseholdID: ownerHouseholdID,
		Source:           "manual",
		Status:           "active",
	}, nil
}

func (f *fakeAccountStore) DeleteAccount(_ context.Context, id string) error {
	f.deleteCalled = true
	f.deleteID = id
	return f.err
}

func testRouter(fake *fakeAccountStore, userID string) *gin.Engine {
	return testRouterWithMembers(fake, &fakeMembershipStore{}, userID)
}

func testRouterWithMembers(fake *fakeAccountStore, members MembershipStore, userID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if userID != "" {
			c.Set(middleware.ContextKeyUser, store.User{ID: userID, Email: "owner@example.com"})
			c.Set(middleware.ContextKeyUserID, userID)
		}
		c.Next()
	})
	r.GET("/accounts", ListAccounts(fake, members))
	r.POST("/accounts", CreateAccount(fake, members))
	r.GET("/accounts/:id", GetAccount(fake, members))
	r.PATCH("/accounts/:id", UpdateAccount(fake, members))
	r.DELETE("/accounts/:id", DeleteAccount(fake, members))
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
	if fake.listScope != store.UserScope("u-1") {
		t.Errorf("list scope = %+v, want user/u-1", fake.listScope)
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

func TestListAccountsScopesToHouseholdForMember(t *testing.T) {
	fake := &fakeAccountStore{list: []store.Account{{ID: testAccountID, OwnerType: "household"}}, total: 1}
	members := &fakeMembershipStore{roles: map[string]map[string]string{
		testHouseholdID: {testUser1ID: store.RoleMember},
	}}
	r := testRouterWithMembers(fake, members, testUser1ID)

	rec := do(t, r, http.MethodGet, "/accounts?ownerType=household&ownerId="+testHouseholdID, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.listScope != store.HouseholdScope(testHouseholdID) {
		t.Errorf("list scope = %+v, want household/%s", fake.listScope, testHouseholdID)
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

func TestListAccountsRejectsHouseholdScopeForNonMember(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, testUser2ID)

	rec := do(t, r, http.MethodGet, "/accounts?ownerType=household&ownerId="+testHouseholdID, "")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if fake.listCalled {
		t.Error("store must not be called for a non-member")
	}
}

func TestListAccountsRejectsHouseholdScopeWithoutOwnerID(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/accounts?ownerType=household", "")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if fake.listCalled {
		t.Error("store must not be called without ownerId")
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
		{"household missing id", `{"name":"Checking","type":"checking","currency":"BRL","ownerType":"household"}`},
		{"credit limit on checking", `{"name":"Checking","type":"checking","currency":"BRL","creditLimit":100}`},
		{"statementCloseDay on checking", `{"name":"Checking","type":"checking","currency":"BRL","statementCloseDay":10}`},
		{"statementCloseDay zero", `{"name":"Card","type":"credit_card","currency":"BRL","statementCloseDay":0}`},
		{"statementCloseDay over 31", `{"name":"Card","type":"credit_card","currency":"BRL","statementCloseDay":32}`},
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
	if fake.createScope != store.UserScope("u-1") {
		t.Errorf("created scope = %+v, want user/u-1", fake.createScope)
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

func TestCreateHouseholdAccountRoleRules(t *testing.T) {
	members := &fakeMembershipStore{roles: map[string]map[string]string{
		testHouseholdID: {
			testUser1ID: store.RoleAdmin,
			testUser2ID: store.RoleMember,
		},
	}}

	t.Run("admin succeeds", func(t *testing.T) {
		fake := &fakeAccountStore{}
		r := testRouterWithMembers(fake, members, testUser1ID)
		rec := do(t, r, http.MethodPost, "/accounts",
			`{"name":"Joint","type":"savings","currency":"BRL","ownerType":"household","ownerHouseholdId":"`+testHouseholdID+`"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
		}
		if fake.createScope != store.HouseholdScope(testHouseholdID) {
			t.Errorf("scope = %+v", fake.createScope)
		}
	})

	t.Run("member forbidden", func(t *testing.T) {
		fake := &fakeAccountStore{}
		r := testRouterWithMembers(fake, members, testUser2ID)
		rec := do(t, r, http.MethodPost, "/accounts",
			`{"name":"Joint","type":"savings","currency":"BRL","ownerType":"household","ownerHouseholdId":"`+testHouseholdID+`"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
		if fake.createCalled {
			t.Error("store must not be called for household member")
		}
	})
}

func TestCreateCreditCardKeepsLimit(t *testing.T) {
	fake := &fakeAccountStore{}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPost, "/accounts",
		`{"name":"Card","type":"credit_card","currency":"BRL","creditLimit":500000,"statementCloseDay":15,"balance":-80000}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.createFields.CreditLimit == nil || *fake.createFields.CreditLimit != 500000 {
		t.Errorf("creditLimit = %v, want 500000", fake.createFields.CreditLimit)
	}
	if fake.createFields.StatementCloseDay == nil || *fake.createFields.StatementCloseDay != 15 {
		t.Errorf("statementCloseDay = %v, want 15", fake.createFields.StatementCloseDay)
	}
	if fake.createFields.Balance != -80000 {
		t.Errorf("balance = %d, want -80000", fake.createFields.Balance)
	}
}

func TestGetAccountHidesOtherUsersAccounts(t *testing.T) {
	other := "u-2"
	fake := &fakeAccountStore{getAcct: store.Account{ID: testAccountID, OwnerType: "user", OwnerUserID: &other}}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/accounts/"+testAccountID, "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.getID != testAccountID {
		t.Errorf("lookup = %q, want %s", fake.getID, testAccountID)
	}
}

func TestGetAccountSharedHouseholdReturns403ForNonMember(t *testing.T) {
	hh := testHouseholdID
	fake := &fakeAccountStore{getAcct: store.Account{ID: testAccountID, OwnerType: "household", OwnerHouseholdID: &hh}}
	r := testRouter(fake, testUser2ID)

	rec := do(t, r, http.MethodGet, "/accounts/"+testAccountID, "")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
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
	owner := "u-1"
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Old", Type: "checking", Currency: "BRL",
			OwnerType: "user", OwnerUserID: &owner, Source: "manual", Status: "active",
		},
	}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID, `{"name":"  New  "}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if !fake.updateCalled || fake.updateScope != store.UserScope("u-1") || fake.updateID != testAccountID {
		t.Errorf("update = %v %+v/%q", fake.updateCalled, fake.updateScope, fake.updateID)
	}
	if fake.updateFields.Name != "New" || fake.updateFields.Type != "checking" {
		t.Errorf("fields = %+v", fake.updateFields)
	}
}

func TestUpdateAccountTogglesOwnership(t *testing.T) {
	owner := testUser1ID
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Checking", Type: "checking", Currency: "BRL",
			OwnerType: "user", OwnerUserID: &owner, Source: "manual", Status: "active",
		},
	}
	members := &fakeMembershipStore{roles: map[string]map[string]string{
		testHouseholdID: {testUser1ID: store.RoleOwner},
	}}
	r := testRouterWithMembers(fake, members, testUser1ID)

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID,
		`{"ownerType":"household","ownerHouseholdId":"`+testHouseholdID+`"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateScope != store.HouseholdScope(testHouseholdID) {
		t.Errorf("scope = %+v, want household/%s", fake.updateScope, testHouseholdID)
	}
}

func TestUpdateAccountClearsCreditLimitWhenLeavingCreditCard(t *testing.T) {
	limit := int64(500000)
	closeDay := 10
	owner := "u-1"
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Card", Type: "credit_card", Currency: "BRL",
			CreditLimit: &limit, StatementCloseDay: &closeDay, OwnerType: "user", OwnerUserID: &owner, Source: "manual", Status: "active",
		},
	}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID, `{"type":"checking"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateFields.Type != "checking" || fake.updateFields.CreditLimit != nil || fake.updateFields.StatementCloseDay != nil {
		t.Errorf("fields = %+v, want checking with nil creditLimit and nil statementCloseDay", fake.updateFields)
	}
}

func TestUpdateAccountClearsNullableFields(t *testing.T) {
	limit := int64(500000)
	closeDay := 10
	institution := "Nubank"
	owner := "u-1"
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Card", Type: "credit_card", Currency: "BRL",
			Institution: &institution, CreditLimit: &limit, StatementCloseDay: &closeDay,
			OwnerType: "user", OwnerUserID: &owner, Source: "manual", Status: "active",
		},
	}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/accounts/"+testAccountID,
		`{"institution":null,"creditLimit":null,"statementCloseDay":null}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateFields.Institution != nil {
		t.Errorf("institution = %v, want nil", fake.updateFields.Institution)
	}
	if fake.updateFields.CreditLimit != nil {
		t.Errorf("creditLimit = %v, want nil", fake.updateFields.CreditLimit)
	}
	if fake.updateFields.StatementCloseDay != nil {
		t.Errorf("statementCloseDay = %v, want nil", fake.updateFields.StatementCloseDay)
	}
}

func TestUpdateAccountKeepsOmittedNullableFields(t *testing.T) {
	limit := int64(500000)
	closeDay := 10
	institution := "Nubank"
	owner := "u-1"
	fake := &fakeAccountStore{
		getAcct: store.Account{
			ID: testAccountID, Name: "Card", Type: "credit_card", Currency: "BRL",
			Institution: &institution, CreditLimit: &limit, StatementCloseDay: &closeDay,
			OwnerType: "user", OwnerUserID: &owner, Source: "manual", Status: "active",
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
	if fake.updateFields.StatementCloseDay == nil || *fake.updateFields.StatementCloseDay != 10 {
		t.Errorf("statementCloseDay = %v, want 10", fake.updateFields.StatementCloseDay)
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
	owner := "u-1"
	fake := &fakeAccountStore{
		getAcct: store.Account{ID: testAccountID, OwnerType: "user", OwnerUserID: &owner},
	}
	r := testRouter(fake, "u-1")

	rec := do(t, r, http.MethodDelete, "/accounts/"+testAccountID, "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if fake.deleteID != testAccountID {
		t.Errorf("delete = %q, want %s", fake.deleteID, testAccountID)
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
