package auth

import "testing"

func TestGenerateAndValidateToken(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("JWT_EXPIRY_HOURS", "1")

	token, err := GenerateToken("user-123")
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	claims, err := ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken returned error: %v", err)
	}
	if claims.UserID != "user-123" {
		t.Fatalf("expected user id user-123, got %s", claims.UserID)
	}
}

func TestValidateTokenRejectsWrongSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "secret-a")

	token, err := GenerateToken("user-123")
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	t.Setenv("JWT_SECRET", "secret-b")

	if _, err := ValidateToken(token); err == nil {
		t.Fatal("expected token validation to fail with a different secret")
	}
}
