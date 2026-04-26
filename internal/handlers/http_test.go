package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseJSONRejectsUnknownFields(t *testing.T) {
	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader(`{"email":"demo@example.com","extra":true}`))
	rec := httptest.NewRecorder()

	var body registerRequest
	err := parseJSON(rec, req, &body)
	if err == nil {
		t.Fatal("expected parseJSON to reject unknown fields")
	}
	if err.Error() != `unknown field "extra"` {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseJSONRejectsMultipleObjects(t *testing.T) {
	req := httptest.NewRequest("POST", "/auth/register", strings.NewReader(`{"email":"demo@example.com"}{"email":"two@example.com"}`))
	rec := httptest.NewRecorder()

	var body registerRequest
	err := parseJSON(rec, req, &body)
	if err == nil {
		t.Fatal("expected parseJSON to reject multiple JSON objects")
	}
	if err.Error() != "request body must contain a single JSON object" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateEmail(t *testing.T) {
	if err := validateEmail("demo@example.com"); err != nil {
		t.Fatalf("expected valid email, got %v", err)
	}

	if err := validateEmail("demo"); err == nil {
		t.Fatal("expected invalid email to fail validation")
	}
}

func TestValidateURL(t *testing.T) {
	if err := validateURL("https://example.com/docs"); err != nil {
		t.Fatalf("expected valid URL, got %v", err)
	}

	if err := validateURL("ftp://example.com/file"); err == nil {
		t.Fatal("expected non-http URL to fail validation")
	}
}

func TestValidateExpiryDays(t *testing.T) {
	if err := validateExpiryDays(30); err != nil {
		t.Fatalf("expected valid expiry days, got %v", err)
	}

	if err := validateExpiryDays(-1); err == nil {
		t.Fatal("expected negative expiry to fail validation")
	}
}

func TestShortURLUsesDefaultBaseURL(t *testing.T) {
	t.Setenv("BASE_URL", "")

	got := shortURL("abc123")
	if got != "http://localhost:8080/abc123" {
		t.Fatalf("unexpected short URL: %s", got)
	}
}
