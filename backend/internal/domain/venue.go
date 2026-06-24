package domain

import (
	"time"

	"github.com/google/uuid"
)

type Venue struct {
	ID                      uuid.UUID   `json:"id"`
	OwnerID                 uuid.UUID   `json:"owner_id"`
	Name                    string      `json:"name"`
	Description             string      `json:"description"`
	AddressId               uuid.UUID   `json:"address"`
	Latitude                float64     `json:"latitude"`
	Longitude               float64     `json:"longitude"`
	Phone                   string      `json:"phone"`
	SportTypes              []SportType `json:"sport_types"`
	Facilities              Facilities  `json:"facilities"`
	Images                  []File      `json:"images"`
	CoverImage              File        `json:"cover_image"`
	CoverImageId            uuid.UUID   `json:"cover_image_id"`
	Video                   *File       `json:"video"`
	VideoId                 *uuid.UUID  `json:"video_id"`
	PricePerHalfHour        int         `json:"price_per_half_hour"`
	Dimensions              Dimensions  `json:"dimensions"`
	Surface                 Surface     `json:"surface"`
	Capacity                int         `json:"capacity"`
	IsIndoor                bool        `json:"is_indoor"`
	Status                  VenueStatus `json:"status"`
	NumberOfReviews         *int        `json:"number_of_reviews,omitempty"`
	RatingInfrastructureAVG *float64    `json:"rating_infrastructure"`
	RatingStaffAVG          *float64    `json:"rating_staff"`
	RatingSurfaceAVG        *float64    `json:"rating_surface"`
	RatingAVG               *float64    `json:"average_rating,omitempty"`
	Reason                  *string     `json:"reason,omitempty"`
	CreatedAt               time.Time   `json:"created_at"`
	UpdatedAt               *time.Time  `json:"updated_at,omitempty"`
}

type AddressVenue struct {
	Id            uuid.UUID `json:"id"`
	City          string    `jsonb:"city"`
	Street        string    `jsonb:"street"`
	HouseNumber   string    `jsonb:"house_number"`
	Floor         *string   `jsonb:"floor,omitempty"`
	CityLatitude  float64   `jsonb:"city_latitude"`
	CityLongitude float64   `jsonb:"city_longitude"`
}

type Dimensions struct {
	Length float64 `json:"length"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type Facilities struct {
	CloakRoom bool `json:"cloakroom,omitempty"`
	Stands    bool `json:"stands,omitempty"`
	Shower    bool `json:"shower,omitempty"`
	Lighting  bool `json:"lighting,omitempty"`
	Parking   bool `json:"parking,omitempty"`
	Inventory bool `json:"inventory,omitempty"`
}

type SportType string

const (
	Football        SportType = "football"
	Basketball      SportType = "basketball"
	Volleyball      SportType = "volleyball"
	Tennis          SportType = "tennis"
	Badminton       SportType = "badminton"
	Squash          SportType = "squash"
	Hockey          SportType = "hockey"
	SingleCombat    SportType = "single_combat"
	BeachVolleyball SportType = "beach_volleyball"
	Gymnastics      SportType = "gymnastics"
	Dancing         SportType = "dancing"
	Yoga            SportType = "yoga"
)

type VenueStatus string

const (
	StatusPending  VenueStatus = "pending"
	StatusActive   VenueStatus = "active"
	StatusInactive VenueStatus = "inactive"
	StatusRejected VenueStatus = "rejected"
)

type Surface string

const (
	Asphalt        Surface = "asphalt"
	Parquet        Surface = "parquet"
	ArificialGrass Surface = "artificial_grass"
	Linoleum       Surface = "linoleum"
	Laminate       Surface = "laminate"
	Ice            Surface = "ice"
	Sand           Surface = "sand"
	Rubberized     Surface = "rubberized"
	Priming        Surface = "priming"
	Tatami         Surface = "tatami"
	Carpet         Surface = "carpet"
	Hard           Surface = "hard"
	Teraflex       Surface = "teraflex"
)
