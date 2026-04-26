package models

import "time"

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"` // never expose the hash in JSON responses
	CreatedAt time.Time `json:"created_at"`
}
