package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type SystemRole string

const (
	SystemRoleJamaah SystemRole = "jamaah"
	SystemRoleAdmin  SystemRole = "admin"
	SystemRoleSystem SystemRole = "system"
)

type UserStatus string

const (
	UserStatusActive  UserStatus = "active"
	UserStatusBlocked UserStatus = "blocked"
)

type User struct {
	ID              uuid.UUID  `json:"id"`
	Phone           string     `json:"phone"`
	Email           *string    `json:"email,omitempty"`
	Name            string     `json:"name"`
	PasswordHash    *string    `json:"-"`
	SystemRole      SystemRole `json:"system_role"`
	Status          UserStatus `json:"status"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	LastLat         *float64   `json:"last_lat,omitempty"`
	LastLng         *float64   `json:"last_lng,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

// DTOs
type RegisterRequest struct {
	Name         string `json:"name" validate:"required,min=2,max=150"`
	Phone        string `json:"phone" validate:"required"`
	Email        string `json:"email" validate:"required,email"`
	Password     string `json:"password" validate:"required,min=6"`
	CaptchaToken string `json:"captcha_token,omitempty"`
}

type RegisterResponse struct {
	Message  string    `json:"message"`
	Email    string    `json:"email"`
	UserID   uuid.UUID `json:"user_id"`
	DevToken string    `json:"dev_token,omitempty"`
}

type VerifyEmailRequest struct {
	Token string `json:"token" validate:"required"`
}

type ResendVerificationRequest struct {
	Email        string `json:"email" validate:"required,email"`
	CaptchaToken string `json:"captcha_token,omitempty"`
}

type LoginRequest struct {
	Email        string `json:"email,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Password     string `json:"password" validate:"required"`
	CaptchaToken string `json:"captcha_token,omitempty"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"` // in seconds
	User         User   `json:"user"`
}

type UpdateProfileRequest struct {
	Name    *string  `json:"name,omitempty" validate:"omitempty,min=2,max=150"`
	Email   *string  `json:"email,omitempty" validate:"omitempty,email"`
	LastLat *float64 `json:"last_lat,omitempty"`
	LastLng *float64 `json:"last_lng,omitempty"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=6"`
}

type UpdateUserStatusRequest struct {
	Status UserStatus `json:"status" validate:"required,oneof=active blocked"`
}

type UserFilter struct {
	Search *string
	Role   *SystemRole
	Status *UserStatus
	Limit  int
	Offset int
}

// UserRepository interface
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByPhone(ctx context.Context, phone string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	UpdateEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error
	UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error
	List(ctx context.Context, filter UserFilter) ([]User, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status UserStatus) error
}
