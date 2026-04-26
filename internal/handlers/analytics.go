package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"scaleurl/internal/db"
	"scaleurl/internal/middleware"
	"scaleurl/internal/models"
)

// Analytics returns click statistics for a specific link.
// Only the owner of the link can view its analytics.
//
// GET /api/analytics/:id
func Analytics(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	linkID := chi.URLParam(r, "id")

	// Verify the link belongs to this user
	var ownerID string
	err := db.Pool.QueryRow(r.Context(),
		`SELECT user_id FROM links WHERE id = $1`,
		linkID,
	).Scan(&ownerID)
	if err != nil || ownerID != userID {
		http.Error(w, "link not found", http.StatusNotFound)
		return
	}

	// --- Total click count ---
	var total int
	if err := db.Pool.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM clicks WHERE link_id = $1`,
		linkID,
	).Scan(&total); err != nil {
		http.Error(w, "failed to load analytics", http.StatusInternalServerError)
		return
	}

	// --- Clicks in last 24 hours ---
	var last24h int
	if err := db.Pool.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM clicks
		 WHERE link_id = $1 AND clicked_at > NOW() - INTERVAL '24 hours'`,
		linkID,
	).Scan(&last24h); err != nil {
		http.Error(w, "failed to load analytics", http.StatusInternalServerError)
		return
	}

	// --- Clicks grouped by device type ---
	rows, err := db.Pool.Query(r.Context(),
		`SELECT device, COUNT(*) FROM clicks WHERE link_id = $1 GROUP BY device`,
		linkID,
	)
	devices := map[string]int{}
	if err != nil {
		http.Error(w, "failed to load analytics", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var device string
		var count int
		if err := rows.Scan(&device, &count); err != nil {
			http.Error(w, "failed to load analytics", http.StatusInternalServerError)
			return
		}
		if device == "" {
			device = "unknown"
		}
		devices[device] = count
	}
	if err := rows.Err(); err != nil {
		http.Error(w, "failed to load analytics", http.StatusInternalServerError)
		return
	}

	refRows, err := db.Pool.Query(r.Context(),
		`SELECT COALESCE(NULLIF(referrer, ''), 'direct'), COUNT(*)
		 FROM clicks
		 WHERE link_id = $1
		 GROUP BY 1
		 ORDER BY 2 DESC
		 LIMIT 5`,
		linkID,
	)
	if err != nil {
		http.Error(w, "failed to load analytics", http.StatusInternalServerError)
		return
	}
	defer refRows.Close()

	referrers := map[string]int{}
	for refRows.Next() {
		var referrer string
		var count int
		if err := refRows.Scan(&referrer, &count); err != nil {
			http.Error(w, "failed to load analytics", http.StatusInternalServerError)
			return
		}
		referrers[referrer] = count
	}
	if err := refRows.Err(); err != nil {
		http.Error(w, "failed to load analytics", http.StatusInternalServerError)
		return
	}

	resp := models.AnalyticsResponse{
		TotalClicks: total,
		Last24h:     last24h,
		Devices:     devices,
		Referrers:   referrers,
	}

	writeJSON(w, http.StatusOK, resp)
}
