package http

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestNewPage(t *testing.T) {
	page := NewPage([]int{1, 2}, 2, 10, 25)
	if page.Page != 2 || page.Size != 10 || page.Total != 25 || page.Pages != 3 {
		t.Fatalf("page = %+v", page)
	}
	if len(page.Data) != 2 {
		t.Fatalf("data = %v", page.Data)
	}
}

func TestNewPageNormalizes(t *testing.T) {
	page := NewPage[int](nil, 0, 0, -1)
	if page.Page != 1 || page.Size != 1 || page.Total != 0 || page.Pages != 0 {
		t.Fatalf("page = %+v", page)
	}
	if page.Data == nil {
		t.Fatal("data must be a non-nil empty slice")
	}
}

func TestPageJSON(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx := NewContext(recorder, httptest.NewRequest(MethodGet, "/", nil))
	if err := ctx.JSON(StatusOK, NewPage([]string{"a"}, 1, 20, 1)); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	var decoded struct {
		Data  []string `json:"data"`
		Pages int      `json:"pages"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("json: %v", err)
	}
	if len(decoded.Data) != 1 || decoded.Pages != 1 {
		t.Fatalf("decoded = %+v", decoded)
	}
}
