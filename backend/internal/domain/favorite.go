package domain

import (
	"time"

	"github.com/google/uuid"
)

type Favorite struct {
	Id        uuid.UUID `json:"id"`
	UserId    uuid.UUID `json:"user_id"`
	VenueId   uuid.UUID `json:"venue_id"`
	VenueName string    `json:"venue_name"`
	CreatedAt time.Time `json:"created_at"`
}
