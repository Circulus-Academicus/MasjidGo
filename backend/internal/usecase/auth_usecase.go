package usecase

import (
	"context"
	"log"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/config"
	"github.com/kelompok-k04/masjidgo-backend/internal/delivery/http/middleware"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	redisRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/redis"
	"github.com/kelompok-k04/masjidgo-backend/pkg/captcha"
	"github.com/kelompok-k04/masjidgo-backend/pkg/mailer"
	"github.com/kelompok-k04/masjidgo-backend/pkg/validator"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase struct {
	userRepo   domain.UserRepository
	mosqueRepo domain.MosqueRepository
	jwtManager *middleware.JWTManager
	redis      *redisRepo.RedisClient
	cfg        *config.Config
}

func NewAuthUsecase(
	userRepo domain.UserRepository,
	mosqueRepo domain.MosqueRepository,
	jwtManager *middleware.JWTManager,
	redis *redisRepo.RedisClient,
	cfg *config.Config,
) *AuthUsecase {
	return &AuthUsecase{
		userRepo:   userRepo,
		mosqueRepo: mosqueRepo,
		jwtManager: jwtManager,
		redis:      redis,
		cfg:        cfg,
	}
}

// Register registers a new user with email verification link sent (does NOT issue JWT)
func (u *AuthUsecase) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.RegisterResponse, error) {
	// 1. Verify CAPTCHA
	if err := captcha.VerifyToken(req.CaptchaToken); err != nil {
		return nil, err
	}

	phone, err := validator.NormalizePhone(req.Phone)
	if err != nil {
		return nil, domain.NewAppError(400, "INVALID_PHONE", err.Error())
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	// 2. Check if phone already exists
	existingPhone, _ := u.userRepo.GetByPhone(ctx, phone)
	if existingPhone != nil {
		return nil, domain.NewAppError(409, "USER_EXISTS", "Nomor telepon sudah terdaftar")
	}

	// 3. Check if email already exists
	existingEmail, _ := u.userRepo.GetByEmail(ctx, email)
	if existingEmail != nil {
		return nil, domain.NewAppError(409, "USER_EXISTS", "Email sudah terdaftar")
	}

	userID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	hashStr := string(hash)

	user := &domain.User{
		ID:              userID,
		Phone:           phone,
		Email:           &email,
		Name:            req.Name,
		PasswordHash:    &hashStr,
		SystemRole:      domain.SystemRoleJamaah,
		EmailVerifiedAt: nil, // NULL = belum aktivasi
		CreatedAt:       time.Now().UTC(),
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// 4. Generate verification token and store in Redis (TTL 24 hours)
	token := uuid.NewString()
	if u.redis != nil {
		if err := u.redis.SetEmailVerificationToken(ctx, token, userID.String(), 24*time.Hour); err != nil {
			log.Printf("Warning: failed to store email verification token in redis: %v", err)
		}
	}

	if err := mailer.SendVerificationEmail(ctx, email, req.Name, token); err != nil {
		log.Printf("Warning: failed to send verification email to %s: %v", email, err)
	}

	return &domain.RegisterResponse{
		Message: "Pendaftaran berhasil, silakan periksa email untuk tautan aktivasi akun",
		Email:   email,
		UserID:  userID,
	}, nil
}

// VerifyEmail activates user account using token from email link and issues JWT
func (u *AuthUsecase) VerifyEmail(ctx context.Context, token string) (*domain.AuthResponse, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, domain.ErrVerificationTokenInvalid
	}

	if u.redis == nil {
		return nil, domain.NewAppError(500, "CACHE_UNAVAILABLE", "Layanan cache Redis tidak tersedia")
	}

	userIDStr, err := u.redis.GetEmailVerificationToken(ctx, token)
	if err != nil || userIDStr == "" {
		return nil, domain.ErrVerificationTokenInvalid
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, domain.ErrVerificationTokenInvalid
	}

	// Update email_verified_at = now()
	now := time.Now().UTC()
	if err := u.userRepo.UpdateEmailVerified(ctx, userID, now); err != nil {
		return nil, err
	}

	// Remove token from Redis
	_ = u.redis.DelEmailVerificationToken(ctx, token)

	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	accessToken, refreshToken, expiresIn, err := u.jwtManager.GenerateTokens(user)
	if err != nil {
		return nil, err
	}

	return &domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         *user,
	}, nil
}

