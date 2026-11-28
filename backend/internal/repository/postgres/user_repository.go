package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	query := `
		INSERT INTO users (id, phone, email, name, password_hash, system_role, email_verified_at, last_lat, last_lng, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := r.pool.Exec(ctx, query,
		u.ID, u.Phone, u.Email, u.Name, u.PasswordHash, u.SystemRole, u.EmailVerifiedAt, u.LastLat, u.LastLng, u.CreatedAt)
	return err
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, phone, email, name, password_hash, system_role, email_verified_at, last_lat, last_lng, created_at
		FROM users
		WHERE id = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Phone, &u.Email, &u.Name, &u.PasswordHash, &u.SystemRole, &u.EmailVerifiedAt, &u.LastLat, &u.LastLng, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByPhone(ctx context.Context, phone string) (*domain.User, error) {
	query := `
		SELECT id, phone, email, name, password_hash, system_role, email_verified_at, last_lat, last_lng, created_at
		FROM users
		WHERE phone = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, phone).Scan(
		&u.ID, &u.Phone, &u.Email, &u.Name, &u.PasswordHash, &u.SystemRole, &u.EmailVerifiedAt, &u.LastLat, &u.LastLng, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, phone, email, name, password_hash, system_role, email_verified_at, last_lat, last_lng, created_at
		FROM users
		WHERE LOWER(email) = LOWER($1)
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Phone, &u.Email, &u.Name, &u.PasswordHash, &u.SystemRole, &u.EmailVerifiedAt, &u.LastLat, &u.LastLng, &u.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Update(ctx context.Context, u *domain.User) error {
	query := `
		UPDATE users
		SET name = $1, email = $2, last_lat = $3, last_lng = $4
		WHERE id = $5
	`
	_, err := r.pool.Exec(ctx, query, u.Name, u.Email, u.LastLat, u.LastLng, u.ID)
	return err
}

func (r *UserRepository) UpdateEmailVerified(ctx context.Context, id uuid.UUID, verifiedAt time.Time) error {
	query := `
		UPDATE users
		SET email_verified_at = $1
		WHERE id = $2
	`
	_, err := r.pool.Exec(ctx, query, verifiedAt, id)
	return err
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	query := `
		UPDATE users
		SET password_hash = $1
		WHERE id = $2
	`
	_, err := r.pool.Exec(ctx, query, passwordHash, id)
	return err
}
