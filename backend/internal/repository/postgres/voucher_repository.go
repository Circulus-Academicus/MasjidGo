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

type VoucherRepository struct {
	pool *pgxpool.Pool
}

func NewVoucherRepository(pool *pgxpool.Pool) *VoucherRepository {
	return &VoucherRepository{pool: pool}
}

// Campaigns
func (r *VoucherRepository) CreateCampaign(ctx context.Context, c *domain.VoucherCampaign) error {
	query := `
		INSERT INTO voucher_campaigns (id, mosque_id, event_id, title, sponsor_name, quota_total, quota_claimed, claim_opens_at, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.pool.Exec(ctx, query,
		c.ID, c.MosqueID, c.EventID, c.Title, c.SponsorName, c.QuotaTotal, c.QuotaClaimed, c.ClaimOpensAt, c.Status)
	return err
}

func (r *VoucherRepository) GetCampaignByID(ctx context.Context, id uuid.UUID) (*domain.VoucherCampaign, error) {
	query := `
		SELECT vc.id, COALESCE(vc.mosque_id, e.mosque_id), vc.event_id, vc.title, vc.sponsor_name, vc.quota_total, vc.quota_claimed, vc.claim_opens_at, vc.status,
		       e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status,
		       m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qris_ref, m.created_at
		FROM voucher_campaigns vc
		LEFT JOIN events e ON e.id = vc.event_id
		LEFT JOIN mosques m ON m.id = COALESCE(vc.mosque_id, e.mosque_id)
		WHERE vc.id = $1
	`
	var vc domain.VoucherCampaign
	var evID, evMosqueID *uuid.UUID
	var evTitle, evSpeaker, evStatus, evModStatus *string
	var evStartsAt *time.Time
	var evQuota *int
	var mID *uuid.UUID
	var mName, mSlug, mAddress, mStatus, mQrisRef *string
	var mLat, mLng *float64
	var mCreatedAt *time.Time

	err := r.pool.QueryRow(ctx, query, id).Scan(
		&vc.ID, &vc.MosqueID, &vc.EventID, &vc.Title, &vc.SponsorName, &vc.QuotaTotal, &vc.QuotaClaimed, &vc.ClaimOpensAt, &vc.Status,
		&evID, &evMosqueID, &evTitle, &evSpeaker, &evStartsAt, &evQuota, &evStatus, &evModStatus,
		&mID, &mName, &mSlug, &mAddress, &mLat, &mLng, &mStatus, &mQrisRef, &mCreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if evID != nil {
		vc.Event = &domain.Event{
			ID:               *evID,
			MosqueID:         *evMosqueID,
			Title:            *evTitle,
			Speaker:          *evSpeaker,
			StartsAt:         *evStartsAt,
			Quota:            *evQuota,
			Status:           domain.EventStatus(*evStatus),
			ModerationStatus: domain.ModerationStatus(*evModStatus),
		}
	}
	if mID != nil {
		vc.Mosque = &domain.Mosque{
			ID:        *mID,
			Name:      *mName,
			Slug:      *mSlug,
			Address:   *mAddress,
			Lat:       *mLat,
			Lng:       *mLng,
			Status:    domain.MosqueStatus(*mStatus),
			QrisRef:   mQrisRef,
			CreatedAt: *mCreatedAt,
		}
	}
	return &vc, nil
}

func (r *VoucherRepository) GetCampaignByEventID(ctx context.Context, eventID uuid.UUID) (*domain.VoucherCampaign, error) {
	query := `
		SELECT id, COALESCE(mosque_id, '00000000-0000-0000-0000-000000000000'::uuid), event_id, title, sponsor_name, quota_total, quota_claimed, claim_opens_at, status
		FROM voucher_campaigns
		WHERE event_id = $1
	`
	var vc domain.VoucherCampaign
	err := r.pool.QueryRow(ctx, query, eventID).Scan(
		&vc.ID, &vc.MosqueID, &vc.EventID, &vc.Title, &vc.SponsorName, &vc.QuotaTotal, &vc.QuotaClaimed, &vc.ClaimOpensAt, &vc.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &vc, nil
}

func (r *VoucherRepository) ListCampaignsByMosqueID(ctx context.Context, mosqueID uuid.UUID) ([]domain.VoucherCampaign, error) {
	return r.listCampaignsByMosqueID(ctx, mosqueID, false)
}

func (r *VoucherRepository) ListPublicCampaignsByMosqueID(ctx context.Context, mosqueID uuid.UUID) ([]domain.VoucherCampaign, error) {
	return r.listCampaignsByMosqueID(ctx, mosqueID, true)
}

func (r *VoucherRepository) listCampaignsByMosqueID(ctx context.Context, mosqueID uuid.UUID, verifiedOnly bool) ([]domain.VoucherCampaign, error) {
	query := `
		SELECT vc.id, COALESCE(vc.mosque_id, e.mosque_id), vc.event_id, vc.title, vc.sponsor_name, vc.quota_total, vc.quota_claimed, vc.claim_opens_at, vc.status,
		       e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status
		FROM voucher_campaigns vc
		LEFT JOIN events e ON e.id = vc.event_id
		JOIN mosques m ON m.id = COALESCE(vc.mosque_id, e.mosque_id)
		WHERE (vc.mosque_id = $1 OR e.mosque_id = $1)
	`
	if verifiedOnly {
		query += ` AND m.status = 'verified'`
	}
	query += ` ORDER BY vc.claim_opens_at DESC`
	rows, err := r.pool.Query(ctx, query, mosqueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.VoucherCampaign
	for rows.Next() {
		var vc domain.VoucherCampaign
		var evID, evMosqueID *uuid.UUID
		var evTitle, evSpeaker, evStatus, evModStatus *string
		var evStartsAt *time.Time
		var evQuota *int

		err := rows.Scan(
			&vc.ID, &vc.MosqueID, &vc.EventID, &vc.Title, &vc.SponsorName, &vc.QuotaTotal, &vc.QuotaClaimed, &vc.ClaimOpensAt, &vc.Status,
			&evID, &evMosqueID, &evTitle, &evSpeaker, &evStartsAt, &evQuota, &evStatus, &evModStatus)
		if err != nil {
			return nil, err
		}
		if evID != nil {
			vc.Event = &domain.Event{
				ID:               *evID,
				MosqueID:         *evMosqueID,
				Title:            *evTitle,
				Speaker:          *evSpeaker,
				StartsAt:         *evStartsAt,
				Quota:            *evQuota,
				Status:           domain.EventStatus(*evStatus),
				ModerationStatus: domain.ModerationStatus(*evModStatus),
			}
		}
		list = append(list, vc)
	}
	return list, nil
}

func (r *VoucherRepository) UpdateCampaign(ctx context.Context, camp *domain.VoucherCampaign) error {
	query := `
		UPDATE voucher_campaigns
		SET title = $1, sponsor_name = $2, quota_total = $3, claim_opens_at = $4, status = $5
		WHERE id = $6
	`
	_, err := r.pool.Exec(ctx, query,
		camp.Title, camp.SponsorName, camp.QuotaTotal, camp.ClaimOpensAt, camp.Status, camp.ID)
	return err
}

func (r *VoucherRepository) UpdateCampaignStatus(ctx context.Context, id uuid.UUID, status domain.CampaignStatus) error {
	query := `UPDATE voucher_campaigns SET status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}

