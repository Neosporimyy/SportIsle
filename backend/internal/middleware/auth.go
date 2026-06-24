package middleware

import (
	"SGRS/internal/domain"
	"SGRS/pkg/auth"
	"SGRS/pkg/logger"
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

type contextKey string

const (
	UserIdKey   contextKey = "userId"
	UserRoleKey contextKey = "userRole"
)

type AuthMiddleware struct {
	tokenManager auth.TokenManager
}

func NewAuthMiddleware(manager auth.TokenManager) *AuthMiddleware {
	return &AuthMiddleware{
		tokenManager: manager,
	}
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			RespondWithError(w, http.StatusUnauthorized, "authorization header required")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			RespondWithError(w, http.StatusUnauthorized, "invalid authorization format")
			return
		}
		token := parts[1]

		userId, role, err := m.tokenManager.Parse(token)
		if err != nil {
			RespondWithError(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		ctx := r.Context()
		ctx = context.WithValue(r.Context(), UserIdKey, userId)
		ctx = context.WithValue(ctx, UserRoleKey, domain.UserRole(role))

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *AuthMiddleware) RequireRole(allowedRoles ...domain.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value(UserRoleKey).(domain.UserRole)
			if !ok {
				RespondWithError(w, http.StatusForbidden, "role not found in context")
				return
			}
			hasPermission := false
			for _, allowedRole := range allowedRoles {
				if role == allowedRole {
					hasPermission = true
					break
				}
			}

			if !hasPermission {
				RespondWithError(w, http.StatusForbidden, "insufficient permissions")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func (m *AuthMiddleware) RequireClient(next http.Handler) http.Handler {
	return m.RequireRole(domain.RoleClient)(next)
}

func (m *AuthMiddleware) RequireOwner(next http.Handler) http.Handler {
	return m.RequireRole(domain.RoleOwner)(next)
}

func (m *AuthMiddleware) RequireAdmin(next http.Handler) http.Handler {
	return m.RequireRole(domain.RoleAdmin)(next)
}

func (m *AuthMiddleware) GetUserId(ctx context.Context) (uuid.UUID, bool) {
	value := ctx.Value(UserIdKey)
	if value == nil {
		return uuid.Nil, false
	}
	if userIdStr, ok := value.(string); ok {
		userid, err := uuid.Parse(userIdStr)
		if err != nil {
			logger.Error("failed to parse UUID: ", err)
			return uuid.Nil, false
		}
		return userid, true
	}
	return uuid.Nil, false
}

func (m *AuthMiddleware) GetUserRole(ctx context.Context) (domain.UserRole, bool) {
	value := ctx.Value(UserRoleKey)
	if value == nil {
		return "", false
	}
	role, ok := value.(domain.UserRole)
	return role, ok
}

func RespondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write([]byte(`{"error":"` + message + `"}`))
}
