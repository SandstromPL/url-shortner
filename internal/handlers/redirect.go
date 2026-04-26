package handlers

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/mileusna/useragent"
	"scaleurl/internal/cache"
	"scaleurl/internal/db"
)

type clickMetadata struct {
	Device   string
	Referrer string
	IPHash   string
}

// Redirect is the core, performance-critical handler.
// It implements the cache-aside pattern:
//  1. Check Redis → instant redirect on hit
//  2. Miss → query PostgreSQL
//  3. Write back to Redis (cache warming)
//  4. Log click asynchronously (non-blocking goroutine)
//  5. Return HTTP 302 redirect
//
// GET /:code
func Redirect(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	metadata := extractClickMetadata(r)

	// --- Step 1: Redis cache lookup ---
	cachedLink, err := cache.GetLink(r.Context(), code)
	if err == nil && cachedLink != nil && cachedLink.LinkID != "" && cachedLink.LongURL != "" {
		if cachedLink.ExpiresAt != nil && time.Now().After(*cachedLink.ExpiresAt) {
			_ = cache.DeleteURL(r.Context(), code)
			http.Error(w, "this link has expired", http.StatusGone)
			return
		}

		// Cache HIT — log click async and redirect immediately
		go logClick(cachedLink.LinkID, metadata)
		http.Redirect(w, r, cachedLink.LongURL, http.StatusFound) // 302
		return
	}

	// --- Step 2: Cache MISS — query PostgreSQL ---
	var linkID, dbURL string
	var expiresAt *time.Time
	var isActive bool

	err = db.Pool.QueryRow(r.Context(),
		`SELECT id, long_url, expires_at, is_active FROM links WHERE code = $1`,
		code,
	).Scan(&linkID, &dbURL, &expiresAt, &isActive)
	if err != nil {
		http.Error(w, "short link not found", http.StatusNotFound)
		return
	}

	// --- Step 3: Check if link is active ---
	if !isActive {
		http.Error(w, "this link has been deleted", http.StatusNotFound)
		return
	}

	// --- Step 4: Check expiry ---
	if expiresAt != nil && time.Now().After(*expiresAt) {
		http.Error(w, "this link has expired", http.StatusGone) // 410
		return
	}

	// --- Step 5: Write back to Redis (cache warming) ---
	_ = cache.SetLink(r.Context(), code, cache.LinkValue{
		LinkID:    linkID,
		LongURL:   dbURL,
		ExpiresAt: expiresAt,
	})

	// --- Step 6: Log click asynchronously ---
	// We do NOT want analytics writes blocking the redirect response.
	// A goroutine fires off and the user gets their redirect immediately.
	go logClick(linkID, metadata)

	http.Redirect(w, r, dbURL, http.StatusFound)
}

// logClick runs in a goroutine to record a click event without blocking redirects.
// It parses the User-Agent to determine the device type.
func logClick(linkID string, metadata clickMetadata) {
	// Use a short-lived background context — the request context may already be cancelled.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx,
		`INSERT INTO clicks (link_id, device, referrer, ip_hash) VALUES ($1, $2, $3, $4)`,
		linkID, metadata.Device, metadata.Referrer, metadata.IPHash,
	); err != nil {
		return
	}

	if _, err := tx.Exec(ctx,
		`UPDATE links SET click_count = click_count + 1 WHERE id = $1`,
		linkID,
	); err != nil {
		return
	}

	_ = tx.Commit(ctx)
}

func extractClickMetadata(r *http.Request) clickMetadata {
	uaStr := r.Header.Get("User-Agent")
	ua := useragent.Parse(uaStr)
	device := "desktop"
	if ua.Mobile {
		device = "mobile"
	} else if ua.Tablet {
		device = "tablet"
	}

	// Hash the IP for privacy (never store raw IPs)
	ip := r.RemoteAddr
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		ip = strings.Split(xff, ",")[0]
	}
	ipHash := fmt.Sprintf("%x", sha256.Sum256([]byte(ip)))

	return clickMetadata{
		Device:   device,
		Referrer: r.Referer(),
		IPHash:   ipHash,
	}
}
