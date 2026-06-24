package repository

import (
	"SGRS/internal/domain"
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type FilesRepo struct {
	db *sql.DB
}

func NewFileRepo(db *sql.DB) *FilesRepo {
	return &FilesRepo{
		db: db,
	}
}

func (r *FilesRepo) Create(ctx context.Context, file domain.File) (domain.File, error) {
	query := `INSERT INTO files (id, name, path, type, content_type, size, width, height, duration, uploaded_by, uploaded_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err := r.db.ExecContext(ctx, query, file.ID, file.Name, file.Path, file.Type, file.ContentType,
		file.Size, file.Width, file.Height, file.Duration, file.UploadedBy, file.UploadedAt)
	if err != nil {
		return domain.File{}, domain.NewInternal(err)
	}
	return file, nil
}

func (r *FilesRepo) GetById(ctx context.Context, id uuid.UUID) (*domain.File, error) {
	query := `SELECT id, name, path, type, content_type, size, width, height, duration, uploaded_by, uploaded_at
	FROM files WHERE id =$1`
	var file domain.File
	err := r.db.QueryRowContext(ctx, query, id).Scan(&file.ID, &file.Name, &file.Path, &file.Type,
		&file.ContentType, &file.Size, &file.Width, &file.Height, &file.Duration, &file.UploadedBy, &file.UploadedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.NewNotFound("file")
		}
		return nil, domain.NewInternal(err)
	}
	return &file, nil
}
func (r *FilesRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM files WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return domain.NewInternal(err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return domain.NewInternal(err)
	}
	if rowsAffected == 0 {
		return domain.NewNotFound("file")
	}
	return nil
}
