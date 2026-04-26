package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword turns a plain-text password into a bcrypt hash.
// Cost 12 is a good balance between security and speed (~300ms on modern hardware).
func HashPassword(plain string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(plain), 12)
	return string(bytes), err
}

// CheckPassword compares a bcrypt hash against a candidate plain-text password.
// Returns nil if they match, an error otherwise.
func CheckPassword(hash, plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
}
