package v1

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func (h *Handler) initBookingsRoutes(router *mux.Router) {
	booking := router.PathPrefix("/bookings").Subrouter()
	booking.Use(h.authMiddleware.Authenticate)

	booking.Handle("", http.HandlerFunc(h.GetMyBookings)).Methods("GET")
	booking.Handle("/activity", http.HandlerFunc(h.GetMyActivity)).Methods("GET")
	booking.Handle("/{owner_id}", h.authMiddleware.RequireOwner(http.HandlerFunc(h.GetBookingsByOwner))).Methods("GET")
	booking.Handle("/details/{booking_id}", h.authMiddleware.RequireOwner(http.HandlerFunc(h.GetDetailsBooking))).Methods("GET")
	booking.Handle("/{venue_id}", http.HandlerFunc(h.CreateBooking)).Methods("POST")
	booking.Handle("/{booking_id}", h.authMiddleware.RequireOwner(http.HandlerFunc(h.ConfirmBooking))).Methods("PATCH")
	booking.Handle("/{booking_id}/cancelation", http.HandlerFunc(h.CancelBooking)).Methods("POST")
	booking.Handle("/{booking_id}/cancelation/owner", h.authMiddleware.RequireOwner(http.HandlerFunc(h.CancelBooking))).Methods("POST")
}

func (h *Handler) GetMyBookings(w http.ResponseWriter, r *http.Request) {
	user_id, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	page := 1
	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			page = parsed
		}
	}

	bookings, total, err := h.services.Bookings.GetMyBookings(r.Context(), user_id, page)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"total":    total,
		"page":     page,
		"bookings": bookings,
	})
}

func (h *Handler) GetBookingsByOwner(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	ownerId, err := uuid.Parse(vars["owner_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid owner_id")
		return
	}

	filters := repository.BookingFilters{
		Page: 1,
	}

	if v := r.URL.Query().Get("venue_id"); v != "" {
		if venueID, err := uuid.Parse(v); err == nil {
			filters.VenueId = &venueID
		} else {
			h.respondError(w, http.StatusBadRequest, "invalid venue_id format")
			return
		}
	}
	if s := r.URL.Query().Get("status"); s != "" {
		status := domain.BookingStatus(s)
		filters.Status = &status
	}

	if d := r.URL.Query().Get("sort_date_by"); d != "" {
		switch repository.SortDateBy(d) {
		case repository.SortByToday, repository.SortByWeek, repository.SortByMonth:
			filters.SortDateBy = repository.SortDateBy(d)
		default:
			h.respondError(w, http.StatusBadRequest, "invalid sort_date_by value. Allowed: today, week, month")
			return
		}
	}

	if p := r.URL.Query().Get("page"); p != "" {
		val, err := strconv.Atoi(p)
		if err == nil {
			filters.Page = val
		}
	}

	bookings, total, err := h.services.Bookings.GetBookingsByOwner(r.Context(), ownerId, filters)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"total":    total,
		"page":     filters.Page,
		"bookings": bookings,
	})
}

func (h *Handler) GetDetailsBooking(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	booking_id, err := uuid.Parse(vars["booking_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid booking_id")
		return
	}

	booking, err := h.services.Bookings.GetDetailsBooking(r.Context(), booking_id)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"booking": booking,
	})
}

func (h *Handler) GetMyActivity(w http.ResponseWriter, r *http.Request) {
	user_id, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	all_bookings, bookingsForThisMonth, err := h.services.Bookings.GetMyActivity(r.Context(), user_id)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"all bookings":            all_bookings,
		"bookings for this month": bookingsForThisMonth,
	})
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	userId, ok := h.authMiddleware.GetUserId(r.Context())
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
		TimeSlotIDs          []uuid.UUID `json:"time_slot_ids"`
		PaymentMethod        string      `json:"payment_method"`
		NumberOfParticipants int         `json:"number_of_participants"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, _ := h.services.Users.GetById(r.Context(), userId)

	input := repository.CreateBookingInput{
		UserID:               userId,
		UserEmail:            user.Email,
		VenueID:              venueId,
		TimeSlotIDs:          body.TimeSlotIDs,
		PaymentMethod:        body.PaymentMethod,
		NumberOfParticipants: body.NumberOfParticipants,
	}

	booking, err := h.services.Bookings.CreateBooking(r.Context(), input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": fmt.Sprintf("Бронирование %s успешно оформлено!", booking.BookingNumber),
	})
}

func (h *Handler) ConfirmBooking(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bookingId, err := uuid.Parse(vars["booking_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid booking_id")
		return
	}

	if err = h.services.Bookings.ConfirmBooking(r.Context(), bookingId); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "booking confirmed successfully",
	})
}

func (h *Handler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	userId, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	vars := mux.Vars(r)
	bookingId, err := uuid.Parse(vars["booking_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid booking_id")
		return
	}

	var body struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.services.Bookings.CancelBooking(r.Context(), bookingId, userId, body.Reason); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "booking cancelled successfully",
	})
}
