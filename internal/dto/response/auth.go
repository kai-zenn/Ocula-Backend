package response

import (
	"time"

	"github.com/google/uuid"
)

type Principal struct {
	UserID    uuid.UUID
	SessionID uuid.UUID
	Role      string
}

type AuthenticatedUser struct {
	ID              uuid.UUID
	DisplayName     string
	Email           *string
	InstitutionName *string
	Role            string
}

type AuthResult struct {
	AccessToken           string
	AccessTokenExpiresIn  int
	RefreshToken          string
	RefreshTokenExpiresIn int
	User                  AuthenticatedUser
}

type MeResult struct{ User AuthenticatedUser }

type UserResponse struct {
	ID              string  `json:"id"`
	DisplayName     string  `json:"display_name"`
	Email           *string `json:"email,omitempty"`
	InstitutionName *string `json:"institution_name,omitempty"`
	Role            string  `json:"role"`
}

type LoginResponse struct {
	TokenType             string       `json:"token_type"`
	AccessToken           string       `json:"access_token"`
	AccessTokenExpiresIn  int          `json:"access_token_expires_in"`
	RefreshToken          string       `json:"refresh_token"`
	RefreshTokenExpiresIn int          `json:"refresh_token_expires_in"`
	User                  UserResponse `json:"user"`
}

type RegisterReponse = LoginResponse

type MeResponse struct {
	User UserResponse `json:"user"`
}

type StatusResponse struct {
	Status string `json:"status"`
}

type AccountResponse struct {
	ID          uuid.UUID `json:"id"`
	Role        string    `json:"role"`
	DisplayName string    `json:"display_name"`
	Email       *string   `json:"email,omitempty"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
