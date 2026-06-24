package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/pkg/cache"
	"SGRS/pkg/logger"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type BookingService struct {
	repoBooking  repository.Bookings
	repoTimeSlot repository.TimeSlots
	repoUsers    repository.Users
	emailService Email
	cache        cache.Cache
}

func NewBookingService(repoBooking repository.Bookings, repoTimeSlot repository.TimeSlots, repoUsers repository.Users, emailService Email, cache cache.Cache) *BookingService {
	return &BookingService{
		repoBooking:  repoBooking,
		repoTimeSlot: repoTimeSlot,
		repoUsers:    repoUsers,
		emailService: emailService,
		cache:        cache,
	}
}

func (s *BookingService) GetMyBookings(ctx context.Context, user_id uuid.UUID, page int) ([]repository.ResponseMyBookings, int, error) {
	return s.repoBooking.GetMyBookings(ctx, user_id, page)
}

func (s *BookingService) GetBookingsByOwner(ctx context.Context, ownerId uuid.UUID, filters repository.BookingFilters) ([]repository.ResponseBookings, int, error) {
	return s.repoBooking.GetBookingsByOwner(ctx, ownerId, filters)
}

func (s *BookingService) GetDetailsBooking(ctx context.Context, booking_id uuid.UUID) (*repository.ResponseDetailsBookings, error) {
	return s.repoBooking.GetDetailsBooking(ctx, booking_id)
}

func (s *BookingService) GetStatistics(ctx context.Context, venueID uuid.UUID) (*repository.VenueStatistics, error) {
	return s.repoBooking.GetStatistics(ctx, venueID)
}

func (s *BookingService) GetMyActivity(ctx context.Context, user_id uuid.UUID) (int, int, error) {
	return s.repoBooking.GetMyActivity(ctx, user_id)
}

func (s *BookingService) CreateBooking(ctx context.Context, input repository.CreateBookingInput) (*domain.Booking, error) {
	user, _ := s.repoUsers.GetById(ctx, input.UserID)
	if user.IsBlocked && user.BlockedUntil.After(time.Now()) {
		return nil, domain.NewForbidden("your account is temporarily blocked due to missed bookings")
	}

	if len(input.TimeSlotIDs) == 0 {
		return nil, domain.NewBadRequest("select at least one time slot")
	}
	activeCount, err := s.repoBooking.CountActiveBookingsByUser(ctx, input.UserID)
	if activeCount >= 2 {
		return nil, domain.NewConflict("you have reached the limit of active bookings")
	}
	now := time.Now()
	lockedSlots := []uuid.UUID{}
	for _, slotId := range input.TimeSlotIDs {
		slot, err := s.repoTimeSlot.GetTimeSlotById(ctx, slotId)
		if err != nil {
			return nil, domain.PassThrough(err)
		}

		if slot.StartTime.Before(now) {
			return nil, domain.NewConflict(fmt.Sprintf("slot %s is already past", slotId))
		}

		if slot.Status != domain.SlotAvailable {
			return nil, domain.NewConflict("This slot is not free")
		}

		if err := s.cache.LockSlot(ctx, slotId, input.UserID); err != nil {
			for _, locked := range lockedSlots {
				_ = s.cache.UnlockSlot(ctx, locked)
			}
			return nil, domain.NewConflict(fmt.Sprintf("slot %s is already being booked", slotId))
		}
		lockedSlots = append(lockedSlots, slotId)
	}

	booking, err := s.repoBooking.CreateBooking(ctx, input)
	if err != nil {
		for _, slotID := range lockedSlots {
			_ = s.cache.UnlockSlot(ctx, slotID)
		}
		return nil, domain.PassThrough(err)
	}
	for _, slotID := range lockedSlots {
		_ = s.cache.UnlockSlot(ctx, slotID)
	}
	go func() {
		if err := s.emailService.SendBooking(booking.UserEmail, *booking); err != nil {
			logger.Error("failed to send email")
		}
	}()
	return booking, nil
}

func (s *BookingService) ConfirmBooking(ctx context.Context, booking_id uuid.UUID) error {
	return s.repoBooking.ConfirmBooking(ctx, booking_id)
}

func (s *BookingService) CancelBooking(ctx context.Context, bookingId uuid.UUID, cancelledBy uuid.UUID, reason string) error {
	if reason == "" {
		return domain.NewValidation("cancel reason is required")
	}

	booking, err := s.repoBooking.GetBookingById(ctx, bookingId)
	if err != nil {
		return domain.PassThrough(err)
	}

	if cancelledBy == booking.UserID {
		user, err := s.repoUsers.GetById(ctx, booking.UserID)
		if err != nil {
			return domain.PassThrough(err)
		}
		if user.IsBlocked && user.BlockedUntil.After(time.Now()) {
			return domain.NewForbidden("your account is temporarily blocked")
		}

		cancelCount, err := s.repoBooking.CountCancelledBookingsByUserInWeek(ctx, booking.UserID)
		if err != nil {
			return domain.PassThrough(err)
		}
		if cancelCount >= 2 {
			_ = s.repoUsers.BlockUser(ctx, booking.UserID, time.Now().Add(14*24*time.Hour))
			return domain.NewForbidden("you have reached the weekly cancellation limit and your account has been temporarily blocked")
		}
	}

	if err := s.repoBooking.CancelBooking(ctx, bookingId, cancelledBy, reason); err != nil {
		return domain.PassThrough(err)
	}

	go func() {
		if err := s.emailService.CancelBooking(booking.UserEmail, reason); err != nil {
			logger.Error("failed to send email")
		}
	}()
	return nil
}
