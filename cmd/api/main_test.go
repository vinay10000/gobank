package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	healthHandler(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	contentType := rec.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("got content type %v want %q", contentType, "application/json")
	}
	var response healthResponse
	err := json.NewDecoder(rec.Body).Decode(&response)

	if err != nil {
		t.Fatalf("Failed to decode response body : %v", err)
	}
	if response.Status != "ok" {
		t.Errorf("got Status %q, want %q",
			response.Status, "ok")
	}

	if response.Service != "gobank" {
		t.Errorf("got Service %q, want %q",
			response.Service, "gobank")
	}
}
