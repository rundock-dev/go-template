// Package domain holds the core business entities, free of any transport,
// storage, or framework concerns. Nothing here imports another internal package.
package domain

import "time"

// User is the core user entity.
type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
