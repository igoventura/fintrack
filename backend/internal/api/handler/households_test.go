package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/middleware"
	"github.com/igoventura/fintrack/backend/internal/store"
)

const testUser3ID = "99999999-9999-4999-8999-999999999999"

type fakeHouseholdStore struct {
	households map[string]store.Household
	roles      map[string]map[string]string // householdID -> userID -> role
	members    map[string][]store.HouseholdMember
	err        error
	deleteErr  error
	addErr     error
	updateErr  error
	removeErr  error

	createdName  string
	updatedName  string
	deletedID    string
	addedEmail   string
	addedRole    string
	updatedRole  string
	removedUser  string
	createCalled bool
	updateCalled bool
	deleteCalled bool
	addCalled    bool
	roleCalled   bool
	removeCalled bool
}

func (f *fakeHouseholdStore) GetHouseholdRole(_ context.Context, householdID, userID string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	if m, ok := f.roles[householdID]; ok {
		if r, ok := m[userID]; ok {
			return r, nil
		}
	}
	return "", store.ErrNotHouseholdMember
}

func (f *fakeHouseholdStore) ListHouseholds(_ context.Context, userID string, _, _ int) ([]store.Household, int64, error) {
	if f.err != nil {
		return nil, 0, f.err
	}
	out := make([]store.Household, 0)
	for id, h := range f.households {
		if r, ok := f.roles[id][userID]; ok {
			h.Role = r
			out = append(out, h)
		}
	}
	return out, int64(len(out)), nil
}

func (f *fakeHouseholdStore) GetHousehold(_ context.Context, id string) (store.Household, error) {
	if f.err != nil {
		return store.Household{}, f.err
	}
	h, ok := f.households[id]
	if !ok {
		return store.Household{}, store.ErrHouseholdNotFound
	}
	return h, nil
}

func (f *fakeHouseholdStore) CreateHousehold(_ context.Context, userID, name string) (store.Household, error) {
	f.createCalled = true
	f.createdName = name
	if f.err != nil {
		return store.Household{}, f.err
	}
	return store.Household{ID: testHouseholdID, Name: name, CreatedBy: userID, Role: store.RoleOwner}, nil
}

func (f *fakeHouseholdStore) UpdateHousehold(_ context.Context, id, name string) (store.Household, error) {
	f.updateCalled = true
	f.updatedName = name
	if f.err != nil {
		return store.Household{}, f.err
	}
	h, ok := f.households[id]
	if !ok {
		return store.Household{}, store.ErrHouseholdNotFound
	}
	h.Name = name
	return h, nil
}

func (f *fakeHouseholdStore) DeleteHousehold(_ context.Context, id string) error {
	f.deleteCalled = true
	f.deletedID = id
	if f.deleteErr != nil {
		return f.deleteErr
	}
	return f.err
}

func (f *fakeHouseholdStore) ListHouseholdMembers(_ context.Context, householdID string, _, _ int) ([]store.HouseholdMember, int64, error) {
	if f.err != nil {
		return nil, 0, f.err
	}
	list := f.members[householdID]
	return list, int64(len(list)), nil
}

func (f *fakeHouseholdStore) AddHouseholdMemberByEmail(_ context.Context, householdID, email, role string) (store.HouseholdMember, error) {
	f.addCalled = true
	f.addedEmail = email
	f.addedRole = role
	if f.addErr != nil {
		return store.HouseholdMember{}, f.addErr
	}
	return store.HouseholdMember{
		HouseholdID: householdID,
		UserID:      testUser2ID,
		Role:        role,
		User:        store.MemberUser{ID: testUser2ID, Email: email, DisplayName: "Mara"},
	}, nil
}

func (f *fakeHouseholdStore) UpdateHouseholdMemberRole(_ context.Context, householdID, targetUserID, role string) (store.HouseholdMember, error) {
	f.roleCalled = true
	f.updatedRole = role
	if f.updateErr != nil {
		return store.HouseholdMember{}, f.updateErr
	}
	return store.HouseholdMember{
		HouseholdID: householdID,
		UserID:      targetUserID,
		Role:        role,
		User:        store.MemberUser{ID: targetUserID, Email: "mara@example.com", DisplayName: "Mara"},
	}, nil
}

