package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"strings"
)

const maxJSONBodyBytes int64 = 1 << 20

func parseJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return friendlyJSONError(err)
	}

	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return fmt.Errorf("request body must contain a single JSON object")
	}

	return nil
}

func friendlyJSONError(err error) error {
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError

	switch {
	case errors.Is(err, io.EOF):
		return fmt.Errorf("request body is required")
	case errors.As(err, &syntaxErr):
		return fmt.Errorf("malformed JSON at position %d", syntaxErr.Offset)
	case errors.As(err, &typeErr):
		if typeErr.Field != "" {
			return fmt.Errorf("invalid value for field %q", typeErr.Field)
		}
		return fmt.Errorf("invalid JSON value")
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		field := strings.TrimPrefix(err.Error(), "json: unknown field ")
		return fmt.Errorf("unknown field %s", field)
	case strings.Contains(err.Error(), "http: request body too large"):
		return fmt.Errorf("request body must be smaller than %d bytes", maxJSONBodyBytes)
	default:
		return fmt.Errorf("invalid JSON body")
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email is required")
	}

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return fmt.Errorf("email format is invalid")
	}

	return nil
}

func validatePassword(password string) error {
	switch {
	case password == "":
		return fmt.Errorf("password is required")
	case len(password) < 8:
		return fmt.Errorf("password must be at least 8 characters")
	case len(password) > 72:
		return fmt.Errorf("password must be at most 72 characters")
	default:
		return nil
	}
}

func validateURL(rawURL string) error {
	if rawURL == "" {
		return fmt.Errorf("url is required")
	}
	if len(rawURL) > 2048 {
		return fmt.Errorf("url is too long")
	}

	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Host == "" {
		return fmt.Errorf("url must be a valid absolute URL")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("url must start with http:// or https://")
	}

	return nil
}

func validateExpiryDays(days int) error {
	switch {
	case days < 0:
		return fmt.Errorf("expires_in_days cannot be negative")
	case days > 3650:
		return fmt.Errorf("expires_in_days cannot exceed 3650")
	default:
		return nil
	}
}

func baseURL() string {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("BASE_URL")), "/")
	if base == "" {
		return "http://localhost:8080"
	}
	return base
}

func shortURL(code string) string {
	return baseURL() + "/" + code
}
