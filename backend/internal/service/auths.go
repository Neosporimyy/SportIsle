package service

import (
	"SGRS/internal/domain"
	"SGRS/internal/repository"
	"SGRS/pkg/auth"
	"SGRS/pkg/cache"
	"SGRS/pkg/hash"
	"SGRS/pkg/logger"
	"SGRS/pkg/oauth"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"mime/multipart"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type AuthService struct {
	repoUsers    repository.Users
	repoApps     repository.Applications
	repoSess     repository.Sessions
	fileService  Files
	emailService Email
	oauth        *oauth.GoogleProvider
	tokenManager auth.Manager
	cache        cache.Cache
}

func NewAuthService(repoUser repository.Users, repoApp repository.Applications, repoSess repository.Sessions, fileService Files, emailService Email, oauth *oauth.GoogleProvider, cache cache.Cache, manager auth.Manager) *AuthService {
	return &AuthService{
		repoUsers:    repoUser,
		repoApps:     repoApp,
		repoSess:     repoSess,
		fileService:  fileService,
		emailService: emailService,
		oauth:        oauth,
		cache:        cache,
		tokenManager: manager,
	}
}

func (s *AuthService) UserRegister(ctx context.Context, input UserRegisterInput, photo *multipart.FileHeader) error {
	code, err := s.cache.Get(ctx, "reg:"+input.Email)
	if err != nil {
		return domain.NewExpired("code expired, request a new one")
	}
	if code != input.VerifyCode {
		return domain.NewValidation("invalid code")
	}
	s.cache.Delete(ctx, "reg:"+input.Email)

	hasher := hash.NewArgon2Hasher()
	passwordHash, err := hasher.Hash(input.Password)
	if err != nil {
		return domain.NewInternal(err)
	}
	newId := uuid.New()
	var photoFile *domain.File
	var uploadedPhoto domain.File
	if photo != nil {
		uploadedPhoto, err = s.fileService.UploadPhoto(ctx, photo, newId, false)
		if err != nil {
			return domain.PassThrough(err)
		}
		photoFile = &uploadedPhoto
	}

	user := domain.User{
		ID:        newId,
		Name:      input.Name,
		Email:     input.Email,
		Phone:     input.Phone,
		Password:  passwordHash,
		Role:      domain.RoleClient,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if photoFile != nil {
		user.Photo = photoFile
		user.PhotoId = &photoFile.ID
	}

	err = s.repoUsers.Create(ctx, user)
	if err != nil {
		return domain.PassThrough(err)
	}

	go func() {
		if err := s.emailService.SendWelcome(input.Email, input.Name); err != nil {
			logger.Errorf("failed to send welcome email: %v", err)
		}
	}()
	return nil
}

func (s *AuthService) OwnerRegister(ctx context.Context, input OwnerApplicationInput) error {

	application := &domain.OwnerApplication{
		Id:          uuid.New(),
		Name:        input.Name,
		VenueName:   input.VenueName,
		City:        input.City,
		Street:      input.Street,
		HouseNumber: input.HouseNumber,
		Floor:       input.Floor,
		Phone:       input.Phone,
		Email:       input.Email,
		Status:      domain.ApplicationStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repoApps.Create(ctx, application); err != nil {
		return domain.PassThrough(err)
	}
	return nil
}

func (s *AuthService) SendRegisterCode(ctx context.Context, email string) error {
	existing, _ := s.repoUsers.GetByEmail(ctx, email)
	if existing != nil {
		return domain.NewConflict("A user with this email is already registered, or try logging in.")
	}
	code := fmt.Sprintf("%06d", rand.Intn(1000000))
	if err := s.cache.Set(ctx, "reg:"+email, code, 10*time.Minute); err != nil {
		return domain.NewInternal(err)
	}
	go func() {
		s.emailService.ConfirmEmail(email, code)
	}()
	return nil
}

func (s *AuthService) Login(ctx context.Context, input LoginInput) (Tokens, error) {

	user, err := s.repoUsers.GetByEmail(ctx, input.Email)
	if err != nil {
		return Tokens{}, domain.NewUnauthorized("Invalid credentials")
	}

	hasher := hash.NewArgon2Hasher()
	match, err := hasher.Verify(input.Password, user.Password)
	if err != nil {
		return Tokens{}, domain.NewInternal(err)
	}
	if !match {
		return Tokens{}, domain.NewUnauthorized("Invalid credentials")
	}

	if user.IsBlocked && user.BlockedUntil.After(time.Now()) {
		return Tokens{}, domain.NewForbidden("your account is temporarily blocked")
	}

	return s.createSession(ctx, user.ID, user.Role, input.UserAgent, input.IpAddress)
}

func (s *AuthService) GoogleAuthURL(ctx context.Context) (string, error) {
	state := uuid.New().String()
	if err := s.cache.Set(ctx, "oauth_state:"+state, "1", 10*time.Minute); err != nil {
		return "", domain.NewUnauthorized("invalid or expired oauth state")
	}
	return s.oauth.AuthURL(state), nil
}

func (s *AuthService) GoogleCallback(ctx context.Context, code, state, userAgent, ipAddress string) (Tokens, error) {
	if _, err := s.cache.Get(ctx, "oauth_state:"+state); err != nil {
		return Tokens{}, domain.NewUnauthorized("Invalid credentials")
	}
	s.cache.Delete(ctx, "oauth_state:"+state)

	info, err := s.oauth.GetUserInfo(ctx, code)
	if err != nil {
		return Tokens{}, domain.NewUnauthorized("Invalid credentials")
	}
	user, err := s.repoUsers.GetByGoogleId(ctx, info.Id)
	if err == nil {
		if user.IsBlocked && user.BlockedUntil.After(time.Now()) {
			return Tokens{}, domain.NewForbidden("your account is temporarily blocked")
		}
		return s.createSession(ctx, user.ID, user.Role, userAgent, ipAddress)
	}

	existing, err := s.repoUsers.GetByEmail(ctx, info.Email)
	if err == nil {
		if existing.IsBlocked && existing.BlockedUntil.After(time.Now()) {
			return Tokens{}, domain.NewForbidden("your account is temporarily blocked")
		}
		if linkErr := s.repoUsers.LinkGoogleId(ctx, existing.ID, info.Id); linkErr != nil {
			return Tokens{}, domain.PassThrough(linkErr)
		}
		return s.createSession(ctx, existing.ID, existing.Role, userAgent, ipAddress)
	}

	newUser := domain.User{
		ID:        uuid.New(),
		Name:      info.Name,
		Email:     info.Email,
		GoogleId:  info.Id,
		Role:      domain.RoleClient,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.repoUsers.Create(ctx, newUser); err != nil {
		return Tokens{}, domain.PassThrough(err)
	}
	go func() {
		s.emailService.SendWelcome(info.Email, info.Name)
	}()

	return s.createSession(ctx, newUser.ID, newUser.Role, userAgent, ipAddress)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (Tokens, error) {
	session, err := s.repoSess.GetByRefreshToken(ctx, refreshToken)
	if err != nil || session == nil {
		return Tokens{}, domain.NewUnauthorized("invalid refresh token")
	}

	if time.Now().After(session.ExpiresAt) {
		_ = s.repoSess.DeleteByRefreshToken(ctx, refreshToken)
		return Tokens{}, domain.NewExpired("refresh token expired, please login again")
	}

	user, err := s.repoUsers.GetById(ctx, session.UserId)
	if err != nil || user == nil {
		return Tokens{}, domain.PassThrough(err)
	}

	_ = s.repoSess.DeleteByRefreshToken(ctx, refreshToken)

	return s.createSession(ctx, user.ID, user.Role, userAgent, ipAddress)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.repoSess.DeleteByRefreshToken(ctx, refreshToken)
}

func (s *AuthService) GetActiveSessions(ctx context.Context, userID uuid.UUID) ([]domain.Session, error) {
	return s.repoSess.GetAllByUserID(ctx, userID)
}

func (s *AuthService) TerminateSession(ctx context.Context, user_id uuid.UUID, session_id string) error {
	sessions, err := s.repoSess.GetAllByUserID(ctx, user_id)
	if err != nil {
		return domain.PassThrough(err)
	}
	for _, sess := range sessions {
		if sess.Id.String() == session_id {
			return s.repoSess.DeleteByRefreshToken(ctx, sess.RefreshToken)
		}
	}
	return nil
}

func (s *AuthService) LogoutAll(ctx context.Context, userID uuid.UUID, currentRefreshToken string) error {
	sessions, err := s.repoSess.GetAllByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get sessions: %w", err)
	}

	for _, sess := range sessions {
		if sess.RefreshToken == currentRefreshToken {
			continue
		}
		_ = s.repoSess.DeleteByRefreshToken(ctx, sess.RefreshToken)
	}
	return nil
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.repoUsers.GetByEmail(ctx, email)
	if err != nil {
		return domain.PassThrough(err)
	}
	code := fmt.Sprintf("%06d", rand.Intn(1000000))
	key := fmt.Sprintf("reset:%s", email)

	cacheCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := s.cache.Set(cacheCtx, key, code, 2*time.Minute); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return domain.NewUnavailable("service temporarily unavailable, try again later")
		}
		return domain.NewInternal(err)
	}
	go func() {
		if err := s.emailService.ForgotPassword(user.Email, code); err != nil {
			logger.Errorf("failed to send email: %v", err)
		}
	}()

	return nil
}
func (s *AuthService) VerifyCode(ctx context.Context, email, code string) error {
	attemptsKey := fmt.Sprintf("reset_attempts:%s", email)

	attemptsStr, _ := s.cache.Get(ctx, attemptsKey)
	attempts := 0
	if attemptsStr != "" {
		attempts, _ = strconv.Atoi(attemptsStr)
	}
	if attempts >= 3 {
		return domain.NewTooMany("too many attempts, request a new code")
	}

	key := fmt.Sprintf("reset:%s", email)
	savedCode, err := s.cache.Get(ctx, key)
	if err != nil {
		return domain.NewExpired("code expired, request a new one")
	}

	if savedCode != code {
		_ = s.cache.Set(ctx, attemptsKey, strconv.Itoa(attempts+1), 2*time.Minute)
		return domain.NewValidation("invalid code")
	}

	_ = s.cache.Delete(ctx, attemptsKey)

	verifiedKey := fmt.Sprintf("reset_verified:%s", email)
	_ = s.cache.Set(ctx, verifiedKey, "1", 10*time.Minute)
	return nil
}

func (s *AuthService) ResetPassword(ctx context.Context, input ResetPasswordInput) error {
	verifiedKey := fmt.Sprintf("reset_verified:%s", input.Email)
	if _, err := s.cache.Get(ctx, verifiedKey); err != nil {
		return domain.NewForbidden("please verify your code first")
	}
	user, _ := s.repoUsers.GetByEmail(ctx, input.Email)
	hasher := hash.NewArgon2Hasher()
	passwordHash, err := hasher.Hash(input.NewPassword)
	if err != nil {
		return domain.NewInternal(err)
	}

	if err := s.repoUsers.ChangePassword(ctx, passwordHash, user.ID); err != nil {
		return domain.PassThrough(err)
	}

	_ = s.cache.Delete(ctx, verifiedKey)
	return nil
}

func (s *AuthService) createSession(ctx context.Context, userID uuid.UUID, role domain.UserRole, userAgent, ipAddress string) (Tokens, error) {
	accessToken, err := s.tokenManager.NewJWT(userID.String(), string(role), 30*time.Minute)
	if err != nil {
		return Tokens{}, fmt.Errorf("failed generate access token: %w", err)
	}
	refreshToken, err := s.tokenManager.NewRefreshToken()
	if err != nil {
		return Tokens{}, fmt.Errorf("failed generate refresh token: %w", err)
	}

	session := domain.Session{
		Id:           uuid.New(),
		UserId:       userID,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(30 * 24 * time.Hour),
		CreatedAt:    time.Now(),
		UserAgent:    userAgent,
		IpAddress:    ipAddress,
	}
	if err := s.repoSess.Create(ctx, session); err != nil {
		return Tokens{}, fmt.Errorf("failed saved session: %w", err)
	}

	return Tokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
