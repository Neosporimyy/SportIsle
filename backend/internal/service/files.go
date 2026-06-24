package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/pkg/storage"
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/abema/go-mp4"
	"github.com/google/uuid"
)

const maxPhotoFile = 10 * 1024 * 1024
const maxVideoSize = 150 * 1024 * 1024
const minWidth = 854
const minHeight = 480

type FilesService struct {
	filesrepo repository.Files
	storage   storage.Provider
}

func NewFilesService(filesrepo repository.Files, storage storage.Provider) *FilesService {
	return &FilesService{
		filesrepo: filesrepo,
		storage:   storage,
	}
}

func (s *FilesService) UploadPhoto(ctx context.Context, fileHeader *multipart.FileHeader, uploadedBy uuid.UUID, checkResolution bool) (domain.File, error) {
	ext := strings.ToLower(path.Ext(fileHeader.Filename))
	allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true}
	if !allowed[ext] {
		return domain.File{}, domain.NewValidation("только .jpg, .jpeg, .png разрешены")
	}
	if fileHeader.Size > int64(maxPhotoFile) {
		return domain.File{}, domain.NewValidation("файл слишком большой (макс. 10 МБ)")
	}

	f, err := fileHeader.Open()
	if err != nil {
		return domain.File{}, domain.NewInternal(err)
	}
	defer f.Close()

	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" {
		switch ext {
		case ".jpg", ".jpeg":
			contentType = "image/jpeg"
		case ".png":
			contentType = "image/png"
		}
	}

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, f); err != nil {
		return domain.File{}, domain.NewInternal(err)
	}

	imgCfg, _, err := image.DecodeConfig(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return domain.File{}, domain.NewInternal(err)
	}
	if checkResolution && (imgCfg.Width < minWidth || imgCfg.Height < minHeight) {
		return domain.File{}, domain.NewValidation("слишком маленькое разрешение файла")
	}

	objectKey := generateObjectKey(uploadedBy, domain.Photo, fileHeader.Filename)

	publicURL, err := s.storage.Upload(ctx, storage.UploadInput{
		File:        bytes.NewReader(buf.Bytes()),
		FileName:    fileHeader.Filename,
		ObjectKey:   objectKey,
		UploadedBy:  uploadedBy,
		Size:        fileHeader.Size,
		FileType:    domain.Photo,
		ContentType: contentType,
	})
	if err != nil {
		return domain.File{}, domain.NewInternal(err)
	}

	file := domain.File{
		ID:          uuid.New(),
		Name:        fileHeader.Filename,
		Path:        publicURL,
		Type:        domain.Photo,
		ContentType: contentType,
		Size:        float64(fileHeader.Size),
		Width:       imgCfg.Width,
		Height:      imgCfg.Height,
		UploadedBy:  uploadedBy,
		UploadedAt:  time.Now(),
	}
	saved, err := s.filesrepo.Create(ctx, file)
	if err != nil {
		_ = s.storage.Delete(ctx, objectKey)
		return domain.File{}, domain.PassThrough(err)
	}
	return saved, nil
}

func (s *FilesService) UploadVideo(ctx context.Context, fileHeader *multipart.FileHeader, uploadedBy uuid.UUID) (domain.File, error) {
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if ext != ".mp4" {
		return domain.File{}, domain.NewValidation("разрешены только файлы (.mp4)")
	}
	if fileHeader.Size > maxVideoSize {
		return domain.File{}, domain.NewValidation("файл слишком большой (максимум 150 МБ)")
	}

	f, err := fileHeader.Open()
	if err != nil {
		return domain.File{}, domain.NewInternal(err)
	}
	defer f.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, f); err != nil {
		return domain.File{}, domain.NewInternal(err)
	}

	info, err := mp4.Probe(bytes.NewReader(buf.Bytes()))
	if err != nil {
		return domain.File{}, domain.NewInternal(err)
	}

	durationSec := float64(info.Duration) / float64(info.Timescale)
	if durationSec > 60 {
		return domain.File{}, domain.NewValidation("видео не должно превышать 1 минуту")
	}

	var width, height int
	for _, track := range info.Tracks {
		if track.AVC != nil {
			width = int(track.AVC.Width)
			height = int(track.AVC.Height)
			break
		}
	}
	if width < minWidth || height < minHeight {
		return domain.File{}, domain.NewValidation("слишком маленькое разрешение видео")
	}

	contentType := fileHeader.Header.Get("Content-Type")
	if contentType == "" || !strings.Contains(contentType, "mp4") {
		contentType = "application/mp4"
	}

	objectKey := generateObjectKey(uploadedBy, domain.Video, fileHeader.Filename)

	publicURL, err := s.storage.Upload(ctx, storage.UploadInput{
		File:        bytes.NewReader(buf.Bytes()),
		FileName:    fileHeader.Filename,
		ObjectKey:   objectKey,
		UploadedBy:  uploadedBy,
		Size:        fileHeader.Size,
		FileType:    domain.Video,
		ContentType: contentType,
	})
	if err != nil {
		return domain.File{}, domain.NewInternal(err)
	}

	fileRecord := domain.File{
		ID:          uuid.New(),
		Name:        fileHeader.Filename,
		Path:        publicURL,
		Type:        domain.Video,
		ContentType: contentType,
		Size:        float64(fileHeader.Size),
		Width:       width,
		Height:      height,
		Duration:    &durationSec,
		UploadedBy:  uploadedBy,
		UploadedAt:  time.Now(),
	}

	saved, err := s.filesrepo.Create(ctx, fileRecord)
	if err != nil {
		_ = s.storage.Delete(ctx, objectKey)
		return domain.File{}, domain.PassThrough(err)
	}
	return saved, nil
}

