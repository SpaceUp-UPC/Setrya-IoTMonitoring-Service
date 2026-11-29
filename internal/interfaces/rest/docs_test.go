package rest

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDocsServesSwaggerUI(t *testing.T) {
	rec := httptest.NewRecorder()
	Docs(rec, httptest.NewRequest(http.MethodGet, "/docs", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("content type %q", ct)
	}
	if !strings.Contains(rec.Body.String(), `url: "/openapi.yaml"`) {
		t.Error("la página no apunta a /openapi.yaml")
	}
}
