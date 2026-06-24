package v1

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

func (h *Handler) initUsersRoutes(router *mux.Router) {
	user := router.PathPrefix("/users").Subrouter()
	user.Use(h.authMiddleware.Authenticate)

	user.HandleFunc("/profile", h.GetProfile).Methods("GET")
	user.HandleFunc("/profile", h.UpdateProfile).Methods("PATCH")
	user.HandleFunc("/photo", h.UploadPhoto).Methods("POST")
	user.HandleFunc("/photo", h.DeletePhoto).Methods("DELETE")
	user.HandleFunc("/password", h.ChangePassword).Methods("POST")
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.services.Users.GetProfile(r.Context(), userID)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, user)
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input repository.UserUpdateInput
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		h.respondError(w, http.StatusBadRequest, "Bad request")
		return
	}
	if input.Email != nil {
		if !isValidEmail(*input.Email) {
			h.respondWithError(w, domain.NewValidation("email is not correct"))
			return
		}
	}
	if input.Phone != nil {
		if !isValidPhone(*input.Phone) {
			h.respondWithError(w, domain.NewValidation("incorrect phone number"))
			return
		}
	}

	if err := h.services.Users.UpdateProfile(r.Context(), userID, input); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "profile updated successfully",
	})
}

func (h *Handler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 11<<20)

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		h.respondError(w, http.StatusBadRequest, "file too large or invalid form")
		return
	}

	headers, ok := r.MultipartForm.File["photo"]
	if !ok || len(headers) == 0 {
		h.respondError(w, http.StatusBadRequest, "photo field is required")
		return
	}

	if err := h.services.Users.UploadPhoto(r.Context(), userID, headers[0]); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "photo uploaded successfully",
	})
}

func (h *Handler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	userId, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := h.services.Users.DeletePhoto(r.Context(), userId); err != nil {
		h.respondWithError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user_id, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondJSON(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var body struct {
		NewPassword string `json:"new_password"`
		OldPassword string `json:"old_password"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid password")
		return
	}

	err := h.services.Users.ChangePassword(r.Context(), body.OldPassword, body.NewPassword, user_id)
	if err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, "Successfuly change password")

}
