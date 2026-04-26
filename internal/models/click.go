package models

import "time"

type Click struct {
	ID        string    `json:"id"`
	LinkID    string    `json:"link_id"`
	Device    string    `json:"device"`
	Country   string    `json:"country"`
	Referrer  string    `json:"referrer"`
	IPHash    string    `json:"-"` // hide raw IP hash from API responses
	ClickedAt time.Time `json:"clicked_at"`
}

// AnalyticsResponse is the shape returned by GET /api/analytics/:id
type AnalyticsResponse struct {
	TotalClicks int            `json:"total_clicks"`
	Last24h     int            `json:"last_24h"`
	Devices     map[string]int `json:"devices"`
	Referrers   map[string]int `json:"referrers,omitempty"`
}