func (f *fakeHouseholdStore) RemoveHouseholdMember(_ context.Context, _, targetUserID string) error {
	f.removeCalled = true
	f.removedUser = targetUserID
	return f.removeErr
}

func testHouseholdRouter(households HouseholdStore, userID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if userID != "" {
			c.Set(middleware.ContextKeyUser, store.User{ID: userID, Email: "igo@example.com"})
			c.Set(middleware.ContextKeyUserID, userID)
		}
		c.Next()
	})
	r.GET("/households", ListHouseholds(households))
	r.POST("/households", CreateHousehold(households))
	r.GET("/households/:id", GetHousehold(households))
	r.PATCH("/households/:id", UpdateHousehold(households))
	r.DELETE("/households/:id", DeleteHousehold(households))
	r.GET("/households/:id/members", ListHouseholdMembers(households))
	r.POST("/households/:id/members", AddHouseholdMember(households))
	r.PATCH("/households/:id/members/:userId", UpdateHouseholdMemberRole(households))
	r.DELETE("/households/:id/members/:userId", RemoveHouseholdMember(households))
	return r
}

func seededHouseholdStore() *fakeHouseholdStore {
	return &fakeHouseholdStore{
		households: map[string]store.Household{
			testHouseholdID: {ID: testHouseholdID, Name: "Casa", CreatedBy: testUser1ID},
		},
		roles: map[string]map[string]string{
			testHouseholdID: {
				testUser1ID: store.RoleOwner,
				testUser2ID: store.RoleAdmin,
				testUser3ID: store.RoleMember,
			},
		},
		members: map[string][]store.HouseholdMember{
			testHouseholdID: {
				{HouseholdID: testHouseholdID, UserID: testUser1ID, Role: store.RoleOwner,
					User: store.MemberUser{ID: testUser1ID, Email: "igo@example.com", DisplayName: "Igo"}},
				{HouseholdID: testHouseholdID, UserID: testUser2ID, Role: store.RoleAdmin,
					User: store.MemberUser{ID: testUser2ID, Email: "mara@example.com", DisplayName: "Mara"}},
				{HouseholdID: testHouseholdID, UserID: testUser3ID, Role: store.RoleMember,
					User: store.MemberUser{ID: testUser3ID, Email: "leo@example.com", DisplayName: "Leo"}},
			},
		},
	}
}

func TestHouseholdsCRUD(t *testing.T) {
	t.Run("create trims name and assigns owner", func(t *testing.T) {
		fake := seededHouseholdStore()
		r := testHouseholdRouter(fake, testUser1ID)

		rec := do(t, r, http.MethodPost, "/households", `{"name":"  Casa  "}`)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
		}
		if fake.createdName != "Casa" {
			t.Errorf("createdName = %q, want Casa", fake.createdName)
		}
		var h store.Household
		if err := json.Unmarshal(rec.Body.Bytes(), &h); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if h.Role != store.RoleOwner {
			t.Errorf("role = %q, want owner", h.Role)
		}
	})

	t.Run("list returns caller households", func(t *testing.T) {
		fake := seededHouseholdStore()
		r := testHouseholdRouter(fake, testUser3ID)

		rec := do(t, r, http.MethodGet, "/households", "")

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var body struct {
			Data []store.Household `json:"data"`
			Meta struct {
				Total int64 `json:"total"`
			} `json:"meta"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(body.Data) != 1 || body.Data[0].Role != store.RoleMember {
			t.Errorf("body = %+v", body)
		}
	})

	t.Run("get rejects non-member with 403", func(t *testing.T) {
		fake := seededHouseholdStore()
		r := testHouseholdRouter(fake, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")

		rec := do(t, r, http.MethodGet, "/households/"+testHouseholdID, "")

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("rename allowed for admin, forbidden for member", func(t *testing.T) {
		fake := seededHouseholdStore()
		rAdmin := testHouseholdRouter(fake, testUser2ID)
		rec := do(t, rAdmin, http.MethodPatch, "/households/"+testHouseholdID, `{"name":"Home"}`)
		if rec.Code != http.StatusOK {
			t.Fatalf("admin rename status = %d, want 200", rec.Code)
		}

		rMember := testHouseholdRouter(fake, testUser3ID)
		rec = do(t, rMember, http.MethodPatch, "/households/"+testHouseholdID, `{"name":"Nope"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("member rename status = %d, want 403", rec.Code)
		}
	})

	t.Run("delete owner only and blocked while shared accounts exist", func(t *testing.T) {
		fake := seededHouseholdStore()
		rAdmin := testHouseholdRouter(fake, testUser2ID)
		rec := do(t, rAdmin, http.MethodDelete, "/households/"+testHouseholdID, "")
		if rec.Code != http.StatusForbidden {
			t.Fatalf("admin delete status = %d, want 403", rec.Code)
		}

		fake.deleteErr = store.ErrHouseholdHasAccounts
		rOwner := testHouseholdRouter(fake, testUser1ID)
		rec = do(t, rOwner, http.MethodDelete, "/households/"+testHouseholdID, "")
		if rec.Code != http.StatusConflict {
			t.Fatalf("delete with accounts status = %d, want 409", rec.Code)
		}

		fake.deleteErr = nil
		rec = do(t, rOwner, http.MethodDelete, "/households/"+testHouseholdID, "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("owner delete status = %d, want 204", rec.Code)
		}
	})
}

