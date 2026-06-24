package domain

import (
	"time"

	"github.com/google/uuid"
)

type Booking struct {
	ID                   uuid.UUID     `json:"id"`
	UserID               uuid.UUID     `json:"user_id"`
	UserEmail            string        `json:"user_email"`
	VenueID              uuid.UUID     `json:"venue_id"`
	VenueName            string        `json:"venue_name"`
	StartTime            time.Time     `json:"start_time"`
	EndTime              time.Time     `json:"end_time"`
	Duration             int           `json:"duration"`
	NumberOfParticipants int           `json:"number_of_participants"`
	TimeSlotIds          []uuid.UUID   `json:"time_slot_ids"`
	TotalPrice           int           `json:"total_price"`
	BookingNumber        string        `json:"booking_number"`
	Status               BookingStatus `json:"status"`
	CancelReason         *string       `json:"cancel_reason,omitempty"`
	CancelledBy          *uuid.UUID    `json:"cancelled_by,omitempty"`
	CancelledAt          *time.Time    `json:"cancelled_at,omitempty"`
	CreatedAt            time.Time     `json:"created_at"`
	UpdatedAt            time.Time     `json:"updated_at"`
}

type BookingStatus string

const (
	BookingPending   BookingStatus = "pending"
	BookingConfirmed BookingStatus = "confirmed"
	BookingCompleted BookingStatus = "completed"
	BookingCancelled BookingStatus = "cancelled"
)
