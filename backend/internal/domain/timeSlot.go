package domain

import (
	"time"

	"github.com/google/uuid"
)

type TimeSlot struct {
	Id          uuid.UUID  `json:"id"`
	VenueId     uuid.UUID  `json:"venue_id"`
	StartTime   time.Time  `json:"start_time"`
	EndTime     time.Time  `json:"end_time"`
	Price       int        `json:"price"`
	Status      SlotStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	BookedAt    time.Time  `json:"booked_at"`
	BlokedUntil time.Time  `json:"bloked_until"`
}

type ScheduleTemplate struct {
	DayOfWeek int    `json:"day_of_week"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Price     int    `json:"price"`
}

type SlotStatus string

const (
	SlotAvailable SlotStatus = "available"
	SlotBooked    SlotStatus = "booked"
	SlotBlocked   SlotStatus = "blocked"
	SlotPast      SlotStatus = "past"
)