func (r *VoucherRepository) IncrementQuotaClaimed(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE voucher_campaigns
		SET quota_claimed = quota_claimed + 1
		WHERE id = $1 AND quota_claimed < quota_total
	`
	res, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return domain.ErrQuotaExhausted
	}
	return nil
}

// Claims
func (r *VoucherRepository) CreateClaim(ctx context.Context, cl *domain.VoucherClaim) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Increment quota_claimed in campaign
	updateCamp := `
		UPDATE voucher_campaigns
		SET quota_claimed = quota_claimed + 1
		WHERE id = $1 AND quota_claimed < quota_total
	`
	res, err := tx.Exec(ctx, updateCamp, cl.CampaignID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return domain.ErrQuotaExhausted
	}

	insertClaim := `
		INSERT INTO voucher_claims (id, campaign_id, user_id, voucher_secret, status)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err = tx.Exec(ctx, insertClaim, cl.ID, cl.CampaignID, cl.UserID, cl.VoucherSecret, cl.Status)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *VoucherRepository) GetClaimByID(ctx context.Context, id uuid.UUID) (*domain.VoucherClaim, error) {
	query := `
		SELECT vc.id, vc.campaign_id, vc.user_id, vc.voucher_secret, vc.status, vc.redeemed_by, vc.redeemed_at,
		       camp.id, COALESCE(camp.mosque_id, e.mosque_id, '00000000-0000-0000-0000-000000000000'::uuid), camp.event_id, camp.title, camp.sponsor_name, camp.quota_total, camp.quota_claimed, camp.claim_opens_at, camp.status,
		       u.id, u.name, u.phone
		FROM voucher_claims vc
		JOIN voucher_campaigns camp ON camp.id = vc.campaign_id
		LEFT JOIN events e ON e.id = camp.event_id
		JOIN users u ON u.id = vc.user_id
		WHERE vc.id = $1
	`
	var cl domain.VoucherClaim
	var camp domain.VoucherCampaign
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&cl.ID, &cl.CampaignID, &cl.UserID, &cl.VoucherSecret, &cl.Status, &cl.RedeemedBy, &cl.RedeemedAt,
		&camp.ID, &camp.MosqueID, &camp.EventID, &camp.Title, &camp.SponsorName, &camp.QuotaTotal, &camp.QuotaClaimed, &camp.ClaimOpensAt, &camp.Status,
		&u.ID, &u.Name, &u.Phone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	cl.Campaign = &camp
	cl.User = &u
	return &cl, nil
}

