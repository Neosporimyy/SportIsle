package v1

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func (h *Handler) initTimeSlotsRoutes(router *mux.Router) {
	shedule := router.PathPrefix("/schedule").Subrouter()

	shedule.HandleFunc("/{venue_id}", h.GetScheduleByVenue).Methods("GET")

	protected := shedule.PathPrefix("").Subrouter()
	protected.Use(h.authMiddleware.Authenticate, h.authMiddleware.RequireOwner)
	protected.HandleFunc("/templates/{venue_id}", h.GetTemplatesByVenue).Methods("GET")
	protected.HandleFunc("/{venue_id}", h.CreateSchedule).Methods("POST")
}

func (h *Handler) GetScheduleByVenue(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	venueId, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	schedule, err := h.services.TimeSlots.GetScheduleByVenue(r.Context(), venueId)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"schedule": schedule,
	})
}

func (h *Handler) GetTemplatesByVenue(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	venueId, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}
	templates, err := h.services.TimeSlots.GetTemplatesByVenue(r.Context(), venueId)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"templates": templates,
	})
}

func (h *Handler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	ownerId, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	venueId, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	var body struct {
		Templates []domain.ScheduleTemplate `json:"templates"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input := repository.CreateScheduleInput{
		VenueId:   venueId,
		OwnerId:   ownerId,
		Templates: body.Templates,
	}

	if err := h.services.TimeSlots.CreateSchedule(r.Context(), input); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "schedule created successfully",
	})
}
