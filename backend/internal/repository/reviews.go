package repository

import (
	"SGRS/internal/domain"
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type ReviewsRepo struct {
	db *sql.DB
}

func NewReviewsRepo(Db *sql.DB) *ReviewsRepo {
	return &ReviewsRepo{
		db: Db,
	}
}

func (r *ReviewsRepo) GetById(ctx context.Context, review_id uuid.UUID) (*domain.Review, error) {
	query := `SELECT user_id, user_name, venue_id, comment FROM reviews WHERE id = $1`

	var review domain.Review
	err := r.db.QueryRowContext(ctx, query, review_id).Scan(&review.UserId, &review.UserName, &review.VenueId, &review.Comment)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("review")
		}
		return nil, domain.NewInternal(err)
	}
	return &review, nil
}

func (r *ReviewsRepo) GetReviews(ctx context.Context, venue_id uuid.UUID, page int) ([]domain.Review, int, error) {
	const limit = 10
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	count := `SELECT COUNT(*) FROM reviews WHERE venue_id = $1`

	var total int
	err := r.db.QueryRowContext(ctx, count, venue_id).Scan(&total)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	query := `SELECT r.id, r.user_name, r.user_photo_id, r.rating_infrastructure, 
	r.rating_staff, r.rating_surface, r.rating, r.comment, r.response, r.created_at,
	f.id, f.name, f.path, f.type, f.content_type, f.size, f.width, f.height, f.uploaded_by, f.uploaded_at
	FROM reviews r
	LEFT JOIN files f ON f.id = r.user_photo_id
	WHERE r.venue_id = $1 ORDER BY r.created_at DESC LIMIT $2 OFFSET $3`

	var (
		fileId          *uuid.UUID
		fileName        *string
		filePath        *string
		fileType        *domain.FileType
		fileContentType *string
		fileSize        *float64
		fileWidth       *int
		fileHeight      *int
		fileUploadedBy  *uuid.UUID
		fileUploadedAt  *time.Time
	)

	rows, err := r.db.QueryContext(ctx, query, venue_id, limit, offset)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	defer rows.Close()

	var reviews []domain.Review
	for rows.Next() {
		var review domain.Review
		if err := rows.Scan(&review.Id, &review.UserName, &review.UserPhotoId, &review.RatingInfrastructure, &review.RatingStaff, &review.RatingSurface, &review.Rating, &review.Comment,
			&review.Response, &review.CreatedAt, &fileId, &fileName, &filePath, &fileType, &fileContentType, &fileSize, &fileWidth, &fileHeight, &fileUploadedBy, &fileUploadedAt,
		); err != nil {
			return nil, 0, domain.NewInternal(err)
		}

		if review.UserPhotoId != nil {
			photo := &domain.File{
				ID:          *fileId,
				Name:        *fileName,
				Path:        *filePath,
				Type:        *fileType,
				ContentType: *fileContentType,
				Size:        *fileSize,
				Width:       *fileWidth,
				Height:      *fileHeight,
				UploadedBy:  *fileUploadedBy,
				UploadedAt:  *fileUploadedAt,
			}
			review.UserPhoto = photo
		}
		reviews = append(reviews, review)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	return reviews, total, nil
}

func (r *ReviewsRepo) AddReview(ctx context.Context, review domain.Review) error {
	query := `INSERT INTO reviews (id, user_id, user_name, user_photo_id, venue_id, 
	booking_id, rating_infrastructure, rating_staff, rating_surface, 
	rating, comment, created_at, updated_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8,  $9, $10, $11, $12, $13)`

	_, err := r.db.ExecContext(ctx, query, review.Id, review.UserId, review.UserName, review.UserPhotoId, review.VenueId, review.BookingId,
		review.RatingInfrastructure, review.RatingStaff, review.RatingSurface, review.Rating, review.Comment,
		review.CreatedAt, review.UpdatedAt)
	if err != nil {
		if isUnique(err) {
			return domain.NewConflict("review for this booking already exists")
		}
		return domain.NewInternal(err)
	}
	return nil
}

func (r *ReviewsRepo) ReplyReview(ctx context.Context, review_id uuid.UUID, response string) error {
	query := `UPDATE reviews SET response = $2, response_at = $3 WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, review_id, response, time.Now())
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (r *ReviewsRepo) DeleteReview(ctx context.Context, review_id uuid.UUID) error {
	query := `DELETE FROM reviews WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, review_id)
	if err != nil {
		return domain.NewInternal(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.NewInternal(err)
	}
	if rowsAffected == 0 {
		return domain.NewNotFound("review")
	}
	return nil
}
