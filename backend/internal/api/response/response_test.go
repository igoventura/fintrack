package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/igoventura/fintrack/backend/internal/api/response"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestErrorEnvelope(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	response.Error(c, http.StatusBadRequest, response.CodeValidation, "bad field")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	var body struct {
		Error response.ErrorBody `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Error.Code != response.CodeValidation || body.Error.Message != "bad field" {
		t.Fatalf("unexpected error body: %+v", body.Error)
	}
}

func TestListNormalizesNilSliceToEmptyArray(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	var items []string
	response.List(c, items, 50, 10, 0)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if string(raw["data"]) != "[]" {
		t.Fatalf("expected data to be [], got %s", string(raw["data"]))
	}
	var meta response.ListMeta
	if err := json.Unmarshal(raw["meta"], &meta); err != nil {
		t.Fatalf("unmarshal meta: %v", err)
	}
	if meta.Limit != 50 || meta.Offset != 10 || meta.Total != 0 {
		t.Fatalf("unexpected meta: %+v", meta)
	}
}
