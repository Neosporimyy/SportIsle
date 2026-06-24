package service

import (
	"SGRS/internal/config"
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/pkg/auth"
	"SGRS/pkg/cache"
	"SGRS/pkg/email"
	"SGRS/pkg/hash"
	"SGRS/pkg/maps"
	"SGRS/pkg/oauth"
	"SGRS/pkg/storage"
	"context"
	"mime/multipart"

	"github.com/google/uuid"
	"github.com/ringsaturn/tzf"
)

type UserRegisterInput struct {
	Name       string       `json:"name"`
	Email      string       `json:"email"`
	Phone      string       `json:"phone"`
	Photo      *domain.File `json:"photo,omitempty"`
	PhotoId    *uuid.UUID   `json:"photo_id,omitempty"`
	Password   string       `json:"password"`
	VerifyCode string       `json:"verify_code"`
}

type OwnerApplicationInput struct {
	Name        string  `json:"name"`
	VenueName   string  `json:"venue_name"`
	City        string  `json:"city"`
	Street      string  `json:"street"`
	HouseNumber string  `json:"house_number"`
	Floor       *string `json:"floor"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email"`
}

type LoginInput struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	UserAgent string `json:"-"`
	IpAddress string `json:"-"`
}

type VenueInput struct {
	Id           uuid.UUID          `json:"id"`
	Name         string             `json:"name"`
	OwnerId      uuid.UUID          `json:"owner_id"`
	Description  string             `json:"description"`
	City         string             `json:"city"`
	Street       string             `json:"street"`
	HouseNumber  string             `json:"house_number"`
	Floor        *string            `json:"floor"`
	Phone        string             `json:"phone"`
	CoverImage   domain.File        `json:"cover_image"`
	CoverImageId uuid.UUID          `json:"cover_image_id"`
	Video        *domain.File       `json:"video,omitempty"`
	VideoId      *uuid.UUID         `json:"video_id,omitempty"`
	Images       []domain.File      `json:"images"`
	SportTypes   []domain.SportType `json:"sport_types"`
	Facilities   FacilitiesInput    `json:"facilities"`
	Dimensions   DimensionsInput    `json:"dimensions"`
	Surface      domain.Surface     `json:"surface"`
	Capacity     int                `json:"capacity"`
	IsIndoor     bool               `json:"is_indoor"`
}

type FacilitiesInput struct {
	CloakRoom bool `json:"cloakroom"`
	Stands    bool `json:"stands"`
	Shower    bool `json:"shower"`
	Lighting  bool `json:"lighting"`
	Parking   bool `json:"parking"`
	Inventory bool `json:"inventory"`
}