// ResendVerification resends activation email with rate limit of 1x per 60 seconds per email
func (u *AuthUsecase) ResendVerification(ctx context.Context, req *domain.ResendVerificationRequest) error {
	// 1. Verify CAPTCHA
	if err := captcha.VerifyToken(req.CaptchaToken); err != nil {
		return err
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	// 2. Rate limit check (60 seconds)
	if u.redis != nil {
		allowed, err := u.redis.SetEmailResendLimit(ctx, email, 60*time.Second)
		if err != nil || !allowed {
			return domain.ErrRateLimited
		}
	}

	// 3. Find user
	user, err := u.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return domain.ErrUserNotFound
	}

	if user.EmailVerifiedAt != nil {
		return domain.NewAppError(400, "ALREADY_VERIFIED", "Email sudah diverifikasi sebelumnya")
	}

	// 4. Generate new token and store in Redis
	token := uuid.NewString()
	if u.redis != nil {
		_ = u.redis.SetEmailVerificationToken(ctx, token, user.ID.String(), 24*time.Hour)
	}

	if err := mailer.SendVerificationEmail(ctx, email, user.Name, token); err != nil {
		log.Printf("Warning: failed to send verification email to %s: %v", email, err)
	}

	return nil
}

// Login verifies credentials, checks email activation, and issues JWT
func (u *AuthUsecase) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthResponse, error) {
	// 1. Verify CAPTCHA
	if err := captcha.VerifyToken(req.CaptchaToken); err != nil {
		return nil, err
	}

	var user *domain.User
	var err error

	// Determine if login by email or phone
	emailOrPhone := strings.TrimSpace(req.Email)
	if emailOrPhone == "" {
		emailOrPhone = strings.TrimSpace(req.Phone)
	}
	if emailOrPhone == "" {
		return nil, domain.NewAppError(400, "BAD_REQUEST", "Email atau nomor telepon wajib diisi")
	}

	if strings.Contains(emailOrPhone, "@") {
		user, err = u.userRepo.GetByEmail(ctx, strings.ToLower(emailOrPhone))
	} else {
		phone, normErr := validator.NormalizePhone(emailOrPhone)
		if normErr != nil {
			phone = emailOrPhone
		}
		user, err = u.userRepo.GetByPhone(ctx, phone)
	}

	if err != nil || user == nil {
		return nil, domain.NewAppError(401, "INVALID_CREDENTIALS", "Email/nomor telepon atau kata sandi salah")
	}

	// System user forbidden to login via API
	if user.SystemRole == domain.SystemRoleSystem {
		return nil, domain.NewAppError(403, "FORBIDDEN", "Akun sistem dilarang login")
	}

	// Check email verification status
	if user.EmailVerifiedAt == nil {
		return nil, domain.ErrEmailNotVerified
	}

	if user.PasswordHash == nil {
		return nil, domain.NewAppError(401, "INVALID_CREDENTIALS", "Kata sandi belum diatur")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.NewAppError(401, "INVALID_CREDENTIALS", "Email/nomor telepon atau kata sandi salah")
	}

	accessToken, refreshToken, expiresIn, err := u.jwtManager.GenerateTokens(user)
	if err != nil {
		return nil, err
	}

	return &domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         *user,
	}, nil
}

func (u *AuthUsecase) RefreshToken(ctx context.Context, refreshToken string) (*domain.AuthResponse, error) {
	claims, err := u.jwtManager.VerifyToken(refreshToken)
	if err != nil {
		return nil, domain.NewAppError(401, "INVALID_TOKEN", "Refresh token tidak valid atau telah kedaluwarsa")
	}

	uid, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, domain.NewAppError(401, "INVALID_TOKEN", "ID pengguna tidak valid")
	}

	user, err := u.userRepo.GetByID(ctx, uid)
	if err != nil {
		return nil, domain.NewAppError(401, "USER_NOT_FOUND", "Pengguna tidak ditemukan")
	}

	if user.EmailVerifiedAt == nil {
		return nil, domain.ErrEmailNotVerified
	}

	accessToken, newRefreshToken, expiresIn, err := u.jwtManager.GenerateTokens(user)
	if err != nil {
		return nil, err
	}

	return &domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		User:         *user,
	}, nil
}

func (u *AuthUsecase) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return u.userRepo.GetByID(ctx, userID)
}

func (u *AuthUsecase) UpdateProfile(ctx context.Context, userID uuid.UUID, req *domain.UpdateProfileRequest) (*domain.User, error) {
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		user.Name = *req.Name
	}
	if req.Email != nil {
		user.Email = req.Email
	}
	if req.LastLat != nil {
		user.LastLat = req.LastLat
	}
	if req.LastLng != nil {
		user.LastLng = req.LastLng
	}

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (u *AuthUsecase) GetUserMosques(ctx context.Context, userID uuid.UUID) ([]domain.MosqueMember, error) {
	return u.mosqueRepo.ListUserMosques(ctx, userID)
}

func (u *AuthUsecase) ChangePassword(ctx context.Context, userID uuid.UUID, req *domain.ChangePasswordRequest) error {
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if user.PasswordHash == nil {
		return domain.NewAppError(400, "INVALID_PASSWORD", "Kata sandi belum diatur")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return domain.NewAppError(400, "INVALID_PASSWORD", "Kata sandi lama tidak sesuai")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return u.userRepo.UpdatePassword(ctx, userID, string(hash))
}
