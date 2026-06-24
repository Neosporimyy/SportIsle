package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/pkg/hash"
	"SGRS/pkg/logger"

	"context"
	"mime/multipart"

	"github.com/google/uuid"
)

type UserService struct {
	repo        repository.Users
	fileService Files
}

func NewUserService(repo repository.Users, fileService Files) *UserService {
	return &UserService{
		repo:        repo,
		fileService: fileService,
	}
}

func (s *UserService) GetProfile(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := s.repo.GetProfile(ctx, id)
	if err != nil {
		return nil, domain.PassThrough(err)
	}
	return user, nil
}

func (s *UserService) GetById(ctx context.Context, user_id uuid.UUID) (*domain.User, error) {
	user, err := s.repo.GetById(ctx, user_id)
	if err != nil {
		return nil, domain.PassThrough(err)
	}
	return user, nil
}

func (s *UserService) UpdateProfile(ctx context.Context, id uuid.UUID, input repository.UserUpdateInput) error {
	if err := s.repo.UpdateProfile(ctx, id, input); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}

func (s *UserService) UploadPhoto(ctx context.Context, id uuid.UUID, photo *multipart.FileHeader) error {
	if photo == nil {
		return domain.NewValidation("photo is required")
	}

	user, err := s.repo.GetById(ctx, id)
	if err != nil {
		return domain.PassThrough(err)
	}

	if user.PhotoId != nil {
		if err := s.fileService.DeleteFile(ctx, *user.PhotoId); err != nil {
			logger.Warnf("failed to delete to old pgoto: %v", err)
		}
	}

	image, err := s.fileService.UploadPhoto(ctx, photo, user.ID, false)
	if err != nil {
		return domain.PassThrough(err)
	}

	if err := s.repo.UploadPhoto(ctx, id, image.ID); err != nil {
		_ = s.fileService.DeleteFile(ctx, image.ID)
		return domain.PassThrough(err)
	}

	return nil
}

func (s *UserService) DeletePhoto(ctx context.Context, user_id uuid.UUID) error {
	user, err := s.repo.GetById(ctx, user_id)
	if err != nil {
		return domain.PassThrough(err)
	}
	if user.PhotoId == nil {
		return domain.NewValidation("user has no photo")
	}
	if err := s.repo.DeletePhoto(ctx, user_id); err != nil {
		return domain.PassThrough(err)
	}
	_ = s.fileService.DeleteFile(ctx, *user.PhotoId)
	return nil
}

func (s *UserService) ChangePassword(ctx context.Context, oldPassword, newPassword string, user_id uuid.UUID) error {
	user, err := s.repo.GetById(ctx, user_id)
	if err != nil {
		return domain.PassThrough(err)
	}

	hasher := hash.NewArgon2Hasher()

	ok, err := hasher.Verify(oldPassword, user.Password)
	if err != nil {
		return domain.NewInternal(err)
	}
	if !ok {
		return domain.NewUnauthorized("wrong password")
	}

	if newPassword == "" {
		return domain.NewValidation("new password is required")
	}
	newPasswordHash, err := hasher.Hash(newPassword)
	if err != nil {
		return domain.NewInternal(err)
	}

	if err := s.repo.ChangePassword(ctx, newPasswordHash, user_id); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}
