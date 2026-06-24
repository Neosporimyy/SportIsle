package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/pkg/hash"
	"SGRS/pkg/logger"
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
)

type AdminService struct {
	fileService  Files
	emailService Email
	appRepo      repository.Applications
	userRepo     repository.Users
	venueRepo    repository.Venues
}

func NewAdminService(fileService Files, emailService Email, app repository.Applications, userRepo repository.Users, venue repository.Venues) *AdminService {
	return &AdminService{
		fileService:  fileService,
		emailService: emailService,
		appRepo:      app,
		userRepo:     userRepo,
		venueRepo:    venue,
	}
}

func (s *AdminService) GetApplications(ctx context.Context, filters repository.ApplicationFilter) ([]domain.OwnerApplication, int, error) {
	applications, total, err := s.appRepo.GetApplications(ctx, filters)
	if err != nil {
		return nil, 0, domain.PassThrough(err)
	}
	return applications, total, nil
}

func (s *AdminService) GetCitiesApplication(ctx context.Context) ([]string, error) {
	return s.appRepo.GetCities(ctx)
}

func (s *AdminService) GetVenues(ctx context.Context, filter repository.VenueStatusFilter) ([]repository.ResponseVenues, int, error) {
	venues, total, err := s.venueRepo.GetVenuesForAdmin(ctx, filter)
	if err != nil {
		return nil, 0, domain.PassThrough(err)
	}
	return venues, total, nil

}

func (s *AdminService) ApproveApplication(ctx context.Context, id uuid.UUID) error {
	application, err := s.appRepo.GetApplicationByID(ctx, id)
	if err != nil {
		return domain.PassThrough(err)
	}

	if application.Status != domain.ApplicationStatusPending {
		return domain.NewConflict(fmt.Sprintf("application is already %s", application.Status))
	}

	tempPassword := generateTempPassword()
	hasher := hash.NewArgon2Hasher()
	passwordHash, err := hasher.Hash(tempPassword)
	if err != nil {
		return domain.NewInternal(err)
	}

	err = s.appRepo.ApproveApplication(ctx, id, domain.User{
		ID:        uuid.New(),
		Name:      application.Name,
		Email:     application.Email,
		Phone:     application.Phone,
		Password:  passwordHash,
		Role:      domain.RoleOwner,
		CreatedAt: time.Now(),
	})
	if err != nil {
		return domain.PassThrough(err)
	}

	go func() {
		if err := s.emailService.ApproveApplication(application.Email, application.Name, tempPassword); err != nil {
			logger.Errorf("failed to send approval email: %v", err)
		}
	}()

	return nil
}

func (s *AdminService) ApproveVenue(ctx context.Context, id uuid.UUID) error {
	venue, err := s.venueRepo.GetAllDetailsVenue(ctx, id)
	if err != nil {
		return domain.PassThrough(err)
	}
	if venue.Status != domain.StatusPending {
		return domain.NewConflict(fmt.Sprintf("venue is already %s", venue.Status))
	}
	if venue.Reason != nil {
		venue.Reason = nil
	}
	owner, err := s.userRepo.GetById(ctx, venue.OwnerID)
	if err != nil {
		return domain.PassThrough(err)
	}

	err = s.venueRepo.ApproveVenue(ctx, id)
	if err != nil {
		return domain.PassThrough(err)
	}

	go func() {
		if err := s.emailService.ConfirmVenue(owner.Email, venue.Name); err != nil {
			logger.Error("failed to send email")
		}
	}()
	return nil

}

func (s *AdminService) RejectApplication(ctx context.Context, id uuid.UUID, reason string) error {
	if reason == "" {
		return domain.NewValidation("reason is required")
	}
	application, err := s.appRepo.GetApplicationByID(ctx, id)
	if err != nil {
		return domain.PassThrough(err)
	}
	if application.Status != domain.ApplicationStatusPending {
		return domain.NewConflict(fmt.Sprintf("application is already %s", application.Status))
	}

	if err := s.appRepo.RejectApplication(ctx, id, reason); err != nil {
		return domain.PassThrough(err)

	}
	go func() {
		if err := s.emailService.RejectApplication(application.Email, reason); err != nil {
			logger.Errorf("failed to send email")
		}
	}()
	return nil
}

func (s *AdminService) RejectVenue(ctx context.Context, id uuid.UUID, reason string) error {
	if reason == "" {
		return domain.NewValidation("reason is required")
	}
	venue, err := s.venueRepo.GetAllDetailsVenue(ctx, id)
	if err != nil {
		return domain.PassThrough(err)
	}

	if venue.Status != domain.StatusPending {
		return domain.NewConflict(fmt.Sprintf("venue is already %s", venue.Status))
	}

	owner, err := s.userRepo.GetById(ctx, venue.OwnerID)
	if err != nil {
		return domain.PassThrough(err)
	}

	if err := s.venueRepo.RejectVenue(ctx, id); err != nil {
		return domain.PassThrough(err)
	}
	go func() {
		if err := s.emailService.RejectVenue(owner.Email, reason); err != nil {
			logger.Error("failed to send email")
		}
	}()
	return nil
}

func (s *AdminService) GetStatistics(ctx context.Context) (*repository.FullStatistics, error) {
	statistics, err := s.userRepo.GetStatisticsForAdmin(ctx)
	if err != nil {
		return nil, domain.PassThrough(err)
	}
	return statistics, nil
}

func generateTempPassword() string {
	chars := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	temp_password := ""
	l := len(chars)
	for i := 0; i < 10; i++ {
		temp_password += string(chars[rand.Intn(l)])
	}
	return temp_password
}
