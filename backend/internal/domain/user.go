package domain

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID                uuid.UUID  `json:"id"`
	Email             string     `json:"email"`
	Password          string     `json:"password,omitempty"`
	Name              string     `json:"name"`
	Phone             string     `json:"phone"`
	Photo             *File      `json:"photo,omitempty"`
	PhotoId           *uuid.UUID `json:"photo_id,omitempty"`
	GoogleId          string     `json:"google_id,omitempty"`
	Role              UserRole   `json:"role"`
	IsBlocked         bool       `json:"is_blocked"`
	MissedVisitsCount int        `json:"missed_visits_count"`
	BlockedUntil      time.Time  `json:"blocked_until,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type UserRole string

const (
	RoleClient UserRole = "client"
	RoleOwner  UserRole = "owner"
	RoleAdmin  UserRole = "admin"
)