func TestHouseholdMembershipRules(t *testing.T) {
	t.Run("add member direct by email", func(t *testing.T) {
		fake := seededHouseholdStore()
		r := testHouseholdRouter(fake, testUser2ID) // admin

		rec := do(t, r, http.MethodPost, "/households/"+testHouseholdID+"/members",
			`{"email":"new@example.com","role":"member"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
		}
		if fake.addedEmail != "new@example.com" || fake.addedRole != store.RoleMember {
			t.Errorf("added = %q/%q", fake.addedEmail, fake.addedRole)
		}
	})

	t.Run("admin cannot add owner", func(t *testing.T) {
		fake := seededHouseholdStore()
		r := testHouseholdRouter(fake, testUser2ID)

		rec := do(t, r, http.MethodPost, "/households/"+testHouseholdID+"/members",
			`{"email":"new@example.com","role":"owner"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
		if fake.addCalled {
			t.Error("store must not be called when admin attempts to assign owner")
		}
	})

	t.Run("member cannot add member", func(t *testing.T) {
		fake := seededHouseholdStore()
		r := testHouseholdRouter(fake, testUser3ID)

		rec := do(t, r, http.MethodPost, "/households/"+testHouseholdID+"/members",
			`{"email":"new@example.com"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("add unknown email returns 404 and duplicate returns 409", func(t *testing.T) {
		fake := seededHouseholdStore()
		fake.addErr = store.ErrUserNotFound
		r := testHouseholdRouter(fake, testUser1ID)

		rec := do(t, r, http.MethodPost, "/households/"+testHouseholdID+"/members",
			`{"email":"missing@example.com"}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("missing user status = %d, want 404", rec.Code)
		}

		fake.addErr = store.ErrMemberAlreadyExists
		rec = do(t, r, http.MethodPost, "/households/"+testHouseholdID+"/members",
			`{"email":"mara@example.com"}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("duplicate member status = %d, want 409", rec.Code)
		}
	})

	t.Run("role change enforces owner transfer and last-owner invariant", func(t *testing.T) {
		fake := seededHouseholdStore()
		rAdmin := testHouseholdRouter(fake, testUser2ID)

		// Admin cannot demote owner.
		rec := do(t, rAdmin, http.MethodPatch, "/households/"+testHouseholdID+"/members/"+testUser1ID,
			`{"role":"member"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("admin demote owner status = %d, want 403", rec.Code)
		}

		// Admin cannot promote member to owner.
		rec = do(t, rAdmin, http.MethodPatch, "/households/"+testHouseholdID+"/members/"+testUser3ID,
			`{"role":"owner"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("admin promote to owner status = %d, want 403", rec.Code)
		}

		// Owner demoting last owner returns 409.
		fake.updateErr = store.ErrLastHouseholdOwner
		rOwner := testHouseholdRouter(fake, testUser1ID)
		rec = do(t, rOwner, http.MethodPatch, "/households/"+testHouseholdID+"/members/"+testUser1ID,
			`{"role":"admin"}`)
		if rec.Code != http.StatusConflict {
			t.Fatalf("last owner demote status = %d, want 409", rec.Code)
		}
	})

	t.Run("remove member enforces roles and last-owner invariant", func(t *testing.T) {
		fake := seededHouseholdStore()
		// Admin cannot remove owner.
		rAdmin := testHouseholdRouter(fake, testUser2ID)
		rec := do(t, rAdmin, http.MethodDelete, "/households/"+testHouseholdID+"/members/"+testUser1ID, "")
		if rec.Code != http.StatusForbidden {
			t.Fatalf("admin remove owner status = %d, want 403", rec.Code)
		}

		// Member cannot remove another member, but can leave themselves.
		rMember := testHouseholdRouter(fake, testUser3ID)
		rec = do(t, rMember, http.MethodDelete, "/households/"+testHouseholdID+"/members/"+testUser2ID, "")
		if rec.Code != http.StatusForbidden {
			t.Fatalf("member remove other status = %d, want 403", rec.Code)
		}
		rec = do(t, rMember, http.MethodDelete, "/households/"+testHouseholdID+"/members/"+testUser3ID, "")
		if rec.Code != http.StatusNoContent {
			t.Fatalf("member self-leave status = %d, want 204", rec.Code)
		}
	})
}

func TestSharedAccountTransactionsAndTransfersAuthorization(t *testing.T) {
	hh := testHouseholdID
	members := &fakeMembershipStore{roles: map[string]map[string]string{
		testHouseholdID: {
			testUser1ID: store.RoleOwner,
			testUser3ID: store.RoleMember,
		},
	}}
	sharedAccount := store.Account{
		ID: testAccountID, Name: "Joint", Currency: "BRL",
		OwnerType: store.OwnerTypeHousehold, OwnerHouseholdID: &hh,
	}
	sharedAccount2 := store.Account{
		ID: testOtherAccountID, Name: "Joint 2", Currency: "BRL",
		OwnerType: store.OwnerTypeHousehold, OwnerHouseholdID: &hh,
	}

	t.Run("household member can create transaction on shared account", func(t *testing.T) {
		txs := &fakeTransactionStore{}
		accts := &fakeAccountStore{getAcct: sharedAccount}
		r := testTransactionRouterWithMembers(txs, accts, &fakeCategoryStore{}, &fakeTransferStore{}, members, testUser3ID)

		rec := do(t, r, http.MethodPost, "/transactions",
			`{"accountId":"`+testAccountID+`","amount":-5000,"date":"2026-12-01","type":"expense"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("member tx create status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
		}
	})

	t.Run("non-member gets 403 creating transaction on shared account", func(t *testing.T) {
		txs := &fakeTransactionStore{}
		accts := &fakeAccountStore{getAcct: sharedAccount}
		r := testTransactionRouterWithMembers(txs, accts, &fakeCategoryStore{}, &fakeTransferStore{}, members, testUser2ID)

		rec := do(t, r, http.MethodPost, "/transactions",
			`{"accountId":"`+testAccountID+`","amount":-5000,"date":"2026-12-01","type":"expense"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("non-member tx create status = %d, want 403", rec.Code)
		}
	})

	t.Run("member can transfer between shared accounts; non-member gets 403", func(t *testing.T) {
		accts := &fakeTransferAccounts{accounts: map[string]store.Account{
			testAccountID:      sharedAccount,
			testOtherAccountID: sharedAccount2,
		}}

		tr := &fakeTransferStore{}
		rMember := testTransferRouterWithMembers(tr, accts, members, testUser3ID)
		rec := do(t, rMember, http.MethodPost, "/transfers",
			`{"fromAccountId":"`+testAccountID+`","toAccountId":"`+testOtherAccountID+`","amount":1000,"date":"2026-12-01"}`)
		if rec.Code != http.StatusCreated {
			t.Fatalf("member transfer status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
		}

		tr2 := &fakeTransferStore{}
		rOutsider := testTransferRouterWithMembers(tr2, accts, members, testUser2ID)
		rec = do(t, rOutsider, http.MethodPost, "/transfers",
			`{"fromAccountId":"`+testAccountID+`","toAccountId":"`+testOtherAccountID+`","amount":1000,"date":"2026-12-01"}`)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("non-member transfer status = %d, want 403", rec.Code)
		}
	})
}
