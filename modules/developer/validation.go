package developer

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
)

// CreateRequest represents the payload to create a developer.
type CreateRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Validate normalizes and validates CreateRequest fields.
func (r *CreateRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))

	if r.Name == "" {
		return errors.New("name is required")
	}
	if _, err := mail.ParseAddress(r.Email); err != nil {
		return errors.New("invalid email format")
	}
	if len(r.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}
	return nil
}

// UpdateRequest represents the payload to update a developer.
type UpdateRequest struct {
	Name     *string `json:"name"`
	Email    *string `json:"email"`
	Password *string `json:"password"`
}

// Validate normalizes and validates UpdateRequest fields.
func (r *UpdateRequest) Validate() error {
	if r.Name != nil {
		name := strings.TrimSpace(*r.Name)
		if name == "" {
			return errors.New("name cannot be empty")
		}
		r.Name = &name
	}

	if r.Email != nil {
		email := strings.ToLower(strings.TrimSpace(*r.Email))
		if _, err := mail.ParseAddress(email); err != nil {
			return errors.New("invalid email format")
		}
		r.Email = &email
	}

	if r.Password != nil && len(*r.Password) < 6 {
		return errors.New("password must be at least 6 characters")
	}

	return nil
}

// Response represents the public developer JSON representation (excluding password_hash).
type Response struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RegisterRequest represents the payload for developer registration.
type RegisterRequest = CreateRequest

// LoginRequest represents the payload for developer login.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Validate normalizes and validates LoginRequest fields.
func (r *LoginRequest) Validate() error {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	if _, err := mail.ParseAddress(r.Email); err != nil {
		return errors.New("invalid email format")
	}
	if r.Password == "" {
		return errors.New("password is required")
	}
	return nil
}

// RefreshTokenRequest represents the payload for refreshing a developer access token.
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

// LogoutRequest represents the optional payload for developer logout.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// AuthResponse represents the token pair returned upon developer login or refresh.
type AuthResponse struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	TokenType    string   `json:"token_type"`
	Developer    Response `json:"developer"`
}

func toResponse(d *Developer) Response {
	return Response{
		ID:        d.ID,
		Name:      d.Name,
		Email:     d.Email,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}

func toResponseList(devs []Developer) []Response {
	res := make([]Response, len(devs))
	for i := range devs {
		res[i] = toResponse(&devs[i])
	}
	return res
}
