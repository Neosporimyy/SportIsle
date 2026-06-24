package v1

import (
	"SGRS/internal/domain"
	"SGRS/internal/service"
	"encoding/json"
	"mime/multipart"
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

func (h *Handler) initAuthsRoutes(router *mux.Router) {
	auth := router.PathPrefix("/auths").Subrouter()

	auth.HandleFunc("/registration", h.UserRegister).Methods("POST")
	auth.HandleFunc("/application", h.OwnerRegister).Methods("POST")
	auth.HandleFunc("/login", h.Login).Methods("POST")
	auth.HandleFunc("/oauth/google", h.GoogleLogin).Methods("GET")
	auth.HandleFunc("/oauth/google/callback", h.GoogleCallback).Methods("GET")
	auth.HandleFunc("/refresh", h.Refresh).Methods("POST")
	auth.HandleFunc("/password-recovery", h.ForgotPassword).Methods("POST")
	auth.HandleFunc("/registeration-code", h.SendRegisterCode).Methods("POST")
	auth.HandleFunc("/verification", h.VerifyCode).Methods("POST")
	auth.HandleFunc("/password-reset", h.ResetPassword).Methods("POST")
	auth.Handle("/sessions", h.authMiddleware.Authenticate(http.HandlerFunc(h.GetActiveSessions))).Methods("GET")
	auth.Handle("/sessions/{session_id}", h.authMiddleware.Authenticate(http.HandlerFunc(h.TerminateSession))).Methods("DELETE")
	auth.Handle("/logout", h.authMiddleware.Authenticate(http.HandlerFunc(h.Logout))).Methods("POST")
}

func (h *Handler) UserRegister(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid multipart form")
		return
	}

	name := r.FormValue("name")
	email := r.FormValue("email")
	password := r.FormValue("password")
	phone := r.FormValue("phone")
	verifyCode := r.FormValue("verify_code")

	if name == "" || email == "" || phone == "" || password == "" {
		h.respondWithError(w, domain.NewValidation("not all required fields are filled in"))
		return
	}

	if !isValidEmail(email) {
		h.respondWithError(w, domain.NewValidation("email is not correct"))
		return
	}
	if !isValidPhone(phone) {
		h.respondWithError(w, domain.NewValidation("incorrect phone number"))
		return
	}

	passvalidate, err := h.isValidPassword(password)
	if !passvalidate {
		h.respondWithError(w, err)
		return
	}

	var fileHeader *multipart.FileHeader
	_, fh, err := r.FormFile("photo")
	if err == nil {
		fileHeader = fh
	}

	input := service.UserRegisterInput{
		Name:       name,
		Email:      email,
		Phone:      phone,
		Password:   password,
		VerifyCode: verifyCode,
	}

	if err := h.services.Auths.UserRegister(r.Context(), input, fileHeader); err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]string{
		"message": "user registered successfully",
	})
}

func (h *Handler) OwnerRegister(w http.ResponseWriter, r *http.Request) {

	var input service.OwnerApplicationInput
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if input.Name == "" || input.VenueName == "" || input.City == "" || input.Street == "" || input.HouseNumber == "" || input.Email == "" || input.Phone == "" {
		h.respondWithError(w, domain.NewValidation("not all required fields are filled in"))
		return
	}

	if !isValidEmail(input.Email) {
		h.respondWithError(w, domain.NewValidation("email is not correct"))
		return
	}

	if !isValidPhone(input.Phone) {
		h.respondWithError(w, domain.NewValidation("incorrect phone number"))
		return
	}

	err := h.services.Auths.OwnerRegister(r.Context(), input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]string{
		"message": "Application submitted successfully and is under review",
	})
}

