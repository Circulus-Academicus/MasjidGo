package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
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
	status := u.Status
	if status == "" {
		status = domain.UserStatusActive
	}
	query := `
		INSERT INTO users (id, phone, email, name, password_hash, system_role, status, email_verified_at, last_lat, last_lng, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := r.pool.Exec(ctx, query,
		u.ID, u.Phone, u.Email, u.Name, u.PasswordHash, u.SystemRole, status, u.EmailVerifiedAt, u.LastLat, u.LastLng, u.CreatedAt)
	return err
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, phone, email, name, password_hash, system_role, status, email_verified_at, last_lat, last_lng, created_at
		FROM users
		WHERE id = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Phone, &u.Email, &u.Name, &u.PasswordHash, &u.SystemRole, &u.Status, &u.EmailVerifiedAt, &u.LastLat, &u.LastLng, &u.CreatedAt)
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
		SELECT id, phone, email, name, password_hash, system_role, status, email_verified_at, last_lat, last_lng, created_at
		FROM users
		WHERE phone = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, phone).Scan(
		&u.ID, &u.Phone, &u.Email, &u.Name, &u.PasswordHash, &u.SystemRole, &u.Status, &u.EmailVerifiedAt, &u.LastLat, &u.LastLng, &u.CreatedAt)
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
		SELECT id, phone, email, name, password_hash, system_role, status, email_verified_at, last_lat, last_lng, created_at
		FROM users
		WHERE LOWER(email) = LOWER($1)
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Phone, &u.Email, &u.Name, &u.PasswordHash, &u.SystemRole, &u.Status, &u.EmailVerifiedAt, &u.LastLat, &u.LastLng, &u.CreatedAt)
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

func (r *UserRepository) List(ctx context.Context, filter domain.UserFilter) ([]domain.User, error) {
	var sb strings.Builder
	var args []interface{}
	idx := 1

	sb.WriteString(`
		SELECT id, phone, email, name, system_role, status, email_verified_at, last_lat, last_lng, created_at
		FROM users
		WHERE system_role != 'system'
	`)

	if filter.Search != nil && *filter.Search != "" {
		sb.WriteString(fmt.Sprintf(" AND (name ILIKE $%d OR email ILIKE $%d OR phone ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+*filter.Search+"%")
		idx++
	}
	if filter.Role != nil {
		sb.WriteString(fmt.Sprintf(" AND system_role = $%d", idx))
		args = append(args, *filter.Role)
		idx++
	}
	if filter.Status != nil {
		sb.WriteString(fmt.Sprintf(" AND status = $%d", idx))
		args = append(args, *filter.Status)
		idx++
	}

	sb.WriteString(" ORDER BY created_at DESC")

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	sb.WriteString(fmt.Sprintf(" LIMIT $%d OFFSET $%d", idx, idx+1))
	args = append(args, limit, filter.Offset)

	rows, err := r.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Phone, &u.Email, &u.Name, &u.SystemRole, &u.Status, &u.EmailVerifiedAt, &u.LastLat, &u.LastLng, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.UserStatus) error {
	query := `UPDATE users SET status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}
