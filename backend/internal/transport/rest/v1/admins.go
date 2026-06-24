package v1

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func (h *Handler) initAdminRoutes(router *mux.Router) {
	admin := router.PathPrefix("/admin").Subrouter()
	admin.Use(h.authMiddleware.Authenticate, h.authMiddleware.RequireAdmin)

	applications := admin.PathPrefix("/applications").Subrouter()
	applications.HandleFunc("", h.GetApplications).Methods("GET")
	applications.HandleFunc("/cities", h.GetCitiesApplication).Methods("GET")
	applications.HandleFunc("/{id}/approval", h.ApproveApplication).Methods("POST")
	applications.HandleFunc("/{id}/rejection", h.RejectApplication).Methods("POST")

	venues := admin.PathPrefix("/venues").Subrouter()
	venues.HandleFunc("", h.GetVenues).Methods("GET")
	venues.HandleFunc("/{id}/approval", h.ApproveVenue).Methods("POST")
	venues.HandleFunc("/{id}/rejection", h.RejectVenue).Methods("POST")

	admin.HandleFunc("/statistics", h.GetStatistics).Methods("GET")
}

func (h *Handler) GetApplications(w http.ResponseWriter, r *http.Request) {
	filters := repository.ApplicationFilter{
		Page: 1,
	}

	if s := r.URL.Query().Get("status"); s != "" {
		status := domain.ApplicationStatus(s)
		filters.Status = &status
	}

	if c := r.URL.Query().Get("city"); c != "" {
		city := c
		filters.City = &city
	}

	if d := r.URL.Query().Get("sort_date_by"); d != "" {
		switch repository.SortDateBy(d) {
		case repository.SortByToday, repository.SortByWeek, repository.SortByMonth:
			filters.SortDateBy = repository.SortDateBy(d)
		default:
			h.respondError(w, http.StatusBadRequest, "invalid sort_date_by value, Allowed: today, week, month")
			return
		}
	}

	if p := r.URL.Query().Get("page"); p != "" {
		page, err := strconv.Atoi(p)
		if err == nil {
			filters.Page = page
		}
	}

	applications, total, err := h.services.Admins.GetApplications(r.Context(), filters)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"total":        total,
		"page":         filters.Page,
		"applications": applications,
	})
}

func (h *Handler) GetVenues(w http.ResponseWriter, r *http.Request) {
	filter := repository.VenueStatusFilter{
		Page: 1,
	}
	if s := r.URL.Query().Get("status"); s != "" {
		status := domain.VenueStatus(s)
		filter.Status = &status
	}
	if d := r.URL.Query().Get("sort_date_by"); d != "" {
		switch repository.SortDateBy(d) {
		case repository.SortByToday, repository.SortByWeek, repository.SortByMonth:
			filter.SortDateBy = repository.SortDateBy(d)
		default:
			h.respondError(w, http.StatusBadRequest, "invalid sort_date_by value, Allowed: today, week, month")
			return
		}
	}

	if p := r.URL.Query().Get("page"); p != "" {
		val, err := strconv.Atoi(p)
		if err == nil {
			filter.Page = val
		}
	}

	venues, total, err := h.services.Admins.GetVenues(r.Context(), filter)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"total":  total,
		"page":   filter.Page,
		"venues": venues,
	})
}

func (h *Handler) GetCitiesApplication(w http.ResponseWriter, r *http.Request) {
	cities, err := h.services.Admins.GetCitiesApplication(r.Context())
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"cities": cities,
	})
}

func (h *Handler) ApproveApplication(w http.ResponseWriter, r *http.Request) {
	role, ok := h.authMiddleware.GetUserRole(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if role != domain.RoleAdmin {
		h.respondError(w, http.StatusForbidden, "insufficient privileges")
		return
	}
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid application id")
		return
	}

	if err := h.services.Admins.ApproveApplication(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "application approved, owner account created",
	})
}

func (h *Handler) ApproveVenue(w http.ResponseWriter, r *http.Request) {
	role, ok := h.authMiddleware.GetUserRole(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if role != domain.RoleAdmin {
		h.respondError(w, http.StatusForbidden, "insufficient privileges")
		return
	}
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue id")
		return
	}

	if err := h.services.Admins.ApproveVenue(r.Context(), id); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "venue approved",
	})
}

func (h *Handler) RejectVenue(w http.ResponseWriter, r *http.Request) {
	role, ok := h.authMiddleware.GetUserRole(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if role != domain.RoleAdmin {
		h.respondError(w, http.StatusForbidden, "insufficient privileges")
		return
	}
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue id")
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.services.Admins.RejectVenue(r.Context(), id, body.Reason); err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "venue rejected",
	})
}

func (h *Handler) RejectApplication(w http.ResponseWriter, r *http.Request) {
	role, ok := h.authMiddleware.GetUserRole(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if role != domain.RoleAdmin {
		h.respondError(w, http.StatusForbidden, "insufficient privileges")
		return
	}
	vars := mux.Vars(r)
	id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid application id")
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.services.Admins.RejectApplication(r.Context(), id, body.Reason); err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "application rejected",
	})
}

func (h *Handler) GetStatistics(w http.ResponseWriter, r *http.Request) {
	role, ok := h.authMiddleware.GetUserRole(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if role != domain.RoleAdmin {
		h.respondError(w, http.StatusForbidden, "insufficient privileges")
		return
	}

	statistics, err := h.services.Admins.GetStatistics(r.Context())
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"statistics": statistics,
	})
}
