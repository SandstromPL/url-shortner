package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"scaleurl/internal/auth"
	"scaleurl/internal/db"
)

// ---- Request/response shapes -----------------------------------------------

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

// ---- Handlers ---------------------------------------------------------------

// Register creates a new user account and returns a JWT token.
//
// POST /auth/register
// Body: { "email": "...", "password": "..." }
func Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := parseJSON(w, r, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	req.Email = normalizeEmail(req.Email)

	if err := validateEmail(req.Email); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validatePassword(req.Password); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Hash password with bcrypt (cost 12 ≈ 300ms — intentionally slow to resist brute force)
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Insert user and return the generated UUID
	var userID, email string
	err = db.Pool.QueryRow(r.Context(),
		`INSERT INTO users (email, password) VALUES ($1, $2)
		 RETURNING id, email`,
		req.Email, hash,
	).Scan(&userID, &email)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "email already in use", http.StatusConflict)
			return
		}
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		return
	}

	token, err := auth.GenerateToken(userID)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	resp := authResponse{Token: token}
	resp.User.ID = userID
	resp.User.Email = email

	writeJSON(w, http.StatusCreated, resp)
}

// Login validates credentials and returns a JWT token.
//
// POST /auth/login
// Body: { "email": "...", "password": "..." }
func Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := parseJSON(w, r, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	req.Email = normalizeEmail(req.Email)

	if err := validateEmail(req.Email); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if req.Password == "" {
		http.Error(w, "password is required", http.StatusBadRequest)
		return
	}

	var userID, email, passwordHash string
	err := db.Pool.QueryRow(r.Context(),
		`SELECT id, email, password FROM users WHERE email = $1`,
		req.Email,
	).Scan(&userID, &email, &passwordHash)
	if err != nil {
		// Don't reveal whether the email exists — always say "invalid credentials"
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := auth.CheckPassword(passwordHash, req.Password); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := auth.GenerateToken(userID)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	resp := authResponse{Token: token}
	resp.User.ID = userID
	resp.User.Email = email

	writeJSON(w, http.StatusOK, resp)
}

// ---- Helpers ----------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