func (s *FilesService) UploadPhotos(ctx context.Context, fileHeaders []*multipart.FileHeader, uploadedBy uuid.UUID) ([]domain.File, error) {
	if len(fileHeaders) == 0 {
		return nil, nil
	}

	allowedExt := map[string]bool{".jpg": true, ".jpeg": true, ".png": true}

	var results []domain.File
	var errMsgs []string

	for _, header := range fileHeaders {
		ext := strings.ToLower(filepath.Ext(header.Filename))
		if !allowedExt[ext] {
			errMsgs = append(errMsgs, fmt.Sprintf("файл %s: недопустимое расширение", header.Filename))
			continue
		}
		if header.Size > maxPhotoFile {
			errMsgs = append(errMsgs, fmt.Sprintf("файл %s: слишком большой (>10 МБ)", header.Filename))
			continue
		}

		f, err := header.Open()
		if err != nil {
			errMsgs = append(errMsgs, fmt.Sprintf("не удалось открыть %s", header.Filename))
			continue
		}

		contentType := header.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "image/jpeg"
		}

		var buf bytes.Buffer
		if _, err := io.Copy(&buf, f); err != nil {
			f.Close()
			errMsgs = append(errMsgs, fmt.Sprintf("не удалось прочитать %s", header.Filename))
			continue
		}

		imgCfg, _, err := image.DecodeConfig(bytes.NewReader(buf.Bytes()))
		if err != nil {
			f.Close()
			errMsgs = append(errMsgs, fmt.Sprintf("не удалось декодировать %s", header.Filename))
			continue
		}
		if imgCfg.Width < minWidth || imgCfg.Height < minHeight {
			f.Close()
			errMsgs = append(errMsgs, fmt.Sprintf("файл %s: слишком маленькое разрешение", header.Filename))
			continue
		}

		objectKey := generateObjectKey(uploadedBy, domain.Photo, header.Filename)
		publicURL, err := s.storage.Upload(ctx, storage.UploadInput{
			File:        bytes.NewReader(buf.Bytes()),
			FileName:    header.Filename,
			ObjectKey:   objectKey,
			UploadedBy:  uploadedBy,
			Size:        header.Size,
			FileType:    domain.Photo,
			ContentType: contentType,
		})
		f.Close()
		if err != nil {
			errMsgs = append(errMsgs, fmt.Sprintf("ошибка загрузки %s", header.Filename))
			continue
		}

		fileRecord := domain.File{
			ID:          uuid.New(),
			Name:        header.Filename,
			Path:        publicURL,
			Type:        domain.Photo,
			ContentType: contentType,
			Size:        float64(header.Size),
			Width:       imgCfg.Width,
			Height:      imgCfg.Height,
			UploadedBy:  uploadedBy,
			UploadedAt:  time.Now(),
		}
		saved, err := s.filesrepo.Create(ctx, fileRecord)
		if err != nil {
			_ = s.storage.Delete(ctx, objectKey)
			errMsgs = append(errMsgs, fmt.Sprintf("не удалось сохранить %s в БД", header.Filename))
			continue
		}
		results = append(results, saved)
	}

	if len(errMsgs) > 0 {
		msg := fmt.Sprintf("загружено %d из %d: %v", len(results), len(fileHeaders), errMsgs)
		if len(results) == 0 {
			return nil, domain.NewValidation(msg)
		}
		return results, domain.NewValidation(msg)
	}
	return results, nil
}

func (s *FilesService) DeleteFile(ctx context.Context, id uuid.UUID) error {
	file, err := s.filesrepo.GetById(ctx, id)
	if err != nil {
		return domain.PassThrough(err)
	}

	objectKey := extractObjectKey(file.Path)
	if objectKey != "" {
		_ = s.storage.Delete(ctx, objectKey)
	}

	if err := s.filesrepo.Delete(ctx, id); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}

func extractObjectKey(url string) string {
	parts := strings.SplitN(url, "/", 4)
	if len(parts) < 4 {
		return ""
	}
	return parts[3]
}

func generateObjectKey(uploadedBy uuid.UUID, fileType domain.FileType, originalName string) string {
	ext := filepath.Ext(originalName)
	if ext == "" {
		ext = ".jpg"
	}
	shortUUID := uuid.New().String()[:12]
	shortUser := strings.ReplaceAll(uploadedBy.String(), "-", "")[:10]
	return fmt.Sprintf("%s/%s/%s%s", fileType, shortUser, shortUUID, ext)
}
