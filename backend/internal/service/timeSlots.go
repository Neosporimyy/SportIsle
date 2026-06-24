package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/ringsaturn/tzf"
)

type TimeSlotsService struct {
	repoSlots repository.TimeSlots
	repoVenue repository.Venues
	finder    tzf.F
}

func NewTimeSlotService(repoSlots repository.TimeSlots, repoVenue repository.Venues, finder tzf.F) *TimeSlotsService {
	return &TimeSlotsService{
		repoSlots: repoSlots,
		repoVenue: repoVenue,
		finder:    finder,
	}
}

func (s *TimeSlotsService) GetScheduleByVenue(ctx context.Context, venueId uuid.UUID) (*repository.AvailabilityResponse, error) {
	venue, err := s.repoVenue.GetAllDetailsVenue(ctx, venueId)
	if err != nil {
		return nil, domain.PassThrough(err)
	}
	timeZone := s.finder.GetTimezoneName(venue.Longitude, venue.Latitude)

	schedule, err := s.repoSlots.GetScheduleByVenue(ctx, venueId, timeZone)
	if err != nil {
		return nil, domain.PassThrough(err)
	}
	return schedule, nil
}

func (s *TimeSlotsService) GetTemplatesByVenue(ctx context.Context, venue_id uuid.UUID) ([]repository.TemplateRow, error) {
	return s.repoSlots.GetTemplatesByVenue(ctx, venue_id)
}

func (s *TimeSlotsService) CreateSchedule(ctx context.Context, input repository.CreateScheduleInput) error {
	venue, err := s.repoVenue.GetAllDetailsVenue(ctx, input.VenueId)
	if err != nil {
		return domain.PassThrough(err)
	}
	if venue.OwnerID != input.OwnerId {
		return domain.NewForbidden("venue does not belong to you")
	}

	if len(input.Templates) == 0 {
		return domain.NewValidation("schedule must have at least one template")
	}

	var minPrice int = 100000
	for _, t := range input.Templates {
		if t.DayOfWeek < 1 || t.DayOfWeek > 7 {
			return domain.NewValidation(fmt.Sprintf("invalid day_of_week: %d (must be 1–7)", t.DayOfWeek))
		}
		if t.Price <= 0 {
			return domain.NewValidation("price must be greater than 0")
		}
		if minPrice > t.Price {
			minPrice = t.Price
		}

		start, err := time.Parse("15:04", t.StartTime)
		if err != nil {
			return domain.NewValidation(fmt.Sprintf("invalid start_time format '%s': must be HH:MM", t.StartTime))
		}
		end, err := time.Parse("15:04", t.EndTime)
		if err != nil {
			return domain.NewValidation(fmt.Sprintf("invalid end_time format '%s': must be HH:MM", t.EndTime))
		}
		if !end.After(start) {
			return domain.NewValidation("end_time must be after start_time")
		}
	}

	input.MinPrice = minPrice * 2
	input.TimeZone = s.finder.GetTimezoneName(venue.Longitude, venue.Latitude)

	if err := s.repoSlots.CreateSсhedule(ctx, input); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}
