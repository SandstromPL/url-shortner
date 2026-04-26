package middleware

import (
	"net/http/httptest"
	"testing"
)

func TestRealIPUsesForwardedHeader(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.10, 10.0.0.1")

	if ip := realIP(req); ip != "203.0.113.10" {
		t.Fatalf("expected forwarded IP, got %s", ip)
	}
}

func TestRealIPFallsBackToRemoteAddr(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.0.2.10:12345"

	if ip := realIP(req); ip != "192.0.2.10" {
		t.Fatalf("expected remote addr IP, got %s", ip)
	}
}
