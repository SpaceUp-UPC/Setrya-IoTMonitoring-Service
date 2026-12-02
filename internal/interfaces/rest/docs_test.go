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

func TestRootServesSwaggerUI(t *testing.T) {
	h := NewRouter(nil, nil, nil, nil)
	for _, path := range []string{"/", "/docs"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "swagger-ui") {
			t.Errorf("%s: got %d", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/no-existe", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("/no-existe: got %d want 404", rec.Code)
	}
}
