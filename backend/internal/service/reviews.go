package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/pkg/logger"
	"context"
	"math"
	"time"

	"github.com/google/uuid"
)

type ReviewsService struct {
	repoReview   repository.Reviews
	repoBooking  repository.Bookings
	repoVenue    repository.Venues
	repoUser     repository.Users
	emailService Email
}

func NewReviewsService(repoReview repository.Reviews, repoBooking repository.Bookings, repoVenue repository.Venues, repoUser repository.Users, emailService Email) *ReviewsService {
	return &ReviewsService{
		repoReview:   repoReview,
		repoBooking:  repoBooking,
		repoVenue:    repoVenue,
		repoUser:     repoUser,
		emailService: emailService,
	}
}

func (s *ReviewsService) GetReviews(ctx context.Context, venue_id uuid.UUID, page int) ([]domain.Review, int, error) {
	return s.repoReview.GetReviews(ctx, venue_id, page)
}

func (s *ReviewsService) AddReview(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID, input ReviewInput) error {
	user, err := s.repoUser.GetById(ctx, userID)
	if err != nil {
		return domain.PassThrough(err)
	}

	booking, err := s.repoBooking.GetBookingById(ctx, bookingID)
	if err != nil {
		return domain.PassThrough(err)
	}
	if booking.Status != domain.BookingCompleted {
		return domain.NewValidation("review can only be added after the visit is completed")
	}

	venue, err := s.repoVenue.GetAllDetailsVenue(ctx, booking.VenueID)
	if err != nil {
		return domain.PassThrough(err)
	}
	owner, err := s.repoUser.GetById(ctx, venue.OwnerID)
	if err != nil {
		return domain.PassThrough(err)
	}

	oldCount := 0
	if venue.NumberOfReviews != nil {
		oldCount = *venue.NumberOfReviews
	}
	newCount := oldCount + 1

	oldAVG := func(v *float64) float64 {
		if v == nil {
			return 0
		}
		return *v
	}
	rating := float64((input.RatingInfrastructure + input.RatingStaff + input.RatingSurface) / 3)

	newRatingAVG := (oldAVG(venue.RatingAVG)*float64(oldCount) + float64(rating)) / float64(newCount)
	newInfraAVG := (oldAVG(venue.RatingInfrastructureAVG)*float64(oldCount) + float64(input.RatingInfrastructure)) / float64(newCount)
	newStaffAVG := (oldAVG(venue.RatingStaffAVG)*float64(oldCount) + float64(input.RatingStaff)) / float64(newCount)
	newSurfaceAVG := (oldAVG(venue.RatingSurfaceAVG)*float64(oldCount) + float64(input.RatingSurface)) / float64(newCount)

	updateRating := repository.VenueRatingInput{
		RatingAVG:               math.Round(newRatingAVG*10) / 10,
		RatingInfrastructureAVG: math.Round(newInfraAVG*10) / 10,
		RatingStaffAVG:          math.Round(newStaffAVG*10) / 10,
		RatingSurfaceAVG:        math.Round(newSurfaceAVG*10) / 10,
		NumberOfReviews:         newCount,
	}

	if err := s.repoVenue.UpdateVenueRating(ctx, venue.ID, updateRating); err != nil {
		return domain.NewInternal(err)
	}

	review := domain.Review{
		Id:                   uuid.New(),
		UserId:               userID,
		UserName:             user.Name,
		UserPhoto:            user.Photo,
		UserPhotoId:          user.PhotoId,
		VenueId:              booking.VenueID,
		BookingId:            bookingID,
		RatingInfrastructure: input.RatingInfrastructure,
		RatingStaff:          input.RatingStaff,
		RatingSurface:        input.RatingSurface,
		Rating:               rating,
		Comment:              input.Comment,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	if err := s.repoReview.AddReview(ctx, review); err != nil {
		return domain.PassThrough(err)
	}
	go func() {
		if err := s.emailService.SendReview(owner.Email, user.Name, venue.Name, review.Comment); err != nil {
			logger.Errorf("failed to send review: %v", err)
		}
	}()
	return nil
}

func (s *ReviewsService) ReplyReview(ctx context.Context, review_id uuid.UUID, response string) error {
	review, err := s.repoReview.GetById(ctx, review_id)
	if err != nil {
		return domain.PassThrough(err)
	}
	user, err := s.repoUser.GetById(ctx, review.UserId)
	if err != nil {
		return domain.PassThrough(err)
	}
	venue, err := s.repoVenue.GetAllDetailsVenue(ctx, review.VenueId)
	if err != nil {
		return domain.PassThrough(err)
	}
	if err := s.repoReview.ReplyReview(ctx, review_id, response); err != nil {
		return domain.PassThrough(err)
	}
	go func() {
		if err := s.emailService.SendReplyReview(user.Email, response, venue.Name); err != nil {
			logger.Errorf("failed to send reply review: %v", err)
		}
	}()
	return nil
}

func (s *ReviewsService) DeleteReview(ctx context.Context, review_id uuid.UUID) error {
	if err := s.repoReview.DeleteReview(ctx, review_id); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}
