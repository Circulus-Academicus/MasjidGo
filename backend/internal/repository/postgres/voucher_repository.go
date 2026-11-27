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
		INSERT INTO voucher_campaigns (id, event_id, sponsor_name, quota_total, quota_claimed, claim_opens_at, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, query,
		c.ID, c.EventID, c.SponsorName, c.QuotaTotal, c.QuotaClaimed, c.ClaimOpensAt, c.Status)
	return err
}

func (r *VoucherRepository) GetCampaignByID(ctx context.Context, id uuid.UUID) (*domain.VoucherCampaign, error) {
	query := `
		SELECT vc.id, vc.event_id, vc.sponsor_name, vc.quota_total, vc.quota_claimed, vc.claim_opens_at, vc.status,
		       e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status
		FROM voucher_campaigns vc
		JOIN events e ON e.id = vc.event_id
		WHERE vc.id = $1
	`
	var vc domain.VoucherCampaign
	var e domain.Event
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&vc.ID, &vc.EventID, &vc.SponsorName, &vc.QuotaTotal, &vc.QuotaClaimed, &vc.ClaimOpensAt, &vc.Status,
		&e.ID, &e.MosqueID, &e.Title, &e.Speaker, &e.StartsAt, &e.Quota, &e.Status, &e.ModerationStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	vc.Event = &e
	return &vc, nil
}

func (r *VoucherRepository) GetCampaignByEventID(ctx context.Context, eventID uuid.UUID) (*domain.VoucherCampaign, error) {
	query := `
		SELECT id, event_id, sponsor_name, quota_total, quota_claimed, claim_opens_at, status
		FROM voucher_campaigns
		WHERE event_id = $1
	`
	var vc domain.VoucherCampaign
	err := r.pool.QueryRow(ctx, query, eventID).Scan(
		&vc.ID, &vc.EventID, &vc.SponsorName, &vc.QuotaTotal, &vc.QuotaClaimed, &vc.ClaimOpensAt, &vc.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &vc, nil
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
		       camp.id, camp.event_id, camp.sponsor_name, camp.quota_total, camp.quota_claimed, camp.claim_opens_at, camp.status,
		       u.id, u.name, u.phone
		FROM voucher_claims vc
		JOIN voucher_campaigns camp ON camp.id = vc.campaign_id
		JOIN users u ON u.id = vc.user_id
		WHERE vc.id = $1
	`
	var cl domain.VoucherClaim
	var camp domain.VoucherCampaign
	var u domain.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&cl.ID, &cl.CampaignID, &cl.UserID, &cl.VoucherSecret, &cl.Status, &cl.RedeemedBy, &cl.RedeemedAt,
		&camp.ID, &camp.EventID, &camp.SponsorName, &camp.QuotaTotal, &camp.QuotaClaimed, &camp.ClaimOpensAt, &camp.Status,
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
		       camp.id, camp.event_id, camp.sponsor_name, camp.quota_total, camp.quota_claimed, camp.claim_opens_at, camp.status,
		       e.id, e.mosque_id, e.title, e.speaker, e.starts_at, e.quota, e.status, e.moderation_status
		FROM voucher_claims vc
		JOIN voucher_campaigns camp ON camp.id = vc.campaign_id
		JOIN events e ON e.id = camp.event_id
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
		var e domain.Event
		err := rows.Scan(
			&cl.ID, &cl.CampaignID, &cl.UserID, &cl.VoucherSecret, &cl.Status, &cl.RedeemedBy, &cl.RedeemedAt,
			&camp.ID, &camp.EventID, &camp.SponsorName, &camp.QuotaTotal, &camp.QuotaClaimed, &camp.ClaimOpensAt, &camp.Status,
			&e.ID, &e.MosqueID, &e.Title, &e.Speaker, &e.StartsAt, &e.Quota, &e.Status, &e.ModerationStatus)
		if err != nil {
			return nil, err
		}
		camp.Event = &e
		cl.Campaign = &camp
		claims = append(claims, cl)
	}
	return claims, nil
}
