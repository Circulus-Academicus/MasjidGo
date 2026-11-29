package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
)

type DutyRepository struct {
	pool *pgxpool.Pool
}

func NewDutyRepository(pool *pgxpool.Pool) *DutyRepository {
	return &DutyRepository{pool: pool}
}

func (r *DutyRepository) UpsertRoster(ctx context.Context, roster *domain.DutyRoster) error {
	query := `
		INSERT INTO duty_rosters (id, mosque_id, user_id, duty, prayer, duty_date, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (mosque_id, duty, prayer, duty_date, user_id)
		DO UPDATE SET status = EXCLUDED.status
	`
	_, err := r.pool.Exec(ctx, query,
		roster.ID, roster.MosqueID, roster.UserID, roster.Duty, roster.Prayer, roster.DutyDate, roster.Status)
	return err
}

func (r *DutyRepository) GetRosterByID(ctx context.Context, id uuid.UUID) (*domain.DutyRoster, error) {
	query := `
		SELECT dr.id, dr.mosque_id, dr.user_id, dr.duty, dr.prayer, dr.duty_date::text, dr.status,
		       u.id, u.name, u.phone
		FROM duty_rosters dr
		JOIN users u ON u.id = dr.user_id
		WHERE dr.id = $1
	`
	var dr domain.DutyRoster
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&dr.ID, &dr.MosqueID, &dr.UserID, &dr.Duty, &dr.Prayer, &dr.DutyDate, &dr.Status,
		&u.ID, &u.Name, &u.Phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	dr.User = &u
	return &dr, nil
}

