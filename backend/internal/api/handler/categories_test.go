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
	userID   string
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
	_ context.Context, userID string, limit, offset int,
) ([]store.Category, int64, error) {
	f.listCalled = true
	f.userID = userID
	f.limit = limit
	f.offset = offset
	return f.list, f.total, f.err
}

func (f *fakeCategoryStore) GetCategory(_ context.Context, userID, id string) (store.Category, error) {
	f.getCalled = true
	f.userID = userID
	f.getID = id
	if f.err != nil {
		return store.Category{}, f.err
	}
	return f.getCat, nil
}

func (f *fakeCategoryStore) CreateCategory(
	_ context.Context, userID string, fields store.CategoryFields,
) (store.Category, error) {
	f.createCalled = true
	f.userID = userID
	f.fields = fields
	if f.err != nil {
		return store.Category{}, f.err
	}
	owner := userID
	return store.Category{
		ID:          testCategoryID,
		Name:        fields.Name,
		ParentID:    fields.ParentID,
		OwnerType:   "user",
		OwnerUserID: &owner,
	}, nil
}

func (f *fakeCategoryStore) UpdateCategory(
	_ context.Context, userID, id string, fields store.CategoryFields,
) (store.Category, error) {
	f.updateCalled = true
	f.userID = userID
	f.updateID = id
	f.fields = fields
	if f.err != nil {
		return store.Category{}, f.err
	}
	owner := userID
	return store.Category{
		ID:          id,
		Name:        fields.Name,
		ParentID:    fields.ParentID,
		OwnerType:   "user",
		OwnerUserID: &owner,
	}, nil
}

func (f *fakeCategoryStore) DeleteCategory(_ context.Context, userID, id string) error {
	f.deleteCalled = true
	f.userID = userID
	f.deleteID = id
	return f.err
}

func testCategoryRouter(categories CategoryStore, userID string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if userID != "" {
			c.Set(middleware.ContextKeyUser, store.User{ID: userID, Email: "owner@example.com"})
			c.Set(middleware.ContextKeyUserID, userID)
		}
		c.Next()
	})
	r.GET("/categories", ListCategories(categories))
	r.POST("/categories", CreateCategory(categories))
	r.PATCH("/categories/:id", UpdateCategory(categories))
	r.DELETE("/categories/:id", DeleteCategory(categories))
	return r
}

func TestListCategoriesScopesToCaller(t *testing.T) {
	fake := &fakeCategoryStore{list: []store.Category{{ID: testCategoryID, Name: "Food"}}, total: 1}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodGet, "/categories?limit=25&offset=5", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.userID != "u-1" || fake.limit != 25 || fake.offset != 5 {
		t.Errorf("list = %q %d/%d", fake.userID, fake.limit, fake.offset)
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
		{"household owner", `{"name":"Food","ownerType":"household"}`},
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
	if fake.createCalled != true || fake.userID != "u-1" || fake.fields.Name != "Groceries" {
		t.Errorf("create = %v %q %+v", fake.createCalled, fake.userID, fake.fields)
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
	fake := &fakeCategoryStore{
		getCat: store.Category{
			ID: testCategoryID, Name: "Food", ParentID: strPtr("parent-1"), OwnerType: "user",
		},
	}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodPatch, "/categories/"+testCategoryID,
		`{"name":"  Dining  ","parentId":null}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if fake.updateID != testCategoryID || fake.userID != "u-1" {
		t.Errorf("update = %q/%q", fake.userID, fake.updateID)
	}
	if fake.fields.Name != "Dining" || fake.fields.ParentID != nil {
		t.Errorf("fields = %+v", fake.fields)
	}
}

func TestUpdateCategoryRejectsSelfParent(t *testing.T) {
	fake := &fakeCategoryStore{
		getCat: store.Category{ID: testCategoryID, Name: "Food", OwnerType: "user"},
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
	fake := &fakeCategoryStore{}
	r := testCategoryRouter(fake, "u-1")

	rec := do(t, r, http.MethodDelete, "/categories/"+testCategoryID, "")

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if fake.userID != "u-1" || fake.deleteID != testCategoryID {
		t.Errorf("delete = %q/%q", fake.userID, fake.deleteID)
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
