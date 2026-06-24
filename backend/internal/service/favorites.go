package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"context"
	"time"

	"github.com/google/uuid"
)

type FavoritesService struct {
	repoFavorite repository.Favorites
	repoVenue    repository.Venues
}

func NewFavoritesService(repoFavorite repository.Favorites, repoVenue repository.Venues) *FavoritesService {
	return &FavoritesService{
		repoFavorite: repoFavorite,
		repoVenue:    repoVenue,
	}
}

func (s *FavoritesService) GetFavorites(ctx context.Context, user_id uuid.UUID, page int) ([]repository.ResponseFavorite, int, error) {
	return s.repoFavorite.GetFavorites(ctx, user_id, page)

}

func (s *FavoritesService) AddToFavorites(ctx context.Context, user_id uuid.UUID, venue_id uuid.UUID) error {
	venue, err := s.repoVenue.GetAllDetailsVenue(ctx, venue_id)
	if err != nil {
		return domain.PassThrough(err)
	}
	err = s.repoFavorite.AddToFavorites(ctx, domain.Favorite{
		Id:        uuid.New(),
		UserId:    user_id,
		VenueId:   venue_id,
		VenueName: venue.Name,
		CreatedAt: time.Now(),
	})
	if err != nil {
		return domain.PassThrough(err)
	}
	return nil
}

func (s *FavoritesService) DeleteFavorite(ctx context.Context, id uuid.UUID) error {
	if err := s.repoFavorite.DeleteFavorite(ctx, id); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}
