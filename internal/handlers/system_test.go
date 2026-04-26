package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"scaleurl/internal/cache"
	"scaleurl/internal/db"
)

func TestHealthReturnsOK(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	Health(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp statusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode health response: %v", err)
	}
	if resp.Status != "ok" || resp.Version != currentVersion {
		t.Fatalf("unexpected health response: %+v", resp)
	}
}

func TestReadyReturnsUnavailableWhenDependenciesMissing(t *testing.T) {
	oldPool := db.Pool
	oldClient := cache.Client
	db.Pool = nil
	cache.Client = nil
	defer func() {
		db.Pool = oldPool
		cache.Client = oldClient
	}()

	req := httptest.NewRequest(http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	Ready(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", rec.Code)
	}

	var resp statusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode ready response: %v", err)
	}
	if resp.Status != "degraded" {
		t.Fatalf("unexpected ready status: %+v", resp)
	}
	if resp.Checks.Database != "not_connected" || resp.Checks.Redis != "not_connected" {
		t.Fatalf("unexpected dependency checks: %+v", resp.Checks)
	}
}
