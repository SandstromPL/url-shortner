package models

import "time"

type Link struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	Code       string     `json:"code"`
	LongURL    string     `json:"long_url"`
	ShortURL   string     `json:"short_url,omitempty"` // computed, not stored
	ExpiresAt  *time.Time `json:"expires_at"`          // pointer so it can be nil
	IsActive   bool       `json:"is_active"`
	ClickCount int        `json:"click_count"`
	CreatedAt  time.Time  `json:"created_at"`
}
