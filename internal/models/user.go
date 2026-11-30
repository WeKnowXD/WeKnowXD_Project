package models

import "time"

// SessionData holds active session state for a logged-in user.
type SessionData struct {
	UserID    int
	Username  string
	ExpiresAt time.Time
	LastSeen  time.Time
}

// User is the database model for a registered user.
type User struct {
	ID       int
	Username string
	Email    string
	Password string
}
