package repository

import (
	"SGRS/internal/domain"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type UsersRepo struct {
	db *sql.DB
}

func NewUsersRepo(Db *sql.DB) *UsersRepo {
	return &UsersRepo{
		db: Db,
	}
}

func (r *UsersRepo) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	query := `
		SELECT u.id, u.name, u.email, u.phone, u.role, u.created_at,
		       f.id, f.name, f.path, f.type, f.content_type, f.size, f.width, f.height, f.uploaded_by, f.uploaded_at
		FROM users u
		LEFT JOIN files f ON f.id = u.photo_id
		WHERE u.id = $1`

	var user domain.User
	var (
		fileID          *uuid.UUID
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

	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID, &user.Name, &user.Email, &user.Phone, &user.Role, &user.CreatedAt,
		&fileID, &fileName, &filePath, &fileType, &fileContentType, &fileSize,
		&fileWidth, &fileHeight, &fileUploadedBy, &fileUploadedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("user")
		}
		return nil, err
	}

	if fileID != nil {
		photo := &domain.File{
			ID:          *fileID,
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
		user.Photo = photo
		user.PhotoId = fileID
	}

	return &user, nil
}

func (r *UsersRepo) GetById(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `SELECT id, name, email, password, photo_id, role, is_blocked, blocked_until, created_at FROM users
	WHERE id = $1`
	var user domain.User
	var photo_id *uuid.UUID
	var blockedUntil *time.Time
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Password,
		&photo_id,
		&user.Role,
		&user.IsBlocked,
		&blockedUntil,
		&user.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("user")
		}
		return nil, err
	}

	if photo_id != nil {
		user.PhotoId = photo_id
	}
	if blockedUntil != nil {
		user.BlockedUntil = *blockedUntil
	}
	return &user, nil
}

func (r *UsersRepo) BlockUser(ctx context.Context, userID uuid.UUID, blockedUntil time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET is_blocked = true, blocked_until = $2 WHERE id = $1`,
		userID, blockedUntil)
	return err
}

func (r *UsersRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
	SELECT id, name, password, phone, email, role, is_blocked, blocked_until FROM users
	WHERE email = $1`
	var user domain.User
	var blockedUntil *time.Time
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Password,
		&user.Phone,
		&user.Email,
		&user.Role,
		&user.IsBlocked,
		&blockedUntil,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("user")
		}
		return nil, err
	}
	if blockedUntil != nil {
		user.BlockedUntil = *blockedUntil
	}
	return &user, nil
}

func (r *UsersRepo) GetByGoogleId(ctx context.Context, googleId string) (*domain.User, error) {
	query := `SELECT id, name, email, phone, role, is_blocked, blocked_until FROM users WHERE google_id = $1`
	var user domain.User
	var blockedUntil *time.Time
	err := r.db.QueryRowContext(ctx, query, googleId).Scan(
		&user.ID, &user.Name, &user.Email, &user.Phone, &user.Role, &user.IsBlocked, &blockedUntil,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("user")
		}
		return nil, err
	}
	if blockedUntil != nil {
		user.BlockedUntil = *blockedUntil
	}
	return &user, nil
}

