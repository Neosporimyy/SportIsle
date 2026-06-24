package domain

import (
	"time"

	"github.com/google/uuid"
)

type File struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Path        string    `json:"path"`
	Type        FileType  `json:"type"`
	ContentType string    `json:"content_type"`
	Size        float64   `json:"size"`
	Width       int       `json:"width"`
	Height      int       `json:"height"`
	Duration    *float64  `json:"duration,omitempty"`
	UploadedBy  uuid.UUID `json:"uploadedBy"`
	UploadedAt  time.Time `json:"uploadedAt"`
}

type FileType string

const (
	Photo FileType = "photo"
	Video FileType = "video"
	Other FileType = "other"
)
