package domain

import (
	"time"

	"github.com/google/uuid"
)

type Review struct {
	Id                   uuid.UUID  `json:"id"`
	UserId               uuid.UUID  `json:"user_id"`
	UserName             string     `json:"user_name"`
	UserPhoto            *File      `json:"user_photo,omitempty"`
	UserPhotoId          *uuid.UUID `json:"user_photo_id,omitempty"`
	VenueId              uuid.UUID  `json:"venue_id"`
	BookingId            uuid.UUID  `json:"booking_id"`
	RatingInfrastructure int        `json:"rating_infrastructure"`
	RatingStaff          int        `json:"rating_staff"`
	RatingSurface        int        `json:"rating_surface"`
	Rating               float64    `json:"rating"`
	Comment              string     `json:"comment"`
	Response             *string    `json:"response,omitempty"`
	RespondedAt          *time.Time `json:"responded_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}
