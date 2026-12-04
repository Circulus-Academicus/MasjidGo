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

type MosqueRepository struct {
	pool *pgxpool.Pool
}

func NewMosqueRepository(pool *pgxpool.Pool) *MosqueRepository {
	return &MosqueRepository{pool: pool}
}

func (r *MosqueRepository) Create(ctx context.Context, m *domain.Mosque, ownerID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	insertMosque := `
		INSERT INTO mosques (id, name, slug, address, lat, lng, status, qris_ref, cover_image_url, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err = tx.Exec(ctx, insertMosque,
		m.ID, m.Name, m.Slug, m.Address, m.Lat, m.Lng, m.Status, m.QrisRef, m.CoverImageURL, m.CreatedAt)
	if err != nil {
		return err
	}

	memberID, err := uuid.NewV7()
	if err != nil {
		return err
	}

	insertMember := `
		INSERT INTO mosque_members (id, mosque_id, user_id, member_role, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = tx.Exec(ctx, insertMember,
		memberID, m.ID, ownerID, domain.MemberRoleOwner, m.CreatedAt)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *MosqueRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Mosque, error) {
	query := `
		SELECT id, name, slug, address, lat, lng, status, qris_ref, cover_image_url, created_at
		FROM mosques
		WHERE id = $1
	`
	var m domain.Mosque
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CoverImageURL, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *MosqueRepository) GetBySlug(ctx context.Context, slug string) (*domain.Mosque, error) {
	query := `
		SELECT id, name, slug, address, lat, lng, status, qris_ref, cover_image_url, created_at
		FROM mosques
		WHERE slug = $1
	`
	var m domain.Mosque
	err := r.pool.QueryRow(ctx, query, slug).Scan(
		&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CoverImageURL, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *MosqueRepository) Update(ctx context.Context, m *domain.Mosque) error {
	query := `
		UPDATE mosques
		SET name = COALESCE($1, name),
		    address = COALESCE($2, address),
		    lat = COALESCE($3, lat),
		    lng = COALESCE($4, lng),
		    status = COALESCE($5, status),
		    qris_ref = COALESCE($6, qris_ref)
		WHERE id = $7
	`
	_, err := r.pool.Exec(ctx, query,
		m.Name, m.Address, m.Lat, m.Lng, m.Status, m.QrisRef, m.ID)
	return err
}

func (r *MosqueRepository) UpdateCoverImage(ctx context.Context, id uuid.UUID, coverImageURL string) error {
	query := `UPDATE mosques SET cover_image_url = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, coverImageURL, id)
	return err
}

func (r *MosqueRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.MosqueStatus) error {
	query := `UPDATE mosques SET status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}

func (r *MosqueRepository) List(ctx context.Context, filter domain.MosqueFilter) ([]domain.Mosque, error) {
	var sb strings.Builder
	var args []interface{}
	idx := 1

	hasGeo := filter.Lat != nil && filter.Lng != nil

	if hasGeo {
		sb.WriteString(fmt.Sprintf(`
			SELECT id, name, slug, address, lat, lng, status, qris_ref, cover_image_url, created_at,
			       earth_distance(ll_to_earth(lat, lng), ll_to_earth($%d, $%d)) AS dist
			FROM mosques
			WHERE 1=1
		`, idx, idx+1))
		args = append(args, *filter.Lat, *filter.Lng)
		idx += 2

		if filter.RadiusKM != nil && *filter.RadiusKM > 0 {
			maxDist := *filter.RadiusKM * 1000
			sb.WriteString(fmt.Sprintf(" AND earth_box(ll_to_earth($1, $2), $%d) @> ll_to_earth(lat, lng)", idx))
			args = append(args, maxDist)
			idx++
		}
	} else {
		sb.WriteString(`
			SELECT id, name, slug, address, lat, lng, status, qris_ref, cover_image_url, created_at, 0.0 AS dist
			FROM mosques
			WHERE 1=1
		`)
	}

	if filter.Search != nil && *filter.Search != "" {
		sb.WriteString(fmt.Sprintf(" AND (name ILIKE $%d OR address ILIKE $%d OR slug ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+*filter.Search+"%")
		idx++
	}

	if filter.Status != nil && *filter.Status != "" {
		sb.WriteString(fmt.Sprintf(" AND status = $%d", idx))
		args = append(args, *filter.Status)
		idx++
	}

	if hasGeo {
		sb.WriteString(" ORDER BY dist ASC")
	} else {
		sb.WriteString(" ORDER BY created_at DESC")
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	sb.WriteString(fmt.Sprintf(" LIMIT $%d OFFSET $%d", idx, idx+1))
	args = append(args, limit, filter.Offset)

	rows, err := r.pool.Query(ctx, sb.String(), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	mosques := make([]domain.Mosque, 0)
	for rows.Next() {
		var m domain.Mosque
		var dist float64
		err := rows.Scan(
			&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CoverImageURL, &m.CreatedAt, &dist)
		if err != nil {
			return nil, err
		}
		if hasGeo {
			m.Distance = &dist
		}
		mosques = append(mosques, m)
	}

	return mosques, nil
}

// Members
func (r *MosqueRepository) AddMember(ctx context.Context, member *domain.MosqueMember) error {
	query := `
		INSERT INTO mosque_members (id, mosque_id, user_id, member_role, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.pool.Exec(ctx, query,
		member.ID, member.MosqueID, member.UserID, member.MemberRole, member.CreatedAt)
	return err
}

func (r *MosqueRepository) RemoveMember(ctx context.Context, mosqueID, userID uuid.UUID) error {
	query := `DELETE FROM mosque_members WHERE mosque_id = $1 AND user_id = $2`
	_, err := r.pool.Exec(ctx, query, mosqueID, userID)
	return err
}

func (r *MosqueRepository) UpdateMemberRole(ctx context.Context, mosqueID, userID uuid.UUID, role domain.MemberRole) error {
	query := `UPDATE mosque_members SET member_role = $1 WHERE mosque_id = $2 AND user_id = $3`
	_, err := r.pool.Exec(ctx, query, role, mosqueID, userID)
	return err
}

func (r *MosqueRepository) GetMember(ctx context.Context, mosqueID, userID uuid.UUID) (*domain.MosqueMember, error) {
	query := `
		SELECT id, mosque_id, user_id, member_role, created_at
		FROM mosque_members
		WHERE mosque_id = $1 AND user_id = $2
	`
	var m domain.MosqueMember
	err := r.pool.QueryRow(ctx, query, mosqueID, userID).Scan(
		&m.ID, &m.MosqueID, &m.UserID, &m.MemberRole, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &m, nil
}

func (r *MosqueRepository) ListMembers(ctx context.Context, mosqueID uuid.UUID) ([]domain.MosqueMember, error) {
	query := `
		SELECT m.id, m.mosque_id, m.user_id, m.member_role, m.created_at,
		       u.id, u.phone, u.email, u.name, u.system_role
		FROM mosque_members m
		JOIN users u ON u.id = m.user_id
		WHERE m.mosque_id = $1
		ORDER BY m.created_at ASC
	`
	rows, err := r.pool.Query(ctx, query, mosqueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []domain.MosqueMember
	for rows.Next() {
		var m domain.MosqueMember
		var u domain.User
		err := rows.Scan(
			&m.ID, &m.MosqueID, &m.UserID, &m.MemberRole, &m.CreatedAt,
			&u.ID, &u.Phone, &u.Email, &u.Name, &u.SystemRole)
		if err != nil {
			return nil, err
		}
		m.User = &u
		members = append(members, m)
	}
	return members, nil
}

func (r *MosqueRepository) ListUserMosques(ctx context.Context, userID uuid.UUID) ([]domain.MosqueMember, error) {
	query := `
		SELECT mm.id, mm.mosque_id, mm.user_id, mm.member_role, mm.created_at,
		       m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qris_ref, m.cover_image_url, m.created_at
		FROM mosque_members mm
		JOIN mosques m ON m.id = mm.mosque_id
		WHERE mm.user_id = $1
		ORDER BY mm.created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []domain.MosqueMember
	for rows.Next() {
		var mm domain.MosqueMember
		var m domain.Mosque
		err := rows.Scan(
			&mm.ID, &mm.MosqueID, &mm.UserID, &mm.MemberRole, &mm.CreatedAt,
			&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CoverImageURL, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		mm.Mosque = &m
		members = append(members, mm)
	}
	return members, nil
}

// Verifications
func (r *MosqueRepository) UpsertVerification(ctx context.Context, v *domain.MosqueVerification) error {
	query := `
		INSERT INTO mosque_verifications (id, mosque_id, sk_document_url, dmi_number, status, reviewed_by, review_note, reviewed_at)
		VALUES ($1, $2, $3, $4, 'submitted', NULL, NULL, NULL)
		ON CONFLICT (mosque_id) DO UPDATE SET
			sk_document_url = EXCLUDED.sk_document_url,
			dmi_number = EXCLUDED.dmi_number,
			status = 'submitted',
			reviewed_by = NULL,
			review_note = NULL,
			reviewed_at = NULL
	`
	_, err := r.pool.Exec(ctx, query, v.ID, v.MosqueID, v.SkDocumentURL, v.DmiNumber)
	return err
}

func (r *MosqueRepository) GetVerificationByMosqueID(ctx context.Context, mosqueID uuid.UUID) (*domain.MosqueVerification, error) {
	query := `
		SELECT id, mosque_id, sk_document_url, dmi_number, status, reviewed_by, review_note, reviewed_at
		FROM mosque_verifications
		WHERE mosque_id = $1
	`
	var v domain.MosqueVerification
	err := r.pool.QueryRow(ctx, query, mosqueID).Scan(
		&v.ID, &v.MosqueID, &v.SkDocumentURL, &v.DmiNumber, &v.Status, &v.ReviewedBy, &v.ReviewNote, &v.ReviewedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &v, nil
}

func (r *MosqueRepository) GetVerificationByID(ctx context.Context, id uuid.UUID) (*domain.MosqueVerification, error) {
	query := `
		SELECT id, mosque_id, sk_document_url, dmi_number, status, reviewed_by, review_note, reviewed_at
		FROM mosque_verifications
		WHERE id = $1
	`
	var v domain.MosqueVerification
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&v.ID, &v.MosqueID, &v.SkDocumentURL, &v.DmiNumber, &v.Status, &v.ReviewedBy, &v.ReviewNote, &v.ReviewedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &v, nil
}

func (r *MosqueRepository) ListVerifications(ctx context.Context, status *domain.VerificationStatus) ([]domain.MosqueVerification, error) {
	query := `
		SELECT v.id, v.mosque_id, v.sk_document_url, v.dmi_number, v.status, v.reviewed_by, v.review_note, v.reviewed_at,
		       m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qris_ref, m.cover_image_url, m.created_at
		FROM mosque_verifications v
		JOIN mosques m ON m.id = v.mosque_id
		WHERE ($1::varchar IS NULL OR v.status = $1)
		ORDER BY m.created_at DESC
	`
	var statusStr *string
	if status != nil {
		s := string(*status)
		statusStr = &s
	}

	rows, err := r.pool.Query(ctx, query, statusStr)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var verifs []domain.MosqueVerification
	for rows.Next() {
		var v domain.MosqueVerification
		var m domain.Mosque
		err := rows.Scan(
			&v.ID, &v.MosqueID, &v.SkDocumentURL, &v.DmiNumber, &v.Status, &v.ReviewedBy, &v.ReviewNote, &v.ReviewedAt,
			&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CoverImageURL, &m.CreatedAt)
		if err != nil {
			return nil, err
		}
		v.Mosque = &m
		verifs = append(verifs, v)
	}
	return verifs, nil
}

func (r *MosqueRepository) UpdateVerificationStatus(ctx context.Context, id uuid.UUID, status domain.VerificationStatus, reviewerID uuid.UUID, note *string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	now := time.Now()
	query := `
		UPDATE mosque_verifications
		SET status = $1, reviewed_by = $2, review_note = $3, reviewed_at = $4
		WHERE id = $5
		RETURNING mosque_id
	`
	var mosqueID uuid.UUID
	err = tx.QueryRow(ctx, query, status, reviewerID, note, now, id).Scan(&mosqueID)
	if err != nil {
		return err
	}

	mosqueStatus := domain.MosqueStatusPending
	if status == domain.VerificationStatusApproved {
		mosqueStatus = domain.MosqueStatusVerified
	}

	updateMosqueQuery := `UPDATE mosques SET status = $1 WHERE id = $2`
	_, err = tx.Exec(ctx, updateMosqueQuery, mosqueStatus, mosqueID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