func (h *Handler) SendRegisterCode(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Email == "" {
		h.respondError(w, http.StatusBadRequest, "email is required")
		return
	}
	if err := h.services.Auths.SendRegisterCode(r.Context(), body.Email); err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{"message": "code sent"})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input service.LoginInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.respondError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	input.UserAgent = r.Header.Get("User-Agent")
	input.IpAddress = getClientIP(r)

	if input.Email == "" || input.Password == "" {
		h.respondWithError(w, domain.NewValidation("not all required fields are filled in"))
		return
	}

	if !isValidEmail(input.Email) {
		h.respondWithError(w, domain.NewUnauthorized("Invalid credentials"))
		return
	}

	passvalidate, _ := h.isValidPassword(input.Password)
	if !passvalidate {
		h.respondWithError(w, domain.NewUnauthorized("Invalid credentials"))
		return
	}

	tokens, err := h.services.Auths.Login(r.Context(), input)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    tokens.RefreshToken,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		MaxAge:   30 * 24 * 60 * 60,
	})
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"access_token": tokens.AccessToken,
		"expires_in":   3600,
		"token_type":   "Bearer",
	})

}

func (h *Handler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	url, err := h.services.Auths.GoogleAuthURL(r.Context())
	if err != nil {
		h.respondError(w, http.StatusInternalServerError, "failed to generate auth url")
		return
	}
	http.Redirect(w, r, url, http.StatusFound)
}

func (h *Handler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	state := r.URL.Query().Get("state")

	if code == "" || state == "" {
		http.Redirect(w, r, "http://localhost:3000/public/auth?error=missing_params", http.StatusFound)
		return
	}

	tokens, err := h.services.Auths.GoogleCallback(
		r.Context(), code, state,
		r.Header.Get("User-Agent"),
		getClientIP(r),
	)
	if err != nil {
		http.Redirect(w, r, "http://localhost:3000/public/auth?error=oauth_failed", http.StatusFound)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    tokens.RefreshToken,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		MaxAge:   30 * 24 * 60 * 60,
	})

	http.Redirect(w, r, "http://localhost:3000/public/auth?token="+tokens.AccessToken, http.StatusFound)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		h.respondError(w, http.StatusUnauthorized, "Refresh token not found")
		return
	}

	refreshToken := cookie.Value
	if refreshToken == "" {
		h.respondError(w, http.StatusUnauthorized, "Refresh token is empty")
		return
	}

	tokens, err := h.services.Auths.Refresh(
		r.Context(),
		refreshToken,
		r.Header.Get("User-Agent"),
		getClientIP(r))
	if err != nil {
		http.SetCookie(w, &http.Cookie{
			Name:     "refresh_token",
			Value:    "",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
			MaxAge:   -1,
		})

		h.respondError(w, http.StatusUnauthorized, "Invalid or expired refresh token")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    tokens.RefreshToken,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   30 * 24 * 60 * 60,
	})

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"access_token": tokens.AccessToken,
		"expires_in":   3600,
		"token_type":   "Bearer",
	})
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err == nil && cookie.Value != "" {
		_ = h.services.Auths.Logout(r.Context(), cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		MaxAge:   -1,
	})

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetActiveSessions(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.authMiddleware.GetUserId(r.Context())
	if !ok {
		h.respondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	sessions, err := h.services.Auths.GetActiveSessions(r.Context(), userID)
	if err != nil {
		h.respondWithError(w, err)
		return
	}

	currentToken := ""
	if cookie, err := r.Cookie("refresh_token"); err == nil {
		currentToken = cookie.Value
	}

	type SessionResponse struct {
		ID        string `json:"id"`
		UserAgent string `json:"user_agent"`
		IpAddress string `json:"ip_address"`
		CreatedAt string `json:"created_at"`
		ExpiresAt string `json:"expires_at"`
		IsCurrent bool   `json:"is_current"`
	}

	result := make([]SessionResponse, 0, len(sessions))
	for _, s := range sessions {
		result = append(result, SessionResponse{
			ID:        s.Id.String(),
			UserAgent: s.UserAgent,
			IpAddress: s.IpAddress,
			CreatedAt: s.CreatedAt.Format(time.RFC3339),
			ExpiresAt: s.ExpiresAt.Format(time.RFC3339),
			IsCurrent: s.RefreshToken == currentToken,
		})
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"sessions": result,
	})
}

