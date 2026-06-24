package domain

import (
	"time"

	"github.com/google/uuid"
)

type OwnerApplication struct {
	Id          uuid.UUID         `json:"id"`
	Name        string            `json:"name"`
	VenueName   string            `json:"venue_name"`
	City        string            `json:"city"`
	Street      string            `json:"street"`
	HouseNumber string            `json:"house_number"`
	Floor       *string           `json:"floor,omitempty"`
	Phone       string            `json:"phone"`
	Email       string            `json:"email"`
	Status      ApplicationStatus `json:"status"`
	CancelAt    *time.Time        `json:"cancel_at,omitempty"`
	Reason      *string           `json:"reason,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at,omitempty"`
}

type ApplicationStatus string

const (
	ApplicationStatusPending  ApplicationStatus = "pending"
	ApplicationStatusApproved ApplicationStatus = "approved"
	ApplicationStatusRejected ApplicationStatus = "rejected"
)