type DimensionsInput struct {
	Length float64 `json:"length"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

type Tokens struct {
	AccessToken  string
	RefreshToken string
}

type Users interface {
	GetProfile(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetById(ctx context.Context, user_id uuid.UUID) (*domain.User, error)
	UpdateProfile(ctx context.Context, id uuid.UUID, input repository.UserUpdateInput) error
	UploadPhoto(ctx context.Context, id uuid.UUID, photo *multipart.FileHeader) error
	DeletePhoto(ctx context.Context, user_id uuid.UUID) error
	ChangePassword(ctx context.Context, oldPassword, newPassword string, user_id uuid.UUID) error
}

type Auths interface {
	UserRegister(ctx context.Context, input UserRegisterInput, photo *multipart.FileHeader) error
	OwnerRegister(ctx context.Context, input OwnerApplicationInput) error
	Login(ctx context.Context, input LoginInput) (Tokens, error)
	GoogleAuthURL(ctx context.Context) (string, error)
	GoogleCallback(ctx context.Context, code, state, userAgent, ipAddress string) (Tokens, error)
	Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (Tokens, error)
	Logout(ctx context.Context, refreshToken string) error
	LogoutAll(ctx context.Context, userID uuid.UUID, currentRefreshToken string) error
	GetActiveSessions(ctx context.Context, userID uuid.UUID) ([]domain.Session, error)
	TerminateSession(ctx context.Context, user_id uuid.UUID, session_id string) error
	ForgotPassword(ctx context.Context, email string) error
	SendRegisterCode(ctx context.Context, email string) error
	VerifyCode(ctx context.Context, email, code string) error
	ResetPassword(ctx context.Context, input ResetPasswordInput) error
}

type ResetPasswordInput struct {
	Email       string
	VerifyCode  string
	NewPassword string
}

type Files interface {
	UploadPhoto(ctx context.Context, fileHeader *multipart.FileHeader, uploadedBy uuid.UUID, checkResolution bool) (domain.File, error)
	UploadVideo(ctx context.Context, fileHeader *multipart.FileHeader, uploadedBy uuid.UUID) (domain.File, error)
	UploadPhotos(ctx context.Context, fileHeaders []*multipart.FileHeader, uploadedBy uuid.UUID) ([]domain.File, error)
	DeleteFile(ctx context.Context, id uuid.UUID) error
}

type Venues interface {
	GetVenuesWithFilters(ctx context.Context, filters repository.VenueFilters) ([]repository.ResponseVenue, int, error)
	GetAllDetailsVenue(ctx context.Context, id_venue uuid.UUID) (*repository.ResponseDetailsVenue, error)
	GetMyVenues(ctx context.Context, owner_id uuid.UUID) ([]repository.ReponseMyVenue, error)
	GetCitiesOfActiveVenues(ctx context.Context) ([]repository.CityItem, error)
	CreateVenue(ctx context.Context, input VenueInput) error
	UpdateVenue(ctx context.Context, input repository.VenueUpdateInput, id uuid.UUID) error
	DeleteVenue(ctx context.Context, id uuid.UUID) error
	UpdateStatusVenue(ctx context.Context, venueId uuid.UUID) error
	UploadVenueImages(ctx context.Context, venueId uuid.UUID, ownerId uuid.UUID, fileHeaders []*multipart.FileHeader) error
	DeleteVenueImages(ctx context.Context, venueId uuid.UUID, fileIds []uuid.UUID) error
}

type TimeSlots interface {
	GetScheduleByVenue(ctx context.Context, venueID uuid.UUID) (*repository.AvailabilityResponse, error)
	GetTemplatesByVenue(ctx context.Context, venue_id uuid.UUID) ([]repository.TemplateRow, error)
	CreateSchedule(ctx context.Context, input repository.CreateScheduleInput) error
}

type Bookings interface {
	GetMyBookings(ctx context.Context, user_id uuid.UUID, page int) ([]repository.ResponseMyBookings, int, error)
	GetBookingsByOwner(ctx context.Context, ownerId uuid.UUID, filters repository.BookingFilters) ([]repository.ResponseBookings, int, error)
	GetDetailsBooking(ctx context.Context, booking_id uuid.UUID) (*repository.ResponseDetailsBookings, error)
	GetStatistics(ctx context.Context, venueID uuid.UUID) (*repository.VenueStatistics, error)
	GetMyActivity(ctx context.Context, user_id uuid.UUID) (int, int, error)
	CreateBooking(ctx context.Context, input repository.CreateBookingInput) (*domain.Booking, error)
	ConfirmBooking(ctx context.Context, booking_id uuid.UUID) error
	CancelBooking(ctx context.Context, bookingId uuid.UUID, cancelledBy uuid.UUID, reason string) error
}
type Favorite interface {
	GetFavorites(ctx context.Context, user_id uuid.UUID, page int) ([]repository.ResponseFavorite, int, error)
	AddToFavorites(ctx context.Context, user_id uuid.UUID, venue_id uuid.UUID) error
	DeleteFavorite(ctx context.Context, id uuid.UUID) error
}

type Review interface {
	GetReviews(ctx context.Context, venue_id uuid.UUID, page int) ([]domain.Review, int, error)
	AddReview(ctx context.Context, user_id uuid.UUID, booking_id uuid.UUID, input ReviewInput) error
	ReplyReview(ctx context.Context, review_id uuid.UUID, response string) error
	DeleteReview(ctx context.Context, review_id uuid.UUID) error
}

type ReviewInput struct {
	RatingInfrastructure int    `json:"rating_infrastructure"`
	RatingStaff          int    `json:"rating_staff"`
	RatingSurface        int    `json:"rating_surface"`
	Comment              string `json:"comment"`
}

type Admins interface {
	GetApplications(ctx context.Context, filters repository.ApplicationFilter) ([]domain.OwnerApplication, int, error)
	GetVenues(ctx context.Context, filter repository.VenueStatusFilter) ([]repository.ResponseVenues, int, error)
	GetCitiesApplication(ctx context.Context) ([]string, error)
	ApproveApplication(ctx context.Context, id uuid.UUID) error
	ApproveVenue(ctx context.Context, id uuid.UUID) error
	RejectApplication(ctx context.Context, id uuid.UUID, reason string) error
	RejectVenue(ctx context.Context, id uuid.UUID, reason string) error
	GetStatistics(ctx context.Context) (*repository.FullStatistics, error)
}

type Email interface {
	SendWelcome(toEmail, userName string) error
	ConfirmEmail(toEmail, code string) error
	ForgotPassword(toEmail string, code string) error
	ApproveApplication(utoEmail string, name, tempPassword string) error
	RejectApplication(toEmail, reason string) error
	SendBooking(toEmail string, booking domain.Booking) error
	CancelBooking(toEmail, reason string) error
	ConfirmVenue(toEmail string, venueName string) error
	RejectVenue(toEmail, reason string) error
	SendReview(toEmail, name, venueName string, comment string) error
	SendReplyReview(toEmail, comment, venueName string) error
}

type Services struct {
	Auths     Auths
	Files     Files
	Users     Users
	Venues    Venues
	TimeSlots TimeSlots
	Bookings  Bookings
	Favorite  Favorite
	Review    Review
	Admins    Admins
	Email     Email
}

type Deps struct {
	Repos       *repository.Repositories
	Cfg         *config.Config
	Hasher      hash.PasswordHasher
	Manager     auth.Manager
	OAuth       *oauth.GoogleProvider
	Storage     storage.Provider
	Maps        maps.Provider
	Finder      tzf.F
	EmailSender email.Sender
	Cache       cache.Cache
}

func NewService(deps Deps) *Services {
	fileService := NewFilesService(deps.Repos.Files, deps.Storage)
	emailService := NewEmailService(deps.EmailSender)
	userService := NewUserService(deps.Repos.Users, fileService)
	autService := NewAuthService(deps.Repos.Users, deps.Repos.Applications, deps.Repos.Sessions, fileService, emailService, deps.OAuth, deps.Cache, deps.Manager)
	venueService := NewVenueService(deps.Repos.Venues, fileService, deps.Maps)
	timeSlotsService := NewTimeSlotService(deps.Repos.TimeSlots, deps.Repos.Venues, deps.Finder)
	bookingService := NewBookingService(deps.Repos.Bookings, deps.Repos.TimeSlots, deps.Repos.Users, emailService, deps.Cache)
	favoriteService := NewFavoritesService(deps.Repos.Favorites, deps.Repos.Venues)
	reviewService := NewReviewsService(deps.Repos.Reviews, deps.Repos.Bookings, deps.Repos.Venues, deps.Repos.Users, emailService)
	adminService := NewAdminService(fileService, emailService, deps.Repos.Applications, deps.Repos.Users, deps.Repos.Venues)

	return &Services{
		Users:     userService,
		Auths:     autService,
		Files:     fileService,
		Venues:    venueService,
		TimeSlots: timeSlotsService,
		Bookings:  bookingService,
		Email:     emailService,
		Favorite:  favoriteService,
		Review:    reviewService,
		Admins:    adminService,
	}
}