func (h *Handler) TerminateSession(w http.ResponseWriter, r *http.Request) {
	sessionId := mux.Vars(r)["session_id"]
	userId, _ := h.authMiddleware.GetUserId(r.Context())

	if err := h.services.Auths.TerminateSession(r.Context(), userId, sessionId); err != nil {
		h.respondWithError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}

func (h *Handler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.services.Auths.ForgotPassword(r.Context(), body.Email); err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message":    "code sent to your email",
		"expires_in": 120,
	})
}

func (h *Handler) VerifyCode(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.services.Auths.VerifyCode(r.Context(), body.Email, body.Code); err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "code verified",
	})
}

func (h *Handler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email       string `json:"email"`
		NewPassword string `json:"new_password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if valid, err := h.isValidPassword(body.NewPassword); !valid {
		h.respondWithError(w, err)
		return
	}

	input := service.ResetPasswordInput{
		Email:       body.Email,
		NewPassword: body.NewPassword,
	}

	if err := h.services.Auths.ResetPassword(r.Context(), input); err != nil {
		h.respondWithError(w, err)
		return
	}
	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"message": "password successfully changed",
	})
}

func getClientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return strings.Split(ip, ",")[0]
	}
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}

func isValidEmail(email string) bool {
	email = strings.TrimSpace(email)
	if len(email) > 254 || !strings.Contains(email, "@") {
		return false
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	local, domain := parts[0], parts[1]

	if len(local) < 1 || len(local) > 64 {
		return false
	}
	if strings.HasPrefix(local, ".") || strings.HasSuffix(local, ".") || strings.Contains(local, "..") {
		return false
	}

	if len(domain) < 4 || len(domain) > 253 {
		return false
	}

	domainParts := strings.Split(domain, ".")
	if len(domainParts) < 2 {
		return false
	}

	tld := domainParts[len(domainParts)-1]

	if len(tld) < 2 || len(tld) > 63 {
		return false
	}

	if !regexp.MustCompile(`^[a-zA-Z]+$`).MatchString(tld) {
		return false
	}

	for i := 0; i < len(domainParts)-1; i++ {
		label := domainParts[i]
		if len(label) < 2 || len(label) > 63 {
			return false
		}
		if !regexp.MustCompile(`^[a-zA-Z0-9]`).MatchString(label) ||
			!regexp.MustCompile(`[a-zA-Z0-9]$`).MatchString(label) {
			return false
		}
		if !regexp.MustCompile(`[a-zA-Z]`).MatchString(label) {
			return false
		}
		if strings.Contains(label, "..") || strings.HasPrefix(label, "-") || strings.HasSuffix(label, "-") {
			return false
		}
	}

	if strings.HasPrefix(domain, "[") && strings.HasSuffix(domain, "]") {
		return net.ParseIP(domain[1:len(domain)-1]) != nil
	}

	localRegex := `^[a-zA-Z0-9][a-zA-Z0-9!#$%&'*+/=?^_{|}~.-]*[a-zA-Z0-9]$`
	match, _ := regexp.MatchString(localRegex, local)
	return match
}

func isValidPhone(phone string) bool {
	regex := `^\+?[0-9]{10,15}$`
	re := regexp.MustCompile(regex)
	return re.MatchString(phone)
}

func (h *Handler) isValidPassword(password string) (bool, error) {
	password = strings.TrimSpace(password)
	if len(password) < 6 {
		return false, domain.NewUnavailable("password is too simple")
	}
	if len(password) > 64 {
		return false, domain.NewUnavailable("password is too long")
	}
	passRegex := `^[A-Za-zА-Яа-я0-9!#$&-]{6,64}$`
	match, _ := regexp.MatchString(passRegex, password)
	if !match {
		return false, domain.NewUnavailable("valid characters for password a-z,A-Z,а-я,А-Я,0-9,!,-,#,$,&")
	}
	return true, nil
}
