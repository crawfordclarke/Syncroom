package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// reject writes to the health endpoint
func TestHealthRejectsPost(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/health", nil)
	rec := httptest.NewRecorder()

	Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /health returned %d, want 405", rec.Code)
	}
}

// return a missing route response for unknown paths
func TestUnknownPath(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
	rec := httptest.NewRecorder()

	Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /unknown returned %d, want 404", rec.Code)
	}
}
