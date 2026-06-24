package v1

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

func (h *Handler) initFavoritesRoutes(router *mux.Router) {
	favorites := router.PathPrefix("/favorites").Subrouter()
	favorites.Use(h.authMiddleware.Authenticate)

	favorites.HandleFunc("", h.GetFavorites).Methods("GET")
	favorites.HandleFunc("/{venue_id}", h.AddToFavorites).Methods("POST")
	favorites.HandleFunc("/{favorite_id}", h.DeleteFavorite).Methods("DELETE")
}

func (h *Handler) GetFavorites(w http.ResponseWriter, r *http.Request) {
	userId, ok := h.authMiddleware.GetUserId(r.Context())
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

	favorites, total, err := h.services.Favorite.GetFavorites(r.Context(), userId, page)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"total":     total,
		"page":      page,
		"favorites": favorites,
	})
}

func (h *Handler) AddToFavorites(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	userId, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}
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

	if err = h.services.Favorite.AddToFavorites(r.Context(), userId, venue_id); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "Successfully added to favorites",
		"venue":   venue.Name,
	})
}

func (h *Handler) DeleteFavorite(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	favoriteId, err := uuid.Parse(vars["favorite_id"])
	if err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid favorite_id")
		return
	}

	if err := h.services.Favorite.DeleteFavorite(r.Context(), favoriteId); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "favorite deleted successfully",
	})
}
