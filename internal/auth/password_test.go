package auth

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("secret123")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	if hash == "secret123" {
		t.Fatal("expected password hash to differ from plain text")
	}

	if err := CheckPassword(hash, "secret123"); err != nil {
		t.Fatalf("expected password check to succeed, got %v", err)
	}
	if err := CheckPassword(hash, "wrong-password"); err == nil {
		t.Fatal("expected password check to fail for wrong password")
	}
}
