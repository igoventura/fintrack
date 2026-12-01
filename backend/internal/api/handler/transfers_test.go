package handler

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/store"
)

const (
	testOtherAccountID = "55555555-5555-4555-8555-555555555555"
	testTransferID     = "44444444-4444-4444-8444-444444444444"
)

type fakeTransferAccounts struct {
	accounts map[string]store.Account
}

func (f *fakeTransferAccounts) ListAccounts(
	context.Context, store.OwnerScope, int, int,
) ([]store.Account, int64, error) {
	return nil, 0, nil
}

func (f *fakeTransferAccounts) GetAccount(_ context.Context, id string) (store.Account, error) {
	account, ok := f.accounts[id]
	if !ok {
		return store.Account{}, store.ErrAccountNotFound
	}
	return account, nil
}

func (f *fakeTransferAccounts) CreateAccount(
	context.Context, store.OwnerScope, store.AccountFields,
) (store.Account, error) {
	return store.Account{}, nil
}

func (f *fakeTransferAccounts) UpdateAccount(
	context.Context, string, store.OwnerScope, store.AccountFields,
) (store.Account, error) {
	return store.Account{}, store.ErrAccountNotFound
}

func (f *fakeTransferAccounts) DeleteAccount(context.Context, string) error {
	return store.ErrAccountNotFound
}

type fakeTransferStore struct {
	err      error
	owners   []store.OwnerScope
	fields   store.TransferFields
	userID   string
	deleteID string

	createCalled bool
	deleteCalled bool
}

func (f *fakeTransferStore) CreateTransfer(
	_ context.Context, userID string, fields store.TransferFields,
) (store.Transfer, error) {
	f.createCalled = true
	f.userID = userID
	f.fields = fields
	if f.err != nil {
		return store.Transfer{}, f.err
	}
	return store.Transfer{
		ID:                testTransferID,
		FromTransactionID: "out",
		ToTransactionID:   "in",
		Amount:            fields.Amount,
		Currency:          fields.Currency,
		Date:              fields.Date,
		Description:       fields.Description,
	}, nil
}

func (f *fakeTransferStore) GetTransferOwners(_ context.Context, _ string) ([]store.OwnerScope, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.owners != nil {
		return f.owners, nil
	}
	return []store.OwnerScope{store.UserScope("u-1"), store.UserScope("u-1")}, nil
}

func (f *fakeTransferStore) DeleteTransfer(_ context.Context, id string) error {
	f.deleteCalled = true
	f.deleteID = id
	return f.err
}

func testTransferRouter(
	transfers TransferStore, accounts AccountStore, userID string,
) *gin.Engine {
	return testTransferRouterWithMembers(transfers, accounts, &fakeMembershipStore{}, userID)
}

func testTransferRouterWithMembers(
	transfers TransferStore, accounts AccountStore, members MembershipStore, userID string,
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
	r.POST("/transfers", CreateTransfer(transfers, accounts, members))
	r.DELETE("/transfers/:id", DeleteTransfer(transfers, members))
	return r
}

func transferAccounts() *fakeTransferAccounts {
	owner := "u-1"
	return &fakeTransferAccounts{accounts: map[string]store.Account{
		testAccountID:      {ID: testAccountID, Name: "Checking", Currency: "BRL", OwnerType: "user", OwnerUserID: &owner},
		testOtherAccountID: {ID: testOtherAccountID, Name: "Savings", Currency: "BRL", OwnerType: "user", OwnerUserID: &owner},
	}}
}

func TestCreateTransferValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing fields", `{}`},
		{"missing target", `{"fromAccountId":"` + testAccountID + `","amount":1000,"date":"2026-11-30"}`},
		{"malformed source", `{"fromAccountId":"nope","toAccountId":"` + testOtherAccountID + `","amount":1000,"date":"2026-11-30"}`},
		{"same account", `{"fromAccountId":"` + testAccountID + `","toAccountId":"` + testAccountID + `","amount":1000,"date":"2026-11-30"}`},
		{"zero amount", `{"fromAccountId":"` + testAccountID + `","toAccountId":"` + testOtherAccountID + `","amount":0,"date":"2026-11-30"}`},
		{"negative amount", `{"fromAccountId":"` + testAccountID + `","toAccountId":"` + testOtherAccountID + `","amount":-1000,"date":"2026-11-30"}`},
		{"bad date", `{"fromAccountId":"` + testAccountID + `","toAccountId":"` + testOtherAccountID + `","amount":1000,"date":"2026-13-01"}`},
		{"unknown account", `{"fromAccountId":"99999999-9999-4999-8999-999999999999","toAccountId":"` + testOtherAccountID + `","amount":1000,"date":"2026-11-30"}`},
		{"currency mismatch", `{"fromAccountId":"` + testAccountID + `","toAccountId":"` + testOtherAccountID + `","amount":1000,"date":"2026-11-30","currency":"USD"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeTransferStore{}
			r := testTransferRouter(fake, transferAccounts(), "u-1")

			rec := do(t, r, http.MethodPost, "/transfers", tc.body)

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

func TestCreateTransferRejectsMismatchedCurrencies(t *testing.T) {
	owner := "u-1"
	accounts := transferAccounts()
	accounts.accounts[testOtherAccountID] = store.Account{
		ID: testOtherAccountID, Name: "Dollar", Currency: "USD", OwnerType: "user", OwnerUserID: &owner,
	}
	fake := &fakeTransferStore{}
	r := testTransferRouter(fake, accounts, "u-1")

	rec := do(t, r, http.MethodPost, "/transfers",
		`{"fromAccountId":"`+testAccountID+`","toAccountId":"`+testOtherAccountID+`","amount":1000,"date":"2026-11-30"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.createCalled {
		t.Error("store must not be called with mismatched currencies")
	}
}

func TestCreateTransferDerivesCurrencyAndDefaultsDescription(t *testing.T) {
	fake := &fakeTransferStore{}
	r := testTransferRouter(fake, transferAccounts(), "u-1")

	rec := do(t, r, http.MethodPost, "/transfers",
		`{"fromAccountId":"`+testAccountID+`","toAccountId":"`+testOtherAccountID+
			`","amount":10000,"currency":"brl","date":"2026-11-30"}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.userID != "u-1" {
		t.Errorf("scoped to %q, want u-1", fake.userID)
	}
	f := fake.fields
	if f.FromAccountID != testAccountID || f.ToAccountID != testOtherAccountID {
		t.Errorf("fields = %+v", f)
	}
	if f.Amount != 10000 || f.Currency != "BRL" || f.Date != "2026-11-30" {
		t.Errorf("fields = %+v", f)
	}
	if f.Description == nil || *f.Description != "Transfer" {
		t.Errorf("description = %v, want Transfer", f.Description)
	}
}

func TestDeleteTransferScopes(t *testing.T) {
	fake := &fakeTransferStore{}
	r := testTransferRouter(fake, transferAccounts(), "u-1")

	rec := do(t, r, http.MethodDelete, "/transfers/"+testTransferID, "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if fake.deleteID != testTransferID {
		t.Errorf("delete = %q, want %s", fake.deleteID, testTransferID)
	}
}

func TestDeleteTransferNotFound(t *testing.T) {
	fake := &fakeTransferStore{err: store.ErrTransferNotFound}
	r := testTransferRouter(fake, transferAccounts(), "u-1")

	rec := do(t, r, http.MethodDelete, "/transfers/"+testTransferID, "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestDeleteTransferRejectsMalformedID(t *testing.T) {
	fake := &fakeTransferStore{}
	r := testTransferRouter(fake, transferAccounts(), "u-1")

	rec := do(t, r, http.MethodDelete, "/transfers/nope", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.deleteCalled {
		t.Error("store must not be called with a malformed id")
	}
}

func TestTransfersRequireUserInContext(t *testing.T) {
	fake := &fakeTransferStore{}
	r := testTransferRouter(fake, transferAccounts(), "")

	rec := do(t, r, http.MethodPost, "/transfers", `{}`)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if fake.createCalled {
		t.Error("store must not be called without an authenticated user")
	}
}