func (r *VoucherRepository) GetClaimByUserAndCampaign(ctx context.Context, userID, campaignID uuid.UUID) (*domain.VoucherClaim, error) {
	query := `
		SELECT id, campaign_id, user_id, voucher_secret, status, redeemed_by, redeemed_at
		FROM voucher_claims
		WHERE campaign_id = $1 AND user_id = $2
	`
	var cl domain.VoucherClaim
	err := r.pool.QueryRow(ctx, query, campaignID, userID).Scan(
		&cl.ID, &cl.CampaignID, &cl.UserID, &cl.VoucherSecret, &cl.Status, &cl.RedeemedBy, &cl.RedeemedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &cl, nil
}

func (r *VoucherRepository) GetClaimByCampaignAndUser(ctx context.Context, campaignID, userID uuid.UUID) (*domain.VoucherClaim, error) {
	return r.GetClaimByUserAndCampaign(ctx, userID, campaignID)
}

func (r *VoucherRepository) GetClaimByEventAndUser(ctx context.Context, eventID, userID uuid.UUID) (*domain.VoucherClaim, error) {
	query := `
		SELECT cl.id, cl.campaign_id, cl.user_id, cl.voucher_secret, cl.status, cl.redeemed_by, cl.redeemed_at
		FROM voucher_claims cl
		JOIN voucher_campaigns camp ON camp.id = cl.campaign_id
		WHERE camp.event_id = $1 AND cl.user_id = $2
	`
	var cl domain.VoucherClaim
	err := r.pool.QueryRow(ctx, query, eventID, userID).Scan(
		&cl.ID, &cl.CampaignID, &cl.UserID, &cl.VoucherSecret, &cl.Status, &cl.RedeemedBy, &cl.RedeemedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &cl, nil
}

func (r *VoucherRepository) UpdateClaimRedeemed(ctx context.Context, id uuid.UUID, redeemedBy uuid.UUID, redeemedAt time.Time) error {
	query := `
		UPDATE voucher_claims
		SET status = 'redeemed', redeemed_by = $1, redeemed_at = $2
		WHERE id = $3 AND status = 'claimed'
	`
	_, err := r.pool.Exec(ctx, query, redeemedBy, redeemedAt, id)
	return err
}

func (r *VoucherRepository) ListClaimsByUser(ctx context.Context, userID uuid.UUID) ([]domain.VoucherClaim, error) {
	query := `
		SELECT vc.id, vc.campaign_id, vc.user_id, vc.voucher_secret, vc.status, vc.redeemed_by, vc.redeemed_at,
		       camp.id, COALESCE(camp.mosque_id, e.mosque_id, '00000000-0000-0000-0000-000000000000'::uuid), camp.event_id, camp.title, camp.sponsor_name, camp.quota_total, camp.quota_claimed, camp.claim_opens_at, camp.status,
		       e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status,
		       m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qris_ref, m.created_at
		FROM voucher_claims vc
		JOIN voucher_campaigns camp ON camp.id = vc.campaign_id
		LEFT JOIN events e ON e.id = camp.event_id
		LEFT JOIN mosques m ON m.id = COALESCE(camp.mosque_id, e.mosque_id)
		WHERE vc.user_id = $1
		ORDER BY camp.claim_opens_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var claims []domain.VoucherClaim
	for rows.Next() {
		var cl domain.VoucherClaim
		var camp domain.VoucherCampaign
		var evID, evMosqueID *uuid.UUID
		var evTitle, evSpeaker, evStatus, evModStatus *string
		var evStartsAt *time.Time
		var evQuota *int
		var mID *uuid.UUID
		var mName, mSlug, mAddress, mStatus, mQrisRef *string
		var mLat, mLng *float64
		var mCreatedAt *time.Time

		err := rows.Scan(
			&cl.ID, &cl.CampaignID, &cl.UserID, &cl.VoucherSecret, &cl.Status, &cl.RedeemedBy, &cl.RedeemedAt,
			&camp.ID, &camp.MosqueID, &camp.EventID, &camp.Title, &camp.SponsorName, &camp.QuotaTotal, &camp.QuotaClaimed, &camp.ClaimOpensAt, &camp.Status,
			&evID, &evMosqueID, &evTitle, &evSpeaker, &evStartsAt, &evQuota, &evStatus, &evModStatus,
			&mID, &mName, &mSlug, &mAddress, &mLat, &mLng, &mStatus, &mQrisRef, &mCreatedAt)
		if err != nil {
			return nil, err
		}
		if evID != nil {
			camp.Event = &domain.Event{
				ID:               *evID,
				MosqueID:         *evMosqueID,
				Title:            *evTitle,
				Speaker:          *evSpeaker,
				StartsAt:         *evStartsAt,
				Quota:            *evQuota,
				Status:           domain.EventStatus(*evStatus),
				ModerationStatus: domain.ModerationStatus(*evModStatus),
			}
		}
		if mID != nil {
			camp.Mosque = &domain.Mosque{
				ID:        *mID,
				Name:      *mName,
				Slug:      *mSlug,
				Address:   *mAddress,
				Lat:       *mLat,
				Lng:       *mLng,
				Status:    domain.MosqueStatus(*mStatus),
				QrisRef:   mQrisRef,
				CreatedAt: *mCreatedAt,
			}
		}
		cl.Campaign = &camp
		claims = append(claims, cl)
	}
	return claims, nil
}
