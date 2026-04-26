package handlers

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"scaleurl/internal/cache"
	"scaleurl/internal/db"
	"scaleurl/internal/middleware"
	"scaleurl/internal/models"
	"scaleurl/internal/utils"
)

// ---- Request shapes --------------------------------------------------------

type shortenRequest struct {
	URL           string `json:"url"`
	ExpiresInDays int    `json:"expires_in_days"` // 0 = never expires
}

// ---- Handlers ---------------------------------------------------------------

// Shorten creates a new short link for the authenticated user.
//
// POST /api/shorten
// Body: { "url": "https://...", "expires_in_days": 30 }
func Shorten(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	var req shortenRequest
	if err := parseJSON(w, r, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := validateURL(req.URL); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := validateExpiryDays(req.ExpiresInDays); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Generate a unique short code, retrying on collision (rare but possible)
	var code string
	for attempts := 0; attempts < 5; attempts++ {
		c, err := utils.GenerateCode(6)
		if err != nil {
			http.Error(w, "failed to generate code", http.StatusInternalServerError)
			return
		}

		// Try to insert — UNIQUE constraint on code will error on collision
		var exists bool
		db.Pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM links WHERE code=$1)`, c).Scan(&exists)
		if !exists {
			code = c
			break
		}
	}
	if code == "" {
		http.Error(w, "failed to generate unique code, try again", http.StatusInternalServerError)
		return
	}

	// Compute optional expiry time
	var expiresAt *time.Time
	if req.ExpiresInDays > 0 {
		t := time.Now().Add(time.Duration(req.ExpiresInDays) * 24 * time.Hour)
		expiresAt = &t
	}

	// Persist to DB
	link := &models.Link{}
	err := db.Pool.QueryRow(r.Context(),
		`INSERT INTO links (user_id, code, long_url, expires_at)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, code, long_url, expires_at, is_active, click_count, created_at`,
		userID, code, req.URL, expiresAt,
	).Scan(&link.ID, &link.UserID, &link.Code, &link.LongURL,
		&link.ExpiresAt, &link.IsActive, &link.ClickCount, &link.CreatedAt)
	if err != nil {
		http.Error(w, "failed to save link", http.StatusInternalServerError)
		return
	}

	link.ShortURL = shortURL(link.Code)

	// Pre-warm the Redis cache for this new link
	_ = cache.SetLink(r.Context(), link.Code, cache.LinkValue{
		LinkID:    link.ID,
		LongURL:   link.LongURL,
		ExpiresAt: link.ExpiresAt,
	})

	writeJSON(w, http.StatusCreated, link)
}

// ListLinks returns all active links belonging to the authenticated user.
//
// GET /api/links
func ListLinks(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	rows, err := db.Pool.Query(r.Context(),
		`SELECT id, user_id, code, long_url, expires_at, is_active, click_count, created_at
		 FROM links WHERE user_id = $1 AND is_active = TRUE ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		http.Error(w, "failed to fetch links", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	links := []models.Link{}

	for rows.Next() {
		var l models.Link
		if err := rows.Scan(&l.ID, &l.UserID, &l.Code, &l.LongURL,
			&l.ExpiresAt, &l.IsActive, &l.ClickCount, &l.CreatedAt); err != nil {
			continue
		}
		l.ShortURL = shortURL(l.Code)
		links = append(links, l)
	}

	writeJSON(w, http.StatusOK, links)
}

// DeleteLink soft-deletes a link (sets is_active = false).
//
// DELETE /api/links/:id
func DeleteLink(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	linkID := chi.URLParam(r, "id")

	// Fetch code first so we can evict it from Redis
	var code string
	err := db.Pool.QueryRow(r.Context(),
		`UPDATE links SET is_active = FALSE
		 WHERE id = $1 AND user_id = $2 AND is_active = TRUE
		 RETURNING code`,
		linkID, userID,
	).Scan(&code)
	if err != nil {
		http.Error(w, "link not found or already deleted", http.StatusNotFound)
		return
	}

	// Evict from Redis cache so the 404 takes effect immediately
	cache.DeleteURL(r.Context(), code)

	w.WriteHeader(http.StatusNoContent) // 204 — success, no body
}
