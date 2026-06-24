package repository

import (
	"SGRS/internal/domain"
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type FavoritesRepo struct {
	db *sql.DB
}

func NewFavoritesRepo(Db *sql.DB) *FavoritesRepo {
	return &FavoritesRepo{
		db: Db,
	}
}

func (r *FavoritesRepo) GetFavorites(ctx context.Context, user_id uuid.UUID, page int) ([]ResponseFavorite, int, error) {
	const limit = 10
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit

	var total int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM favorites WHERE user_id = $1`, user_id).Scan(&total)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}

	query := `SELECT fav.id, fav.venue_id, fav.venue_name, av.city, av.street, av.house_number, av.floor, v.price_per_half_hour,
	v.average_rating, v.number_of_reviews, f.id, f.name, f.path, f.type, f.content_type, f.size, f.width, f.height, f.uploaded_by, f.uploaded_at
	FROM favorites fav
	JOIN venues v ON v.id = fav.venue_id
	JOIN files f ON f.id = v.cover_image_id
	JOIN address_venue av ON av.id = v.address_id
	WHERE user_id = $1
	ORDER BY fav.created_at DESC
	LIMIT $2 OFFSET $3`

	rows, err := r.db.QueryContext(ctx, query, user_id, limit, offset)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	defer rows.Close()

	var favorites []ResponseFavorite
	for rows.Next() {
		var fav ResponseFavorite
		err := rows.Scan(&fav.Id, &fav.VenueId, &fav.VenueName, &fav.City, &fav.Street, &fav.HouseNumber, &fav.Floor, &fav.Price, &fav.Rating, &fav.NumberOfReviews,
			&fav.CoverImage.ID, &fav.CoverImage.Name, &fav.CoverImage.Path, &fav.CoverImage.Type, &fav.CoverImage.ContentType, &fav.CoverImage.Size, &fav.CoverImage.Width,
			&fav.CoverImage.Height, &fav.CoverImage.UploadedBy, &fav.CoverImage.UploadedAt)
		if err != nil {
			return nil, 0, domain.NewInternal(err)
		}
		favorites = append(favorites, fav)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	return favorites, total, nil
}

func (r *FavoritesRepo) AddToFavorites(ctx context.Context, favorite domain.Favorite) error {
	query := `INSERT INTO favorites (id, user_id, venue_id, venue_name, created_at)
	VALUES ($1, $2, $3, $4, $5)`

	_, err := r.db.ExecContext(ctx, query, favorite.Id, favorite.UserId, favorite.VenueId, favorite.VenueName, favorite.CreatedAt)
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil

}

func (r *FavoritesRepo) DeleteFavorite(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM favorites WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return domain.NewInternal(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.NewInternal(err)
	}
	if rowsAffected == 0 {
		return domain.NewNotFound("favorite")
	}
	return nil
}
