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

type fakeCategoryStore struct {
	list     []store.Category
	total    int64
	getCat   store.Category
	err      error
	fields   store.CategoryFields
	scope    store.OwnerScope
	getID    string
	updateID string
	deleteID string
	limit    int
	offset   int

	listCalled   bool
	getCalled    bool
	createCalled bool
	updateCalled bool
	deleteCalled bool
}

func (f *fakeCategoryStore) ListCategories(
	_ context.Context, scope store.OwnerScope, limit, offset int,
) ([]store.Category, int64, error) {
	f.listCalled = true
	f.scope = scope
	f.limit = limit
	f.offset = offset
	return f.list, f.total, f.err
}

func (f *fakeCategoryStore) GetCategory(_ context.Context, id string) (store.Category, error) {
	f.getCalled = true
	f.getID = id
	if f.err != nil {
		return store.Category{}, f.err
	}
	return f.getCat, nil
}

func (f *fakeCategoryStore) CreateCategory(
	_ context.Context, scope store.OwnerScope, fields store.CategoryFields,
) (store.Category, error) {
	f.createCalled = true
	f.scope = scope
	f.fields = fields
	if f.err != nil {
		return store.Category{}, f.err
	}
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	return store.Category{
		ID:               testCategoryID,
		Name:             fields.Name,
		ParentID:         fields.ParentID,
		OwnerType:        ownerType,
		OwnerUserID:      ownerUserID,
		OwnerHouseholdID: ownerHouseholdID,
	}, nil
}

func (f *fakeCategoryStore) UpdateCategory(
	_ context.Context, id string, scope store.OwnerScope, fields store.CategoryFields,
) (store.Category, error) {
	f.updateCalled = true
	f.scope = scope
	f.updateID = id
	f.fields = fields
	if f.err != nil {
		return store.Category{}, f.err
	}
	ownerType, ownerUserID, ownerHouseholdID := scope.OwnerColumns()
	return store.Category{
		ID:               id,
		Name:             fields.Name,
		ParentID:         fields.ParentID,
		OwnerType:        ownerType,
		OwnerUserID:      ownerUserID,
		OwnerHouseholdID: ownerHouseholdID,
	}, nil
}

func (f *fakeCategoryStore) DeleteCategory(_ context.Context, id string) error {
	f.deleteCalled = true
	f.deleteID = id
	return f.err
}

func testCategoryRouter(categories CategoryStore, userID string) *gin.Engine {
	return testCategoryRouterWithMembers(categories, &fakeMembershipStore{}, userID)
}

func testCategoryRouterWithMembers(
	categories CategoryStore, members MembershipStore, userID string,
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
	r.GET("/categories", ListCategories(categories, members))
	r.POST("/categories", CreateCategory(categories, members))
	r.PATCH("/categories/:id", UpdateCategory(categories, members))
	r.DELETE("/categories/:id", DeleteCategory(categories, members))
	return r
}

func TestListCategoriesScopesToCaller(t *testing.T) {
	fake := &fakeCategoryStore{list: []store.Category{{ID: testCategoryID, Name: "Food"}}, total: 1}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/categories?limit=25&offset=5", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.scope != store.UserScope("u-1") || fake.limit != 25 || fake.offset != 5 {
		t.Errorf("list = %+v %d/%d", fake.scope, fake.limit, fake.offset)
	}

	var body struct {
		Data []store.Category `json:"data"`
		Meta struct {
			Total int64 `json:"total"`
		} `json:"meta"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(body.Data) != 1 || body.Meta.Total != 1 {
		t.Errorf("body = %+v", body)
	}
}

func TestListCategoriesRejectsForeignScope(t *testing.T) {
	fake := &fakeCategoryStore{}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/categories?ownerId=u-2", "")

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if fake.listCalled {
		t.Error("store must not be called for a foreign scope")
	}
}

func TestCreateCategoryValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing name", `{}`},
		{"blank name", `{"name":"   "}`},
		{"household missing id", `{"name":"Food","ownerType":"household"}`},
		{"malformed parent", `{"name":"Food","parentId":"nope"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeCategoryStore{}
			r := testCategoryRouter(fake, "u-1")

			rec := do(t, r, http.MethodPost, "/categories", tc.body)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
			}
			if fake.createCalled {
				t.Error("store must not be called when validation fails")
			}
		})
	}
}

