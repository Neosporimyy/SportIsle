package repository

import (
	"SGRS/internal/domain"
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ApplicationRepo struct {
	db *sql.DB
}

func NewApplicationRepo(Db *sql.DB) *ApplicationRepo {
	return &ApplicationRepo{
		db: Db,
	}
}

func (r *ApplicationRepo) GetByEmail(ctx context.Context, email string) (*domain.OwnerApplication, error) {
	query := `SELECT id, name, phone, email FROM owner_applications
	WHERE email = $1`
	var application domain.OwnerApplication
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&application.Id,
		&application.Name,
		&application.Phone,
		&application.Email,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("application")
		}
		return nil, domain.NewInternal(err)
	}
	return &application, nil
}

func (r *ApplicationRepo) GetApplications(ctx context.Context, filters ApplicationFilter) ([]domain.OwnerApplication, int, error) {
	query := `SELECT id, name, venue_name, city, street, house_number, floor, email, phone, status, created_at`
	countQuery := `SELECT COUNT(*)`
	from := ` FROM owner_applications`

	conds := []string{}
	args := []interface{}{}
	argCounter := 1

	if filters.Status != nil {
		conds = append(conds, fmt.Sprintf("status = $%d", argCounter))
		args = append(args, *filters.Status)
		argCounter++
	}

	if filters.City != nil {
		conds = append(conds, fmt.Sprintf("city = $%d", argCounter))
		args = append(args, *filters.City)
		argCounter++
	}

	switch filters.SortDateBy {
	case SortByToday:
		conds = append(conds, "created_at >= CURRENT_DATE", "created_at < CURRENT_DATE + INTERVAL '1 day")

	case SortByWeek:
		conds = append(conds, "created_at >= NOW() - INTERVAL '7 days'")

	case SortByMonth:
		conds = append(conds, "created_at >= NOW() - INTERVAL '30 days'")

	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	countArgs := make([]interface{}, len(args))
	copy(countArgs, args)

	page := filters.Page
	if page < 1 {
		page = 1
	}
	const limit = 10
	offset := (page - 1) * limit

	pagination := fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argCounter, argCounter+1)
	args = append(args, limit, offset)

	fullQuery := query + from + where + pagination

	rows, err := r.db.QueryContext(ctx, fullQuery, args...)
	if err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	defer rows.Close()

	var applications []domain.OwnerApplication
	for rows.Next() {
		var ow domain.OwnerApplication
		if err := rows.Scan(&ow.Id, &ow.Name, &ow.VenueName, &ow.City, &ow.Street,
			&ow.HouseNumber, &ow.Floor, &ow.Email, &ow.Phone, &ow.Status, &ow.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan applications: %w", err)
		}
		applications = append(applications, ow)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, domain.NewInternal(err)
	}

	var total int
	if err := r.db.QueryRowContext(ctx, countQuery+from+where, countArgs...).Scan(&total); err != nil {
		return nil, 0, domain.NewInternal(err)
	}
	return applications, total, nil

}

func (r *ApplicationRepo) GetApplicationByID(ctx context.Context, id uuid.UUID) (*domain.OwnerApplication, error) {
	query := `SELECT id, name, phone, email, status FROM owner_applications
	WHERE id = $1`
	var application domain.OwnerApplication
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&application.Id,
		&application.Name,
		&application.Phone,
		&application.Email,
		&application.Status,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("application")
		}
		return nil, domain.NewInternal(err)
	}
	return &application, nil
}

func (r *ApplicationRepo) GetCities(ctx context.Context) ([]string, error) {
	query := `SELECT DISTINCT city FROM owner_applications`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, domain.NewInternal(err)
	}
	defer rows.Close()

	var cities []string
	for rows.Next() {
		var city string
		if err = rows.Scan(&city); err != nil {
			return nil, domain.NewInternal(err)
		}
		cities = append(cities, city)
	}
	if err = rows.Err(); err != nil {
		return nil, domain.NewInternal(err)
	}
	return cities, nil
}

func (r *ApplicationRepo) Create(ctx context.Context, appliction *domain.OwnerApplication) error {
	query := `INSERT INTO owner_applications (id, name, venue_name, city,street, house_number,
	floor, phone, email, status, created_at, updated_at) VALUES
	($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`
	_, err := r.db.ExecContext(ctx, query, appliction.Id, appliction.Name, appliction.VenueName,
		appliction.City, appliction.Street, appliction.HouseNumber, appliction.Floor,
		appliction.Phone, appliction.Email, appliction.Status, appliction.CreatedAt, appliction.UpdatedAt)
	if err != nil {
		if isUnique(err) {
			return domain.NewConflict("application with this email already exists")
		}
		return domain.NewInternal(err)
	}
	return nil
}

func (r *ApplicationRepo) ApproveApplication(ctx context.Context, id uuid.UUID, owner domain.User) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.NewInternal(err)
	}
	defer tx.Rollback()

	_, err = tx.ExecContext(ctx,
		`UPDATE owner_applications SET status = 'approved' WHERE id = $1`, id)
	if err != nil {
		return domain.NewInternal(err)
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO users (id, name, email, phone, password, role, created_at) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		owner.ID, owner.Name, owner.Email, owner.Phone,
		owner.Password, owner.Role, owner.CreatedAt,
	)
	if err != nil {
		if isUnique(err) {
			return domain.NewConflict("user with this email already exists")
		}
		return domain.NewInternal(err)
	}

	return tx.Commit()
}

func (r *ApplicationRepo) RejectApplication(ctx context.Context, id uuid.UUID, reason string) error {
	query := `UPDATE owner_applications SET status = 'rejected', reason = $1, cancel_at = $2 WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, reason, time.Now(), id)
	if err != nil {
		return domain.NewInternal(err)
	}
	return nil
}
