package v1

import (
	"SGRS/internal/domain"
	"SGRS/internal/service"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func (h *Handler) initReviewRoutes(router *mux.Router) {
	reviews := router.PathPrefix("/reviews").Subrouter()
	reviews.HandleFunc("/{venue_id}", h.GetReviews).Methods("GET")

	protected := reviews.PathPrefix("").Subrouter()
	protected.Use(h.authMiddleware.Authenticate)
	protected.HandleFunc("/{booking_id}", h.AddReview).Methods("POST")
	protected.Handle("/{id}/owner", h.authMiddleware.RequireOwner(http.HandlerFunc(h.ReplyReview))).Methods("PATCH")
	protected.Handle("/{id}/admin", h.authMiddleware.RequireAdmin(http.HandlerFunc(h.ReplyReview))).Methods("PATCH")
	protected.Handle("/{id}/owner", h.authMiddleware.RequireOwner(http.HandlerFunc(h.DeleteReview))).Methods("DELETE")
	protected.Handle("/{id}/admin", h.authMiddleware.RequireAdmin(http.HandlerFunc(h.DeleteReview))).Methods("DELETE")
}

func (h *Handler) GetReviews(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	venue_id, err := uuid.Parse(vars["venue_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid venue_id")
		return
	}

	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			page = parsed
		}
	}

	reviews, total, err := h.services.Review.GetReviews(r.Context(), venue_id, page)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"total":   total,
		"page":    page,
		"reviews": reviews,
	})
}

func (h *Handler) AddReview(w http.ResponseWriter, r *http.Request) {
	user_id, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	vars := mux.Vars(r)
	booking_id, err := uuid.Parse(vars["booking_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid booking_id")
		return
	}

	var input service.ReviewInput
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	if err = h.services.Review.AddReview(r.Context(), user_id, booking_id, input); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]string{
		"message": "review added successfully",
	})
}

func (h *Handler) ReplyReview(w http.ResponseWriter, r *http.Request) {
	role, ok := h.authMiddleware.GetUserRole(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if role == domain.RoleClient {
		h.respondError(w, http.StatusForbidden, "insufficient privileges")
		return
	}
	vars := mux.Vars(r)
	review_id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid review id")
		return
	}

	var body struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.services.Review.ReplyReview(r.Context(), review_id, body.Response); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "reply to comment added successfully",
	})
}

func (h *Handler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	user_role, ok := h.authMiddleware.GetUserRole(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if user_role == domain.RoleClient {
		h.respondError(w, http.StatusForbidden, "insufficient privileges")
		return
	}

	vars := mux.Vars(r)
	review_id, err := uuid.Parse(vars["id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid review_id")
		return
	}

	if err := h.services.Review.DeleteReview(r.Context(), review_id); err != nil {
		h.respondWithError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
