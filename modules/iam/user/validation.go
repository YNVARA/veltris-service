package user

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ynvara/veltris-service/internal/slug"
)

// RegisterRequest represents the payload for user registration.
type RegisterRequest struct {
	Name     string `json:"name"`
	Value    string `json:"value"`
	Password string `json:"password"`
}

// Validate normalizes and validates RegisterRequest fields.
func (r *RegisterRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Value = strings.TrimSpace(r.Value)

	if r.Name == "" {
		return errors.New("name is required")
	}
	if slug.Make(r.Name) == "" {
		return errors.New("name must contain alphanumeric characters")
	}
	if r.Value == "" {
		return errors.New("value is required")
	}
	if len(r.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}

// LoginRequest represents the payload for user login.
type LoginRequest struct {
	Value    string `json:"value"`
	Password string `json:"password"`
}

// Validate normalizes and validates LoginRequest fields.
func (r *LoginRequest) Validate() error {
	r.Value = strings.TrimSpace(r.Value)

	if r.Value == "" {
		return errors.New("value is required")
	}
	if r.Password == "" {
		return errors.New("password is required")
	}
	return nil
}

// RefreshTokenRequest represents the payload for refreshing an access token.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Validate normalizes and validates RefreshTokenRequest fields.
func (r *RefreshTokenRequest) Validate() error {
	r.RefreshToken = strings.TrimSpace(r.RefreshToken)
	if r.RefreshToken == "" {
		return errors.New("refresh_token is required")
	}
	return nil
}

// LogoutRequest represents the optional payload for logging out.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// UserResponse represents the public user JSON representation (excluding password_hash).
type UserResponse struct {
	ID         uuid.UUID  `json:"id"`
	EntityID   uuid.UUID  `json:"entity_id"`
	Name       string     `json:"name"`
	Slug       string     `json:"slug"`
	Value      string     `json:"value"`
	VerifiedAt *time.Time `json:"verified_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// AuthResponse represents the token pair returned upon login or refresh.
type AuthResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	TokenType    string       `json:"token_type"`
	User         UserResponse `json:"user"`
}

func toUserResponse(u *User) UserResponse {
	return UserResponse{
		ID:         u.ID,
		EntityID:   u.EntityID,
		Name:       u.Name,
		Slug:       u.Slug,
		Value:      u.Value,
		VerifiedAt: u.VerifiedAt,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
	}
}

func toUserResponseList(users []User) []UserResponse {
	res := make([]UserResponse, len(users))
	for i := range users {
		res[i] = toUserResponse(&users[i])
	}
	return res
}