func TestCreateCategoryOwnsWithCaller(t *testing.T) {
	fake := &fakeCategoryStore{}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodPost, "/categories", `{"name":"  Groceries  "}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %s)", rec.Code, rec.Body.String())
	}
	if !fake.createCalled || fake.scope != store.UserScope("u-1") || fake.fields.Name != "Groceries" {
		t.Errorf("create = %v %+v %+v", fake.createCalled, fake.scope, fake.fields)
	}

	var body store.Category
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.OwnerType != "user" || body.OwnerUserID == nil || *body.OwnerUserID != "u-1" {
		t.Errorf("owner = %s/%v", body.OwnerType, body.OwnerUserID)
	}
}

func TestCreateCategoryRejectsForeignParent(t *testing.T) {
	fake := &fakeCategoryStore{err: store.ErrCategoryNotFound}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodPost, "/categories",
		`{"name":"Food","parentId":"`+testCategoryID+`"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.createCalled {
		t.Error("store must not be called with a foreign parent")
	}
}

func TestUpdateCategoryMergesAndClearsParent(t *testing.T) {
	owner := "u-1"
	fake := &fakeCategoryStore{
		getCat: store.Category{
			ID: testCategoryID, Name: "Food", ParentID: strPtr("parent-1"),
			OwnerType: "user", OwnerUserID: &owner,
		},
	}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/categories/"+testCategoryID,
		`{"name":"  Dining  ","parentId":null}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateID != testCategoryID || fake.scope != store.UserScope("u-1") {
		t.Errorf("update = %+v/%q", fake.scope, fake.updateID)
	}
	if fake.fields.Name != "Dining" || fake.fields.ParentID != nil {
		t.Errorf("fields = %+v", fake.fields)
	}
}

func TestUpdateCategoryRejectsSelfParent(t *testing.T) {
	owner := "u-1"
	fake := &fakeCategoryStore{
		getCat: store.Category{ID: testCategoryID, Name: "Food", OwnerType: "user", OwnerUserID: &owner},
	}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/categories/"+testCategoryID,
		`{"parentId":"`+testCategoryID+`"}`)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateCalled {
		t.Error("store must not be called with a self parent")
	}
}

func TestUpdateCategoryNotFound(t *testing.T) {
	fake := &fakeCategoryStore{err: store.ErrCategoryNotFound}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/categories/"+testCategoryID, `{"name":"New"}`)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.updateCalled {
		t.Error("store update must not be called for a foreign category")
	}
}

func TestDeleteCategoryScopes(t *testing.T) {
	owner := "u-1"
	fake := &fakeCategoryStore{
		getCat: store.Category{ID: testCategoryID, OwnerType: "user", OwnerUserID: &owner},
	}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodDelete, "/categories/"+testCategoryID, "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if fake.deleteID != testCategoryID {
		t.Errorf("delete = %q", fake.deleteID)
	}
}

func TestDeleteCategoryRejectsMalformedID(t *testing.T) {
	fake := &fakeCategoryStore{}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodDelete, "/categories/nope", "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
	if fake.deleteCalled {
		t.Error("store must not be called with a malformed id")
	}
}

func TestCategoriesRequireUserInContext(t *testing.T) {
	fake := &fakeCategoryStore{}
	r := testCategoryRouter(fake, "")

	rec := do(t, r, http.MethodGet, "/categories", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if fake.listCalled {
		t.Error("store must not be called without an authenticated user")
	}
}