func (r *UsersRepo) GetStatisticsForAdmin(ctx context.Context) (*FullStatistics, error) {
	thisMonthStart := time.Date(time.Now().Year(), time.Now().Month(), 1, 0, 0, 0, 0, time.Now().Location())

	query := `
		WITH 
		users_stats AS (
			SELECT
				COUNT(*) AS total_users,
				COUNT(*) FILTER (WHERE created_at >= $1) AS new_this_month,
				COUNT(*) FILTER (WHERE role = 'owner') AS total_owners
			FROM users
		),
		venues_stats AS (
			SELECT
				COUNT(*) AS total_venues,
				COUNT(*) FILTER (WHERE status = 'pending') AS pending,
				COUNT(*) FILTER (WHERE status = 'active') AS active,
				COUNT(*) FILTER (WHERE status = 'inactive') AS inactive,
				COUNT(*) FILTER (WHERE created_at >= $1) AS new_this_month
			FROM venues
		),
		bookings_stats AS (
			SELECT
				COUNT(*) AS total_bookings,
				COUNT(*) FILTER (WHERE created_at >= $1) AS this_month,
				COUNT(*) FILTER (WHERE status = 'cancelled' AND created_at >= $1) AS cancelled_this_month,
				COALESCE(SUM(total_price) FILTER (WHERE payment_status = 'paid' AND created_at >= $1), 0) AS revenue_this_month,
				COALESCE(SUM(total_price) FILTER (WHERE payment_status = 'paid'), 0) AS revenue_total
			FROM bookings
		),
		apps_stats AS (
			SELECT COUNT(*) FILTER (WHERE status = 'pending') AS pending
			FROM owner_applications
		)
		SELECT
			u.total_users, u.new_this_month, u.total_owners,
			v.total_venues, v.pending, v.active, v.inactive, v.new_this_month,
			b.total_bookings, b.this_month, b.cancelled_this_month,
			b.revenue_this_month, b.revenue_total,
			a.pending
		FROM users_stats u, venues_stats v, bookings_stats b, apps_stats a`

	var statistics FullStatistics
	err := r.db.QueryRowContext(ctx, query, thisMonthStart).Scan(
		&statistics.TotalUsers, &statistics.NewUsersThisMonth, &statistics.TotalOwners,
		&statistics.TotalVenues, &statistics.VenuesPending, &statistics.VenuesActive, &statistics.VenuesInactive, &statistics.NewVenuesThisMonth,
		&statistics.TotalBookings, &statistics.BookingsThisMonth, &statistics.CancelledThisMonth,
		&statistics.RevenueThisMonth, &statistics.RevenueTotal,
		&statistics.PendingApplications,
	)
	if err != nil {
		return nil, err
	}

	return &statistics, nil
}

func (r *UsersRepo) Create(ctx context.Context, user domain.User) error {
	query := `
    INSERT INTO users (id, name, email, password, phone, photo_id, google_id, role, created_at, updated_at)
    VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, NULLIF($7, ''), $8, $9, $10)`
	_, err := r.db.ExecContext(ctx, query,
		user.ID, user.Name, user.Email, user.Password,
		user.Phone, user.PhotoId, user.GoogleId,
		user.Role, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		if isUnique(err) {
			return domain.NewConflict("A user with this email is already registered, or try logging in.")
		}
		return err
	}
	return nil
}

func (r *UsersRepo) UpdateProfile(ctx context.Context, id uuid.UUID, input UserUpdateInput) error {
	set := []string{}
	args := []interface{}{id}
	argIdx := 2

	if input.Name != nil {
		set = append(set, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *input.Name)
		argIdx++
	}
	if input.Email != nil {
		set = append(set, fmt.Sprintf("email = $%d", argIdx))
		args = append(args, *input.Email)
		argIdx++
	}
	if input.Phone != nil {
		set = append(set, fmt.Sprintf("phone = $%d", argIdx))
		args = append(args, *input.Phone)
		argIdx++
	}

	if len(set) == 0 {
		return fmt.Errorf("no fields to update")
	}

	set = append(set, fmt.Sprintf("updated_at = $%d", argIdx))
	args = append(args, time.Now())

	query := fmt.Sprintf(
		"UPDATE users SET %s WHERE id = $1",
		strings.Join(set, ", "),
	)

	_, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	return nil
}

func (r *UsersRepo) LinkGoogleId(ctx context.Context, userId uuid.UUID, googleId string) error {
	query := `UPDATE users SET google_id = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, userId, googleId)
	if err != nil {
		return err
	}
	return nil
}

func (r *UsersRepo) UploadPhoto(ctx context.Context, id uuid.UUID, photoId uuid.UUID) error {
	query := `UPDATE users SET photo_id = $2, updated_at = $3 WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id, photoId, time.Now())
	if err != nil {
		return err
	}
	return nil
}

func (r *UsersRepo) DeletePhoto(ctx context.Context, user_id uuid.UUID) error {
	qeury := `UPDATE users SET photo_id = NULL, updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, qeury, user_id)
	return err
}

func (r *UsersRepo) ChangePassword(ctx context.Context, newPassword string, user_id uuid.UUID) error {
	query := `UPDATE users SET password = $2 WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, user_id, newPassword)
	if err != nil {
		return err
	}

	return nil
}

func isUnique(err error) bool {
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}
	return false
}
