package domain

import (
	"time"

	"github.com/google/uuid"
)

type Session struct {
	Id           uuid.UUID `json:"id"`
	UserId       uuid.UUID `json:"user_id"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"eat"`
	CreatedAt    time.Time `json:"created_at"`
	UserAgent    string    `json:"user_agent"`
	IpAddress    string    `json:"ip_address"`
}
