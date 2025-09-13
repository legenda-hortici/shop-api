package models

import "time"

type User struct {
	ID        int64
	Username  string
	HashPass  string
	CreatedAt time.Time
	UpdatedAt time.Time
}
