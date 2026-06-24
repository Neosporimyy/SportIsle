package v1

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func (h *Handler) initVenuesRoutes(router *mux.Router) {
	venue := router.PathPrefix("/venues").Subrouter()

	venue.HandleFunc("/cities", h.GetCitiesOfActiveVenues).Methods("GET")
	venue.HandleFunc("/filters", h.GetVenuesWithFilters).Methods("GET")
	venue.HandleFunc("/details/{venue_id}", h.GetAllDetailsVenue).Methods("GET")

	protected := venue.PathPrefix("").Subrouter()
	protected.Use(h.authMiddleware.Authenticate, h.authMiddleware.RequireOwner)

	protected.HandleFunc("/mine", h.GetMyVenues).Methods("GET")
	protected.HandleFunc("/{venue_id}/statistics", h.GetVenueStatistics).Methods("GET")
	protected.HandleFunc("", h.CreateVenue).Methods("POST")
	protected.HandleFunc("/{id}", h.UpdateVenue).Methods("PATCH")
	protected.HandleFunc("/{id}", h.DeleteVenue).Methods("DELETE")
	protected.HandleFunc("/{venue_id}/status", h.UpdateStatusPlatform).Methods("PATCH")
	protected.HandleFunc("/{venue_id}/images", h.UploadVenueImages).Methods("POST")
	protected.HandleFunc("/{venue_id}/images", h.DeleteVenueImages).Methods("DELETE")
}

func (h *Handler) GetVenuesWithFilters(w http.ResponseWriter, r *http.Request) {
	filters := repository.VenueFilters{}

	city := r.URL.Query().Get("city")
	filters.City = city

	if sportTypes := r.URL.Query()["sport_types"]; len(sportTypes) > 0 {
		for _, st := range sportTypes {
			filters.SportType = append(filters.SportType, domain.SportType(st))
		}
	}

	if v := r.URL.Query().Get("min_price"); v != "" {
		val, err := strconv.Atoi(v)
		if err == nil {
			filters.MinPrice = &val
		}
	}

	if v := r.URL.Query().Get("max_price"); v != "" {
		val, err := strconv.Atoi(v)
		if err == nil {
			filters.MaxPrice = &val
		}
	}

	if v := r.URL.Query().Get("is_indoor"); v != "" {
		val, err := strconv.ParseBool(v)
		if err == nil {
			filters.IsIndoor = &val
		}
	}

	if v := r.URL.Query().Get("rating_min"); v != "" {
		val, err := strconv.ParseFloat(v, 64)
		if err == nil {
			filters.RatingMin = &val
		}
	}

	if v := r.URL.Query().Get("surface"); v != "" {
		val := domain.Surface(v)
		filters.Surface = &val
	}

	if facilityParams := r.URL.Query()["facilities"]; len(facilityParams) > 0 {
		f := domain.Facilities{}
		for _, param := range facilityParams {
			switch param {
			case "parking":
				f.Parking = true
			case "cloakroom":
				f.CloakRoom = true
			case "stands":
				f.Stands = true
			case "shower":
				f.Shower = true
			case "lighting":
				f.Lighting = true
			case "inventory":
				f.Inventory = true
			}
		}
		filters.Facilities = []domain.Facilities{f}
	}

	if v := r.URL.Query().Get("sort_by"); v != "" {
		filters.SortBy = repository.SortBy(v)
	}

	if v := r.URL.Query().Get("page"); v != "" {
		val, err := strconv.Atoi(v)
		if err == nil {
			filters.Page = val
		}
	}

	venues, total, err := h.services.Venues.GetVenuesWithFilters(r.Context(), filters)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"total":  total,
		"page":   filters.Page,
		"venues": venues,
	})
}

func (h *Handler) GetAllDetailsVenue(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	venue_id, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	venue, err := h.services.Venues.GetAllDetailsVenue(r.Context(), venue_id)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"venue": venue,
	})
}

func (h *Handler) GetMyVenues(w http.ResponseWriter, r *http.Request) {
	owner_id, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	venues, err := h.services.Venues.GetMyVenues(r.Context(), owner_id)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"venues": venues,
	})
}

func (h *Handler) GetVenueStatistics(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	venueId, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	stats, err := h.services.Bookings.GetStatistics(r.Context(), venueId)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"statistics": stats,
	})
}

func (h *Handler) GetCitiesOfActiveVenues(w http.ResponseWriter, r *http.Request) {
	cities, err := h.services.Venues.GetCitiesOfActiveVenues(r.Context())
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"cities": cities,
	})
}

