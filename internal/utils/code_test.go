package utils

import (
	"strings"
	"testing"
)

func TestGenerateCodeLengthAndCharset(t *testing.T) {
	code, err := GenerateCode(12)
	if err != nil {
		t.Fatalf("GenerateCode returned error: %v", err)
	}
	if len(code) != 12 {
		t.Fatalf("expected code length 12, got %d", len(code))
	}

	for _, ch := range code {
		if !strings.ContainsRune(charset, ch) {
			t.Fatalf("generated code contains unexpected character %q", ch)
		}
	}
}
