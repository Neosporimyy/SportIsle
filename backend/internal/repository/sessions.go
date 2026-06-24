package repository

import (
	"SGRS/internal/domain"
	"SGRS/pkg/cache"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type SessionRepo struct {
	cache cache.Cache
}

func NewSessionRepo(cache cache.Cache) *SessionRepo {
	return &SessionRepo{
		cache: cache,
	}
}

func (r *SessionRepo) GetByRefreshToken(ctx context.Context, refreshToken string) (*domain.Session, error) {
	key := fmt.Sprintf("session:%s", refreshToken)

	dataStr, err := r.cache.Get(ctx, key)
	if err != nil {
		if err.Error() == "key not found" {
			return nil, domain.NewNotFound("session")
		}
		return nil, domain.NewInternal(err)
	}

	var session domain.Session
	if err := json.Unmarshal([]byte(dataStr), &session); err != nil {
		return nil, domain.NewInternal(err)
	}

	return &session, nil
}

func (r *SessionRepo) GetAllByUserID(ctx context.Context, userId uuid.UUID) ([]domain.Session, error) {
	userKey := fmt.Sprintf("user_sessions:%s", userId)

	tokens, err := r.cache.SMembers(ctx, userKey)
	if err != nil {
		return nil, domain.NewInternal(err)
	}

	var sessions []domain.Session
	for _, token := range tokens {
		key := fmt.Sprintf("session:%s", token)
		dataStr, err := r.cache.Get(ctx, key)
		if err != nil {
			r.cache.SRem(ctx, userKey, token)
			continue
		}
		var session domain.Session
		if err := json.Unmarshal([]byte(dataStr), &session); err != nil {
			continue
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

func (r *SessionRepo) Create(ctx context.Context, session domain.Session) error {
	key := fmt.Sprintf("session:%s", session.RefreshToken)

	data, err := json.Marshal(session)
	if err != nil {
		return domain.NewInternal(err)
	}

	ttl := time.Until(session.ExpiresAt)

	if err := r.cache.Set(ctx, key, string(data), ttl); err != nil {
		return domain.NewInternal(err)
	}

	userKey := fmt.Sprintf("user_sessions:%s", session.UserId)
	r.cache.SAdd(ctx, userKey, session.RefreshToken)
	r.cache.Expire(ctx, userKey, ttl)

	return nil
}

func (r *SessionRepo) DeleteByRefreshToken(ctx context.Context, refreshToken string) error {
	key := fmt.Sprintf("session:%s", refreshToken)
	if err := r.cache.Delete(ctx, key); err != nil {
		return domain.NewInternal(err)
	}
	return nil
}

func (r *SessionRepo) DeleteAllByUserID(ctx context.Context, userId uuid.UUID) error {
	userKey := fmt.Sprintf("user_sessions:%s", userId)

	tokens, err := r.cache.SMembers(ctx, userKey)
	if err != nil {
		return domain.NewInternal(err)
	}

	for _, token := range tokens {
		r.cache.Delete(ctx, fmt.Sprintf("session:%s", token))
	}

	r.cache.Delete(ctx, userKey)
	return nil
}
