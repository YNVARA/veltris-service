package user

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/ynvara/veltris-service/internal/jwt"
	"github.com/ynvara/veltris-service/internal/password"
	"github.com/ynvara/veltris-service/internal/slug"
)

const refreshTokenTTL = 7 * 24 * time.Hour

// Service contains business logic for user authentication and profile operations.
type Service struct {
	repo   *Repository
	jwtSvc *jwt.Service
	rdb    *goredis.Client
}

// NewService creates a new user Service.
func NewService(repo *Repository, jwtSvc *jwt.Service, rdb *goredis.Client) *Service {
	return &Service{
		repo:   repo,
		jwtSvc: jwtSvc,
		rdb:    rdb,
	}
}

func (s *Service) Register(ctx context.Context, entityID uuid.UUID, req RegisterRequest) (*UserResponse, int, error) {
	if _, err := s.repo.FindByEntityAndValue(ctx, entityID, req.Value); err == nil {
		return nil, http.StatusConflict, errors.New("user already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	generatedSlug := slug.Make(req.Name)
	if _, err := s.repo.FindByEntityAndSlug(ctx, entityID, generatedSlug); err == nil {
		return nil, http.StatusConflict, errors.New("user slug already exists in this entity")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	u := &User{
		EntityID:     entityID,
		Name:         req.Name,
		Slug:         generatedSlug,
		Value:        req.Value,
		PasswordHash: hash,
	}

	if err := s.repo.Create(ctx, u); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toUserResponse(u)
	return &resp, http.StatusCreated, nil
}

func (s *Service) Login(ctx context.Context, entityID uuid.UUID, req LoginRequest) (*AuthResponse, int, error) {
	u, err := s.repo.FindByEntityAndValue(ctx, entityID, req.Value)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusUnauthorized, errors.New("invalid credentials")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if err := password.Compare(u.PasswordHash, req.Password); err != nil {
		return nil, http.StatusUnauthorized, errors.New("invalid credentials")
	}

	return s.issueTokenPair(ctx, entityID, u)
}

func (s *Service) Me(ctx context.Context, entityID, userID uuid.UUID) (*UserResponse, int, error) {
	u, err := s.repo.FindByEntityAndID(ctx, entityID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("user not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toUserResponse(u)
	return &resp, http.StatusOK, nil
}

func (s *Service) GetBySlug(ctx context.Context, entityID uuid.UUID, sSlug string) (*UserResponse, int, error) {
	u, err := s.repo.FindByEntityAndSlug(ctx, entityID, sSlug)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("user not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toUserResponse(u)
	return &resp, http.StatusOK, nil
}

func (s *Service) List(ctx context.Context, entityID uuid.UUID) ([]UserResponse, int, error) {
	users, err := s.repo.FindAllByEntity(ctx, entityID)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return toUserResponseList(users), http.StatusOK, nil
}

func (s *Service) RefreshToken(ctx context.Context, entityID uuid.UUID, req RefreshTokenRequest) (*AuthResponse, int, error) {
	key := refreshTokenKey(entityID, req.RefreshToken)
	userIDStr, err := s.rdb.Get(ctx, key).Result()
	if errors.Is(err, goredis.Nil) {
		return nil, http.StatusUnauthorized, errors.New("invalid or expired refresh token")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, http.StatusUnauthorized, errors.New("invalid refresh token")
	}

	u, err := s.repo.FindByEntityAndID(ctx, entityID, userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusUnauthorized, errors.New("user not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	// Rotate refresh token: revoke the old one before issuing a new pair.
	_ = s.rdb.Del(ctx, key).Err()

	return s.issueTokenPair(ctx, entityID, u)
}

func (s *Service) Logout(ctx context.Context, entityID uuid.UUID, accessToken string, claims *jwt.Claims, refreshToken string) (int, error) {
	if claims != nil && claims.ExpiresAt != nil {
		ttl := time.Until(claims.ExpiresAt.Time)
		if ttl > 0 {
			if err := s.rdb.Set(ctx, blacklistTokenKey(accessToken), "1", ttl).Err(); err != nil {
				return http.StatusInternalServerError, err
			}
		}
	}

	if refreshToken != "" {
		if err := s.rdb.Del(ctx, refreshTokenKey(entityID, refreshToken)).Err(); err != nil {
			return http.StatusInternalServerError, err
		}
	}

	return http.StatusOK, nil
}

func (s *Service) IsTokenBlacklisted(ctx context.Context, accessToken string) (bool, error) {
	count, err := s.rdb.Exists(ctx, blacklistTokenKey(accessToken)).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *Service) issueTokenPair(ctx context.Context, entityID uuid.UUID, u *User) (*AuthResponse, int, error) {
	accessToken, err := s.jwtSvc.GenerateToken(u.ID.String(), u.Value, entityID.String())
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	refreshToken, err := generateRandomToken()
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if err := s.rdb.Set(ctx, refreshTokenKey(entityID, refreshToken), u.ID.String(), refreshTokenTTL).Err(); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		User:         toUserResponse(u),
	}, http.StatusOK, nil
}

func generateRandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func refreshTokenKey(entityID uuid.UUID, token string) string {
	return fmt.Sprintf("user:refresh_token:%s:%s", entityID.String(), token)
}

func blacklistTokenKey(token string) string {
	return fmt.Sprintf("user:blacklist:%s", token)
}
