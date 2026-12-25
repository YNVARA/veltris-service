package developer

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
)

const refreshTokenTTL = 7 * 24 * time.Hour

// Service contains business logic for managing developers.
type Service struct {
	repo   *Repository
	jwtSvc *jwt.Service
	rdb    *goredis.Client
}

// NewService creates a new developer Service.
func NewService(repo *Repository, jwtSvc *jwt.Service, rdb *goredis.Client) *Service {
	return &Service{
		repo:   repo,
		jwtSvc: jwtSvc,
		rdb:    rdb,
	}
}

func (s *Service) Create(ctx context.Context, req CreateRequest) (*Response, int, error) {
	if _, err := s.repo.FindByEmail(ctx, req.Email); err == nil {
		return nil, http.StatusConflict, errors.New("email already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusInternalServerError, err
	}

	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	dev := &Developer{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
	}

	if err := s.repo.Create(ctx, dev); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(dev)
	return &resp, http.StatusCreated, nil
}

func (s *Service) List(ctx context.Context) ([]Response, int, error) {
	devs, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	return toResponseList(devs), http.StatusOK, nil
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*Response, int, error) {
	dev, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("developer not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(dev)
	return &resp, http.StatusOK, nil
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, req UpdateRequest) (*Response, int, error) {
	dev, err := s.repo.FindByID(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusNotFound, errors.New("developer not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if req.Name != nil {
		dev.Name = *req.Name
	}

	if req.Email != nil {
		if *req.Email != dev.Email {
			if _, err := s.repo.FindByEmail(ctx, *req.Email); err == nil {
				return nil, http.StatusConflict, errors.New("email already exists")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, http.StatusInternalServerError, err
			}
		}
		dev.Email = *req.Email
	}

	if req.Password != nil {
		hash, err := password.Hash(*req.Password)
		if err != nil {
			return nil, http.StatusInternalServerError, err
		}
		dev.PasswordHash = hash
	}

	if err := s.repo.Update(ctx, dev); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	resp := toResponse(dev)
	return &resp, http.StatusOK, nil
}

func (s *Service) Delete(ctx context.Context, id uuid.UUID) (int, error) {
	err := s.repo.Delete(ctx, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return http.StatusNotFound, errors.New("developer not found")
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	return http.StatusOK, nil
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*Response, int, error) {
	return s.Create(ctx, req)
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, int, error) {
	dev, err := s.repo.FindByEmail(ctx, req.Email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusUnauthorized, errors.New("invalid credentials")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if err := password.Compare(dev.PasswordHash, req.Password); err != nil {
		return nil, http.StatusUnauthorized, errors.New("invalid credentials")
	}

	return s.issueTokenPair(ctx, dev)
}

func (s *Service) RefreshToken(ctx context.Context, req RefreshTokenRequest) (*AuthResponse, int, error) {
	key := refreshTokenKey(req.RefreshToken)
	devIDStr, err := s.rdb.Get(ctx, key).Result()
	if errors.Is(err, goredis.Nil) {
		return nil, http.StatusUnauthorized, errors.New("invalid or expired refresh token")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	devID, err := uuid.Parse(devIDStr)
	if err != nil {
		return nil, http.StatusUnauthorized, errors.New("invalid refresh token")
	}

	dev, err := s.repo.FindByID(ctx, devID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, http.StatusUnauthorized, errors.New("developer not found")
	}
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	// Rotate refresh token: revoke the old one before issuing a new pair.
	_ = s.rdb.Del(ctx, key).Err()

	return s.issueTokenPair(ctx, dev)
}

func (s *Service) Logout(ctx context.Context, accessToken string, claims *jwt.Claims, refreshToken string) (int, error) {
	if claims != nil && claims.ExpiresAt != nil {
		ttl := time.Until(claims.ExpiresAt.Time)
		if ttl > 0 {
			if err := s.rdb.Set(ctx, blacklistTokenKey(accessToken), "1", ttl).Err(); err != nil {
				return http.StatusInternalServerError, err
			}
		}
	}

	if refreshToken != "" {
		if err := s.rdb.Del(ctx, refreshTokenKey(refreshToken)).Err(); err != nil {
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

func (s *Service) issueTokenPair(ctx context.Context, dev *Developer) (*AuthResponse, int, error) {
	accessToken, err := s.jwtSvc.GenerateToken(dev.ID.String(), dev.Email, "developer")
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	refreshToken, err := generateRandomToken()
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}

	if err := s.rdb.Set(ctx, refreshTokenKey(refreshToken), dev.ID.String(), refreshTokenTTL).Err(); err != nil {
		return nil, http.StatusInternalServerError, err
	}

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		Developer:    toResponse(dev),
	}, http.StatusOK, nil
}

func generateRandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate random token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func refreshTokenKey(token string) string {
	return fmt.Sprintf("developer:refresh_token:%s", token)
}

func blacklistTokenKey(token string) string {
	return fmt.Sprintf("developer:blacklist:%s", token)
}
