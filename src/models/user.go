package models

import "time"

type User struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	HashedPassword string    `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
}

type UpdateUser struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	HashedPassword string `json:"-"`
}
