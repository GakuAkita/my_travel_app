package model

import "time"

type User struct {
	ID             string    `json:"user_id"`
	Email          string    `json:"email"`
	HashedPassword string    `json:"-"` // never sent to clients
	CreatedAt      time.Time `json:"created_at"`
	LastLogin      time.Time `json:"last_login"`
	Name           string    `json:"name"`
}
