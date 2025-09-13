package models

import "time"

type RefreshTokens struct {
	ID        int
	UserID    int64
	Token     string
	ExpiresAt time.Time
	CreatedAt time.Time
}
