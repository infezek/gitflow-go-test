package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	for method, want := range map[string]int{http.MethodGet: 200, http.MethodHead: 200, http.MethodPost: 405} {
		rec := httptest.NewRecorder()
		healthHandler(rec, httptest.NewRequest(method, "/health", nil))
		if rec.Code != want {
			t.Errorf("%s /health = %d, want %d", method, rec.Code, want)
		}
	}
}