func (h *Handler) CreateVenue(w http.ResponseWriter, r *http.Request) {
	owner_id, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	role, ok := h.authMiddleware.GetUserRole(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	owner, err := h.services.Users.GetById(r.Context(), owner_id)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	if owner.Role != role {
		h.respondError(w, http.StatusForbidden, "insufficient privileges")
		return
	}

	if err := r.ParseMultipartForm(150 << 20); err != nil {
		h.respondError(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	venueDataStr := r.FormValue("venue")
	if venueDataStr == "" {
		h.respondError(w, http.StatusBadRequest, "venue data is required")
		return
	}
	var input service.VenueInput
	if err := json.Unmarshal([]byte(venueDataStr), &input); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue data")
		return
	}

	if err := h.validator.Struct(input); err != nil {
		h.respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	_, coverHeader, err := r.FormFile("cover_image")
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "cover_image is required")
		return
	}

	input.CoverImage, err = h.services.Files.UploadPhoto(r.Context(), coverHeader, owner_id, true)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	if imageHeaders := r.MultipartForm.File["images"]; len(imageHeaders) > 0 {
		input.Images, err = h.services.Files.UploadPhotos(r.Context(), imageHeaders, owner_id)
		if err != nil {
			h.respondWithError(w, err)
			return
		}
	}

	if _, videoHeader, err := r.FormFile("video"); err == nil {
		video, err := h.services.Files.UploadVideo(r.Context(), videoHeader, owner_id)
		if err != nil {
			h.respondWithError(w, err)
			return
		}
		input.Video = &video
	}
	input.Id = uuid.New()
	input.OwnerId = owner_id

	if err := h.services.Venues.CreateVenue(r.Context(), input); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]interface{}{
		"venue_id": input.Id,
		"message":  "The venue has been successfully added for review",
	})
}

func (h *Handler) UpdateVenue(w http.ResponseWriter, r *http.Request) {
	ownerId, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	venueID, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	if err := r.ParseMultipartForm(150 << 20); err != nil {
		h.respondError(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	venueDataStr := r.FormValue("venue")
	if venueDataStr == "" {
		h.respondError(w, http.StatusBadRequest, "venue data is required")
		return
	}

	var input repository.VenueUpdateInput
	if err := json.Unmarshal([]byte(venueDataStr), &input); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue data")
		return
	}

	if _, coverHeader, err := r.FormFile("cover_image"); err == nil {
		uploaded, err := h.services.Files.UploadPhoto(r.Context(), coverHeader, ownerId, true)
		if err != nil {
			h.respondWithError(w, err)
			return
		}
		input.CoverImage = &uploaded
		input.CoverImageId = &uploaded.ID
	}

	if _, videoHeader, err := r.FormFile("video"); err == nil {
		uploaded, err := h.services.Files.UploadVideo(r.Context(), videoHeader, ownerId)
		if err != nil {
			h.respondWithError(w, err)
			return
		}
		input.Video = &uploaded
		input.VideoId = &uploaded.ID
	}

	if err := h.services.Venues.UpdateVenue(r.Context(), input, venueID); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "venue updated successfully",
	})
}

func (h *Handler) DeleteVenue(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	venueId, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	if err := h.services.Venues.DeleteVenue(r.Context(), venueId); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "venue deleted successfully",
	})
}

func (h *Handler) UpdateStatusPlatform(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	venueId, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	if err := h.services.Venues.UpdateStatusVenue(r.Context(), venueId); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "venue status updated successfully",
	})
}

func (h *Handler) UploadVenueImages(w http.ResponseWriter, r *http.Request) {
	ownerId, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	venueId, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	if err := r.ParseMultipartForm(50 << 20); err != nil {
		h.respondError(w, http.StatusBadRequest, "failed to parse form")
		return
	}

	imageHeaders := r.MultipartForm.File["images"]
	if len(imageHeaders) == 0 {
		h.respondError(w, http.StatusBadRequest, "no images provided")
		return
	}

	if err := h.services.Venues.UploadVenueImages(r.Context(), venueId, ownerId, imageHeaders); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "images added successfully",
	})
}

func (h *Handler) DeleteVenueImages(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	venueId, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	var body struct {
		FileIds []uuid.UUID `json:"file_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.FileIds) == 0 {
		h.respondError(w, http.StatusBadRequest, "file_ids are required")
		return
	}

	if err := h.services.Venues.DeleteVenueImages(r.Context(), venueId, body.FileIds); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "images deleted successfully",
	})
}
