package v1

import (
	"SGRS/internal/domain"
	"SGRS/internal/middleware"
	"SGRS/internal/service"
	"SGRS/pkg/auth"
	"SGRS/pkg/logger"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gorilla/mux"
)

type Handler struct {
	services       *service.Services
	authMiddleware middleware.AuthMiddleware
	manager        auth.Manager
	validator      *validator.Validate
}

func NewHandler(services *service.Services, authMiddleware middleware.AuthMiddleware, manager auth.Manager) *Handler {
	return &Handler{
		services:       services,
		authMiddleware: authMiddleware,
		manager:        manager,
		validator:      validator.New(),
	}
}

func (h *Handler) Init(router *mux.Router) {
	v1 := router.PathPrefix("/v1").Subrouter()
	h.initAuthsRoutes(v1)
	h.initUsersRoutes(v1)
	h.initVenuesRoutes(v1)
	h.initTimeSlotsRoutes(v1)
	h.initBookingsRoutes(v1)
	h.initFavoritesRoutes(v1)
	h.initAdminRoutes(v1)
	h.initReviewRoutes(v1)
}

func (h *Handler) respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) respondError(w http.ResponseWriter, status int, msg string) {
	h.respondJSON(w, status, map[string]string{"error": msg})
}

func (h *Handler) respondWithError(w http.ResponseWriter, err error) {
	var appErr *domain.AppError
	if !errors.As(err, &appErr) {
		logger.Errorf("unhandled error: %v", err)
		appErr = domain.NewInternal(err)
	}

	if appErr.Err != nil {
		logger.Errorf("|Time: %v |Internal: %v", time.Now().Format("15:04:05 02-01-2006"), appErr.Err)
	}

	status := codeToHTTPStatus(appErr.Code)
	h.respondJSON(w, status, map[string]string{"error": appErr.Message})
}

func codeToHTTPStatus(code domain.ErrorCode) int {
	switch code {
	case domain.ErrCodeNotFound:
		return http.StatusNotFound
	case domain.ErrCodeConflict:
		return http.StatusConflict
	case domain.ErrCodeValidation:
		return http.StatusUnprocessableEntity
	case domain.ErrCodeUnauthorized:
		return http.StatusUnauthorized
	case domain.ErrCodeForbidden:
		return http.StatusForbidden
	case domain.ErrCodeTooMany:
		return http.StatusTooManyRequests
	case domain.ErrCodeBadRequest:
		return http.StatusBadRequest
	case domain.ErrCodeExpired:
		return http.StatusUnprocessableEntity
	case domain.ErrCodeUnavailable:
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}
