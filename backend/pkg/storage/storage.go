package storage

import (
	"SGRS/internal/domain"
	"context"
	"io"

	"github.com/google/uuid"
)

type UploadInput struct {
	File        io.Reader
	FileName    string
	ObjectKey   string
	UploadedBy  uuid.UUID
	Size        int64
	FileType    domain.FileType
	ContentType string
}

type Provider interface {
	Upload(ctx context.Context, input UploadInput) (string, error)
	Delete(ctx context.Context, objectKey string) error
}
