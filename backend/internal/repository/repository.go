package repository

import (
	"SGRS/internal/domain"
	"SGRS/pkg/cache"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Users interface {
	GetProfile(ctx context.Context, client_id uuid.UUID) (*domain.User, error)
	GetById(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByGoogleId(ctx context.Context, googleId string) (*domain.User, error)
	GetStatisticsForAdmin(ctx context.Context) (*FullStatistics, error)
	Create(ctx context.Context, client domain.User) error
	UpdateProfile(ctx context.Context, id uuid.UUID, input UserUpdateInput) error
	LinkGoogleId(ctx context.Context, userId uuid.UUID, googleId string) error
	UploadPhoto(ctx context.Context, id uuid.UUID, photoId uuid.UUID) error
	ChangePassword(ctx context.Context, newPassword string, user_id uuid.UUID) error
	DeletePhoto(ctx context.Context, user_id uuid.UUID) error
	BlockUser(ctx context.Context, userID uuid.UUID, blockedUntil time.Time) error
}

type UserUpdateInput struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
	Phone *string `json:"phone"`
}

type Venues interface {
	GetVenuesWithFilters(ctx context.Context, filters VenueFilters) ([]ResponseVenue, int, error)
	GetAllDetailsVenue(ctx context.Context, id_venue uuid.UUID) (*ResponseDetailsVenue, error)
	GetCitiesOfActiveVenues(ctx context.Context) ([]CityItem, error)
	GetVenuesForAdmin(ctx context.Context, filter VenueStatusFilter) ([]ResponseVenues, int, error)
	GetMyVenues(ctx context.Context, id_owner uuid.UUID) ([]ReponseMyVenue, error)
	CreateVenue(ctx context.Context, venue VenueInput) error
	ApproveVenue(ctx context.Context, id uuid.UUID) error
	RejectVenue(ctx context.Context, id uuid.UUID) error
	UpdateVenue(ctx context.Context, input VenueUpdateInput, id uuid.UUID) error
	DeleteVenue(ctx context.Context, id uuid.UUID) error
	UpdateStatusVenue(ctx context.Context, venueID uuid.UUID) error
	UploadVenueImages(ctx context.Context, venueId uuid.UUID, fileIds []uuid.UUID) error
	DeleteVenueImages(ctx context.Context, venueId uuid.UUID, fileIds []uuid.UUID) error
	CheckVenueDuplicate(ctx context.Context, params VenueDuplicateCheckParams) (*ResponseDetailsVenue, error)
	UpdateVenueRating(ctx context.Context, venue_id uuid.UUID, input VenueRatingInput) error
}
type VenueInput struct {
	ID               uuid.UUID          `json:"id"`
	OwnerID          uuid.UUID          `json:"owner_id"`
	Name             string             `json:"name"`
	Description      string             `json:"description"`
	AddressId        uuid.UUID          `json:"address"`
	City             string             `json:"city"`
	Street           string             `json:"street"`
	HouseNumber      string             `json:"house_number"`
	Floor            *string            `json:"floor,omitempty"`
	CityLatitude     float64            `json:"city_latitude"`
	CityLongitude    float64            `json:"city_longitude"`
	Latitude         float64            `json:"latitude"`
	Longitude        float64            `json:"longitude"`
	Phone            string             `json:"phone"`
	SportTypes       []domain.SportType `json:"sport_types"`
	Facilities       domain.Facilities  `json:"facilities"`
	Images           []domain.File      `json:"images"`
	CoverImage       domain.File        `json:"cover_image"`
	CoverImageId     uuid.UUID          `json:"cover_image_id"`
	Video            *domain.File       `json:"video"`
	VideoId          *uuid.UUID         `json:"video_id"`
	PricePerHalfHour int                `json:"price_per_half_hour"`
	Dimensions       domain.Dimensions  `json:"dimensions"`
	Surface          domain.Surface     `json:"surface"`
	Capacity         int                `json:"capacity"`
	IsIndoor         bool               `json:"is_indoor"`
	Status           domain.VenueStatus `json:"status"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        *time.Time         `json:"updated_at,omitempty"`
}

type VenueRatingInput struct {
	RatingAVG               float64
	RatingInfrastructureAVG float64
	RatingStaffAVG          float64
	RatingSurfaceAVG        float64
	NumberOfReviews         int
}

type VenueUpdateInput struct {
	Name             *string              `json:"name"`
	Description      *string              `json:"description"`
	Address          *domain.AddressVenue `json:"address"`
	Phone            *string              `json:"phone"`
	Sporttypes       []domain.SportType   `json:"sport_types"`
	Facilities       *domain.Facilities   `json:"facilities"`
	CoverImage       *domain.File         `json:"cover_image"`
	CoverImageId     *uuid.UUID           `json:"cover_image_id"`
	Video            *domain.File         `json:"video"`
	VideoId          *uuid.UUID           `json:"video_id"`
	PricePerHalfHour *int                 `json:"price_per_half_hour"`
	Surface          *domain.Surface      `json:"surface"`
}

type VenueFilters struct {
	SportType  []domain.SportType
	MinPrice   *int
	MaxPrice   *int
	IsIndoor   *bool
	RatingMin  *float64
	Surface    *domain.Surface
	Facilities []domain.Facilities
	City       string
	SortBy     SortBy
	Page       int
}
type ResponseVenues struct {
	Id         uuid.UUID          `json:"id"`
	VenueName  string             `json:"venue_name"`
	CoverImage domain.File        `json:"cover_image"`
	OwnerName  string             `json:"owner_name"`
	Status     domain.VenueStatus `json:"status"`
	CreatedAt  time.Time          `json:"created_at"`
}

type CityItem struct {
	Id            uuid.UUID `json:"id"`
	City          string    `json:"city"`
	CityLatitude  float64   `json:"city_latitude"`
	CityLongitude float64   `json:"city_longitude"`
}

type ResponseDetailsVenue struct {
	ID                      uuid.UUID          `json:"id"`
	OwnerID                 uuid.UUID          `json:"owner_id"`
	Name                    string             `json:"name"`
	Description             string             `json:"description"`
	City                    string             `json:"city"`
	Street                  string             `json:"street"`
	HouseNumber             string             `json:"house_number"`
	Floor                   *string            `json:"floor,omitempty"`
	Latitude                float64            `json:"latitude"`
	Longitude               float64            `json:"longitude"`
	Phone                   string             `json:"phone"`
	SportTypes              []domain.SportType `json:"sport_types"`
	Facilities              domain.Facilities  `json:"facilities"`
	Images                  []domain.File      `json:"images"`
	CoverImage              domain.File        `json:"cover_image"`
	CoverImageId            uuid.UUID          `json:"cover_image_id"`
	Video                   *domain.File       `json:"video"`
	VideoId                 *uuid.UUID         `json:"video_id"`
	PricePerHalfHour        int                `json:"price_per_half_hour"`
	Dimensions              domain.Dimensions  `json:"dimensions"`
	Surface                 domain.Surface     `json:"surface"`
	Capacity                int                `json:"capacity"`
	IsIndoor                bool               `json:"is_indoor"`
	Status                  domain.VenueStatus `json:"status"`
	NumberOfReviews         *int               `json:"number_of_reviews,omitempty"`
	RatingInfrastructureAVG *float64           `json:"rating_infrastructure"`
	RatingStaffAVG          *float64           `json:"rating_staff"`
	RatingSurfaceAVG        *float64           `json:"rating_surface"`
	RatingAVG               *float64           `json:"average_rating,omitempty"`
	Reason                  *string            `json:"reason,omitempty"`
	CreatedAt               time.Time          `json:"created_at"`
	UpdatedAt               *time.Time         `json:"updated_at,omitempty"`
}
type ResponseVenue struct {
	Id               uuid.UUID      `json:"id"`
	Name             string         `json:"name"`
	City             string         `json:"city"`
	Street           string         `json:"street"`
	HouseNumber      string         `json:"house_number"`
	Floor            *string        `json:"floor,omitempty"`
	Latitude         float64        `json:"latitude"`
	Longitude        float64        `json:"longitude"`
	CoverImage       domain.File    `json:"cover_image"`
	PricePerHalfHour int            `json:"price_per_half_hour"`
	Surface          domain.Surface `json:"surface"`
	Rating           *float64       `json:"rating,omitempty"`
	NumberOfReviews  *int           `json:"number_of_reviews,omitempty"`
}

type ReponseMyVenue struct {
	Id              uuid.UUID          `json:"id"`
	OwnerId         uuid.UUID          `json:"owner_id"`
	Name            string             `json:"name"`
	City            string             `json:"city"`
	Street          string             `json:"street"`
	HouseNumber     string             `json:"house_number"`
	Floor           *string            `json:"floor,omitempty"`
	CoverImage      domain.File        `json:"cover_image"`
	Price           int                `json:"price"`
	Status          domain.VenueStatus `json:"status"`
	Rating          *float64           `json:"rating,omitempty"`
	NumberOfReviews *int               `json:"number_of_reviews,omitempty"`
}

type VenueStatusFilter struct {
	Status     *domain.VenueStatus
	SortDateBy SortDateBy
	Page       int
}

type SortBy string

const (
	SortByPriceAsc  SortBy = "price_asc"
	SortByPriceDesc SortBy = "price_desc"
	SortByRating    SortBy = "rating"
)

type VenueDuplicateCheckParams struct {
	Name        string
	City        string
	Street      string
	HouseNumber string
	SportType   []domain.SportType
	OwnerId     uuid.UUID
}

type Applications interface {
	GetByEmail(ctx context.Context, email string) (*domain.OwnerApplication, error)
	GetApplications(ctx context.Context, filters ApplicationFilter) ([]domain.OwnerApplication, int, error)
	GetApplicationByID(ctx context.Context, id uuid.UUID) (*domain.OwnerApplication, error)
	GetCities(ctx context.Context) ([]string, error)
	Create(ctx context.Context, appliction *domain.OwnerApplication) error
	ApproveApplication(ctx context.Context, id uuid.UUID, owner domain.User) error
	RejectApplication(ctx context.Context, id uuid.UUID, reason string) error
}

type ApplicationFilter struct {
	Status     *domain.ApplicationStatus
	SortDateBy SortDateBy
	City       *string
	Page       int
}

type Sessions interface {
	GetByRefreshToken(ctx context.Context, refreshToken string) (*domain.Session, error)
	GetAllByUserID(ctx context.Context, userId uuid.UUID) ([]domain.Session, error)
	Create(ctx context.Context, session domain.Session) error
	DeleteByRefreshToken(ctx context.Context, refreshToken string) error
	DeleteAllByUserID(ctx context.Context, userId uuid.UUID) error
}

type Files interface {
	Create(ctx context.Context, file domain.File) (domain.File, error)
	GetById(ctx context.Context, id uuid.UUID) (*domain.File, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type TimeSlots interface {
	GetTimeSlotById(ctx context.Context, slot_id uuid.UUID) (*domain.TimeSlot, error)
	GetScheduleByVenue(ctx context.Context, venueID uuid.UUID, timeZone string) (*AvailabilityResponse, error)
	GetTemplatesByVenue(ctx context.Context, venue_id uuid.UUID) ([]TemplateRow, error)
	CreateSсhedule(ctx context.Context, input CreateScheduleInput) error
	GenerateSlotsFromTemplates(ctx context.Context, venueId uuid.UUID, timeZone string) error
}

type AvailabilityResponse struct {
	VenueId        string       `json:"venue_id"`
	DateGrid       []DateColumn `json:"date_grid"`
	CurrentDate    time.Time    `json:"current_date"`
	AvailableFrom  string       `json:"available_from"`
	AvailableUntil string       `json:"available_until"`
	TimeZone       string       `json:"time_zone"`
}
type TemplateWithTime struct {
	Id        uuid.UUID `json:"id"`
	DayOfWeek int       `json:"day_of_week"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Price     int       `json:"price"`
}

type DateColumn struct {
	Date      string         `json:"date"`
	DayOfWeek string         `json:"day_of_week"`
	TimeSlots []TimeSlotCell `json:"time_slots"`
}

type TimeSlotCell struct {
	SlotId    uuid.UUID         `json:"slot_id"`
	StartTime string            `json:"start_time"`
	EndTime   string            `json:"end_time"`
	Status    domain.SlotStatus `json:"status"`
	Price     int               `json:"price"`
}

type TemplateRow struct {
	Id        uuid.UUID `json:"id"`
	DayOfWeek int       `json:"day_of_week"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	Price     int       `json:"price"`
}

type CreateScheduleInput struct {
	VenueId   uuid.UUID
	OwnerId   uuid.UUID
	MinPrice  int
	Templates []domain.ScheduleTemplate
	TimeZone  string
}

type FullStatistics struct {
	TotalUsers          int `json:"total_users"`
	NewUsersThisMonth   int `json:"new_users_this_month"`
	TotalOwners         int `json:"total_owners"`
	TotalVenues         int `json:"total_venues"`
	VenuesPending       int `json:"venues_pending"`
	VenuesActive        int `json:"venues_active"`
	VenuesInactive      int `json:"venues_inactive"`
	NewVenuesThisMonth  int `json:"new_venues_this_month"`
	TotalBookings       int `json:"total_bookings"`
	BookingsThisMonth   int `json:"bookings_this_month"`
	CancelledThisMonth  int `json:"cancelled_this_month"`
	RevenueThisMonth    int `json:"revenue_this_month"`
	RevenueTotal        int `json:"revenue_total"`
	PendingApplications int `json:"pending_applications"`
}

type Bookings interface {
	GetMyBookings(ctx context.Context, user_id uuid.UUID, page int) ([]ResponseMyBookings, int, error)
	GetBookingsByOwner(ctx context.Context, ownerId uuid.UUID, filters BookingFilters) ([]ResponseBookings, int, error)
	GetDetailsBooking(ctx context.Context, booking_id uuid.UUID) (*ResponseDetailsBookings, error)
	GetBookingById(ctx context.Context, booking_id uuid.UUID) (*domain.Booking, error)
	GetMyActivity(ctx context.Context, user_id uuid.UUID) (int, int, error)
	GetStatistics(ctx context.Context, venueID uuid.UUID) (*VenueStatistics, error)
	CreateBooking(ctx context.Context, input CreateBookingInput) (*domain.Booking, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error
	ConfirmBooking(ctx context.Context, booling_id uuid.UUID) error
	CancelBooking(ctx context.Context, bookingID uuid.UUID, cancelledBy uuid.UUID, reason string) error
	CountActiveBookingsByUser(ctx context.Context, user_id uuid.UUID) (int, error)
	CountCancelledBookingsByUserInWeek(ctx context.Context, userID uuid.UUID) (int, error)
}

type ResponseDetailsBookings struct {
	Id                   uuid.UUID            `json:"id"`
	UserName             string               `json:"user_name"`
	Phone                string               `json:"phone"`
	Email                string               `json:"email"`
	NumberOfParticipants int                  `json:"number_of_participants"`
	VenueName            string               `json:"venue_name"`
	City                 string               `json:"city"`
	Street               string               `json:"street"`
	HouseNumber          string               `json:"house_number"`
	Floor                *string              `json:"floor,omitempty"`
	StartTime            time.Time            `json:"start_time"`
	EndTime              time.Time            `json:"end_time"`
	Duration             int                  `json:"duration"`
	BookingNumber        string               `json:"booking_number"`
	TotalPrice           int                  `json:"total_price"`
	Status               domain.BookingStatus `json:"status"`
	CreatedAt            time.Time            `json:"created_at"`
	CancelReason         *string              `json:"cancel_reason,omitempty"`
	CancelledBy          *string              `json:"cancelled_by,omitempty"`
	CancelledAt          *time.Time           `json:"cancelled_at,omitempty"`
}

type ResponseMyBookings struct {
	Id          uuid.UUID            `json:"id"`
	VenueName   string               `json:"venue_name"`
	City        string               `json:"city"`
	Street      string               `json:"street"`
	HouseNumber string               `json:"house_number"`
	Floor       *string              `json:"floor,omitempty"`
	CoverImage  domain.File          `json:"cover_image"`
	StartTime   time.Time            `json:"start_time"`
	EndTime     time.Time            `json:"end_time"`
	TotalPrice  int                  `json:"total_price"`
	Status      domain.BookingStatus `json:"status"`
}

type ResponseBookings struct {
	Id            uuid.UUID            `json:"id"`
	BookingNumber string               `json:"booking_number"`
	UserName      string               `json:"user_name"`
	Phone         string               `json:"phone"`
	VenueName     string               `json:"venue_name"`
	Photo         *domain.File         `json:"photo"`
	StartTime     time.Time            `json:"start_time"`
	EndTime       time.Time            `json:"end_time"`
	Status        domain.BookingStatus `json:"status"`
	TotalPrice    int                  `json:"total_price"`
	CreatedAt     time.Time            `json:"created_at"`
}

type BookingFilters struct {
	VenueId    *uuid.UUID
	Status     *domain.BookingStatus
	SortDateBy SortDateBy
	Page       int
}

type SortDateBy string

const (
	SortByToday SortDateBy = "today"
	SortByWeek  SortDateBy = "week"
	SortByMonth SortDateBy = "month"
)

type VenueStatistics struct {
	RevenueThisMonth     int     `json:"revenue_this_month"`
	RevenueLastMonth     int     `json:"revenue_last_month"`
	RevenueTotal         int     `json:"revenue_total"`
	BookingsThisMonth    int     `json:"bookings_this_month"`
	CancelledThisMonth   int     `json:"cancelled_this_month"`
	PopularDayOfWeek     string  `json:"popular_day_of_week"`
	OccupancyRatePercent float64 `json:"occupancy_rate_percent"`
}

type CreateBookingInput struct {
	UserID               uuid.UUID
	UserEmail            string
	NumberOfParticipants int
	VenueID              uuid.UUID
	TimeSlotIDs          []uuid.UUID
	PaymentMethod        string
}

type Reviews interface {
	GetById(ctx context.Context, review_id uuid.UUID) (*domain.Review, error)
	GetReviews(ctx context.Context, venue_id uuid.UUID, page int) ([]domain.Review, int, error)
	AddReview(ctx context.Context, review domain.Review) error
	ReplyReview(ctx context.Context, review_id uuid.UUID, response string) error
	DeleteReview(ctx context.Context, review_id uuid.UUID) error
}

type Favorites interface {
	GetFavorites(ctx context.Context, user_id uuid.UUID, page int) ([]ResponseFavorite, int, error)
	AddToFavorites(ctx context.Context, favorite domain.Favorite) error
	DeleteFavorite(ctx context.Context, id uuid.UUID) error
}

type ResponseFavorite struct {
	Id              uuid.UUID   `json:"id"`
	VenueId         uuid.UUID   `json:"venue_id"`
	VenueName       string      `json:"venue_name"`
	City            string      `json:"city"`
	Street          string      `json:"street"`
	HouseNumber     string      `json:"house_number"`
	Floor           *string     `json:"floor,omitempty"`
	Price           int         `json:"price"`
	CoverImage      domain.File `json:"cover_image"`
	Rating          *float64    `json:"rating,omitempty"`
	NumberOfReviews *int        `json:"number_of_reviews,omitempty"`
}

type Repositories struct {
	Users        Users
	Venues       Venues
	Applications Applications
	Sessions     Sessions
	Files        Files
	TimeSlots    TimeSlots
	Bookings     Bookings
	Reviews      Reviews
	Favorites    Favorites
}

func NewRepositories(db *sql.DB, cache cache.Cache) *Repositories {
	return &Repositories{
		Users:        NewUsersRepo(db),
		Applications: NewApplicationRepo(db),
		Sessions:     NewSessionRepo(cache),
		Files:        NewFileRepo(db),
		Venues:       NewVenueRepo(db),
		TimeSlots:    NewTimeSlotRepo(db),
		Bookings:     NewBookingRepo(db),
		Favorites:    NewFavoritesRepo(db),
		Reviews:      NewReviewsRepo(db),
	}
}