func (r *DutyRepository) ListRosters(ctx context.Context, mosqueID uuid.UUID, startDate, endDate string) ([]domain.DutyRoster, error) {
	query := `
		SELECT dr.id, dr.mosque_id, dr.user_id, dr.duty, dr.prayer, dr.duty_date::text, dr.status,
		       u.id, u.name, u.phone
		FROM duty_rosters dr
		JOIN users u ON u.id = dr.user_id
		WHERE dr.mosque_id = $1
		  AND ($2 = '' OR dr.duty_date >= $2::date)
		  AND ($3 = '' OR dr.duty_date <= $3::date)
		ORDER BY dr.duty_date ASC, dr.prayer ASC
	`
	rows, err := r.pool.Query(ctx, query, mosqueID, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rosters []domain.DutyRoster
	for rows.Next() {
		var dr domain.DutyRoster
		var u domain.User
		err := rows.Scan(
			&dr.ID, &dr.MosqueID, &dr.UserID, &dr.Duty, &dr.Prayer, &dr.DutyDate, &dr.Status,
			&u.ID, &u.Name, &u.Phone)
		if err != nil {
			return nil, err
		}
		dr.User = &u
		rosters = append(rosters, dr)
	}
	return rosters, nil
}

func (r *DutyRepository) GetRostersByDate(ctx context.Context, date string) ([]domain.DutyRoster, error) {
	query := `
		SELECT dr.id, dr.mosque_id, dr.user_id, dr.duty, dr.prayer, dr.duty_date::text, dr.status,
		       u.id, u.name, u.phone,
		       m.id, m.name
		FROM duty_rosters dr
		JOIN users u ON u.id = dr.user_id
		JOIN mosques m ON m.id = dr.mosque_id
		WHERE dr.duty_date = $1::date
	`
	rows, err := r.pool.Query(ctx, query, date)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rosters []domain.DutyRoster
	for rows.Next() {
		var dr domain.DutyRoster
		var u domain.User
		var m domain.Mosque
		err := rows.Scan(
			&dr.ID, &dr.MosqueID, &dr.UserID, &dr.Duty, &dr.Prayer, &dr.DutyDate, &dr.Status,
			&u.ID, &u.Name, &u.Phone,
			&m.ID, &m.Name)
		if err != nil {
			return nil, err
		}
		dr.User = &u
		dr.Mosque = &m
		rosters = append(rosters, dr)
	}
	return rosters, nil
}

func (r *DutyRepository) UpdateRosterUser(ctx context.Context, id uuid.UUID, newUserID uuid.UUID, newStatus domain.DutyStatus) error {
	query := `UPDATE duty_rosters SET user_id = $1, status = $2 WHERE id = $3`
	_, err := r.pool.Exec(ctx, query, newUserID, newStatus, id)
	return err
}

func (r *DutyRepository) CreateSwap(ctx context.Context, swap *domain.DutySwap) error {
	query := `
		INSERT INTO duty_swaps (id, roster_id, to_user_id, status)
		VALUES ($1, $2, $3, $4)
	`
	_, err := r.pool.Exec(ctx, query, swap.ID, swap.RosterID, swap.ToUserID, swap.Status)
	return err
}

func (r *DutyRepository) GetSwapByID(ctx context.Context, id uuid.UUID) (*domain.DutySwap, error) {
	query := `
		SELECT ds.id, ds.roster_id, ds.to_user_id, ds.status,
		       dr.id, dr.mosque_id, dr.user_id, dr.duty, dr.prayer, dr.duty_date::text, dr.status,
		       u.id, u.name, u.phone
		FROM duty_swaps ds
		JOIN duty_rosters dr ON dr.id = ds.roster_id
		JOIN users u ON u.id = ds.to_user_id
		WHERE ds.id = $1
	`
	var ds domain.DutySwap
	var dr domain.DutyRoster
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&ds.ID, &ds.RosterID, &ds.ToUserID, &ds.Status,
		&dr.ID, &dr.MosqueID, &dr.UserID, &dr.Duty, &dr.Prayer, &dr.DutyDate, &dr.Status,
		&u.ID, &u.Name, &u.Phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	ds.Roster = &dr
	ds.ToUser = &u
	return &ds, nil
}

func (r *DutyRepository) GetPendingSwapByRosterID(ctx context.Context, rosterID uuid.UUID) (*domain.DutySwap, error) {
	query := `
		SELECT id, roster_id, to_user_id, status
		FROM duty_swaps
		WHERE roster_id = $1 AND status = 'pending'
	`
	var ds domain.DutySwap
	err := r.pool.QueryRow(ctx, query, rosterID).Scan(&ds.ID, &ds.RosterID, &ds.ToUserID, &ds.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &ds, nil
}

func (r *DutyRepository) UpdateSwapStatus(ctx context.Context, id uuid.UUID, status domain.SwapStatus) error {
	query := `UPDATE duty_swaps SET status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}

func (r *DutyRepository) ListSwapsByMosque(ctx context.Context, mosqueID uuid.UUID) ([]domain.DutySwap, error) {
	query := `
		SELECT ds.id, ds.roster_id, ds.to_user_id, ds.status,
		       dr.id, dr.mosque_id, dr.user_id, dr.duty, dr.prayer, dr.duty_date::text, dr.status,
		       fu.id, fu.name, fu.phone,
		       tu.id, tu.name, tu.phone
		FROM duty_swaps ds
		JOIN duty_rosters dr ON dr.id = ds.roster_id
		JOIN users fu ON fu.id = dr.user_id
		JOIN users tu ON tu.id = ds.to_user_id
		WHERE dr.mosque_id = $1
		ORDER BY dr.duty_date DESC, ds.id DESC
	`
	rows, err := r.pool.Query(ctx, query, mosqueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.DutySwap, 0)
	for rows.Next() {
		var ds domain.DutySwap
		var dr domain.DutyRoster
		var fromUser, toUser domain.User
		if err := rows.Scan(
			&ds.ID, &ds.RosterID, &ds.ToUserID, &ds.Status,
			&dr.ID, &dr.MosqueID, &dr.UserID, &dr.Duty, &dr.Prayer, &dr.DutyDate, &dr.Status,
			&fromUser.ID, &fromUser.Name, &fromUser.Phone,
			&toUser.ID, &toUser.Name, &toUser.Phone); err != nil {
			return nil, err
		}
		dr.User = &fromUser
		ds.Roster = &dr
		ds.ToUser = &toUser
		list = append(list, ds)
	}
	return list, nil
}
