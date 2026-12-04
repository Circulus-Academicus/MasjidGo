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

type DonationRepository struct {
	pool *pgxpool.Pool
}

func NewDonationRepository(pool *pgxpool.Pool) *DonationRepository {
	return &DonationRepository{pool: pool}
}

// Campaigns
func (r *DonationRepository) CreateCampaign(ctx context.Context, camp *domain.DonationCampaign) error {
	query := `
		INSERT INTO donation_campaigns (id, mosque_id, title, target_amount, collected_amount, status, cover_image_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, query,
		camp.ID, camp.MosqueID, camp.Title, camp.TargetAmount, camp.CollectedAmount, camp.Status, camp.CoverImageURL)
	return err
}

func (r *DonationRepository) GetCampaignByID(ctx context.Context, id uuid.UUID) (*domain.DonationCampaign, error) {
	query := `
		SELECT dc.id, dc.mosque_id, dc.title, dc.target_amount, dc.collected_amount, dc.status, dc.cover_image_url,
		       m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qris_ref, m.created_at
		FROM donation_campaigns dc
		JOIN mosques m ON m.id = dc.mosque_id
		WHERE dc.id = $1
	`
	var dc domain.DonationCampaign
	var m domain.Mosque
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&dc.ID, &dc.MosqueID, &dc.Title, &dc.TargetAmount, &dc.CollectedAmount, &dc.Status, &dc.CoverImageURL,
		&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	dc.Mosque = &m
	return &dc, nil
}

func (r *DonationRepository) ListCampaigns(ctx context.Context, mosqueID uuid.UUID) ([]domain.DonationCampaign, error) {
	query := `
		SELECT id, mosque_id, title, target_amount, collected_amount, status, cover_image_url
		FROM donation_campaigns
		WHERE mosque_id = $1
		ORDER BY status ASC, id DESC
	`
	rows, err := r.pool.Query(ctx, query, mosqueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.DonationCampaign
	for rows.Next() {
		var dc domain.DonationCampaign
		if err := rows.Scan(&dc.ID, &dc.MosqueID, &dc.Title, &dc.TargetAmount, &dc.CollectedAmount, &dc.Status, &dc.CoverImageURL); err != nil {
			return nil, err
		}
		list = append(list, dc)
	}
	return list, nil
}

func (r *DonationRepository) IncrementCollectedAmount(ctx context.Context, id uuid.UUID, amount int64) error {
	query := `
		UPDATE donation_campaigns
		SET collected_amount = collected_amount + $1
		WHERE id = $2
	`
	_, err := r.pool.Exec(ctx, query, amount, id)
	return err
}

func (r *DonationRepository) ListPublicCampaigns(ctx context.Context, limit, offset int) ([]domain.DonationCampaign, error) {
	if limit <= 0 {
		limit = 20
	}
	query := `
		SELECT dc.id, dc.mosque_id, dc.title, dc.target_amount, dc.collected_amount, dc.status, dc.cover_image_url,
		       m.id, m.name, m.slug, m.address, m.lat, m.lng, m.status, m.qris_ref, m.created_at
		FROM donation_campaigns dc
		JOIN mosques m ON m.id = dc.mosque_id
		WHERE dc.status = 'active' AND m.status = 'verified'
		ORDER BY dc.id DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.DonationCampaign, 0)
	for rows.Next() {
		var dc domain.DonationCampaign
		var m domain.Mosque
		if err := rows.Scan(
			&dc.ID, &dc.MosqueID, &dc.Title, &dc.TargetAmount, &dc.CollectedAmount, &dc.Status, &dc.CoverImageURL,
			&m.ID, &m.Name, &m.Slug, &m.Address, &m.Lat, &m.Lng, &m.Status, &m.QrisRef, &m.CreatedAt); err != nil {
			return nil, err
		}
		dc.Mosque = &m
		list = append(list, dc)
	}
	return list, nil
}

func (r *DonationRepository) UpdateCampaign(ctx context.Context, camp *domain.DonationCampaign) error {
	query := `
		UPDATE donation_campaigns
		SET title = $1, target_amount = $2, status = $3, cover_image_url = $4
		WHERE id = $5
	`
	_, err := r.pool.Exec(ctx, query, camp.Title, camp.TargetAmount, camp.Status, camp.CoverImageURL, camp.ID)
	return err
}

func (r *DonationRepository) ListMosqueDonations(ctx context.Context, mosqueID uuid.UUID, limit, offset int) ([]domain.Donation, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT d.id, d.campaign_id, d.user_id, d.amount, d.channel, d.status, d.idempotency_key, d.created_at, d.paid_at,
		       dc.id, dc.mosque_id, dc.title, dc.target_amount, dc.collected_amount, dc.status,
		       u.id, u.name, u.phone
		FROM donations d
		JOIN donation_campaigns dc ON dc.id = d.campaign_id
		LEFT JOIN users u ON u.id = d.user_id
		WHERE dc.mosque_id = $1
		ORDER BY d.created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.pool.Query(ctx, query, mosqueID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]domain.Donation, 0)
	for rows.Next() {
		var d domain.Donation
		var dc domain.DonationCampaign
		var uID *uuid.UUID
		var uName, uPhone *string
		if err := rows.Scan(
			&d.ID, &d.CampaignID, &d.UserID, &d.Amount, &d.Channel, &d.Status, &d.IdempotencyKey, &d.CreatedAt, &d.PaidAt,
			&dc.ID, &dc.MosqueID, &dc.Title, &dc.TargetAmount, &dc.CollectedAmount, &dc.Status,
			&uID, &uName, &uPhone); err != nil {
			return nil, err
		}
		d.Campaign = &dc
		if uID != nil && uName != nil && uPhone != nil {
			d.User = &domain.User{
				ID:    *uID,
				Name:  *uName,
				Phone: *uPhone,
			}
		}
		list = append(list, d)
	}
	return list, nil
}

// Donations
func (r *DonationRepository) CreateDonation(ctx context.Context, d *domain.Donation) error {
	query := `
		INSERT INTO donations (id, campaign_id, user_id, amount, channel, status, idempotency_key, created_at, paid_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.pool.Exec(ctx, query,
		d.ID, d.CampaignID, d.UserID, d.Amount, d.Channel, d.Status, d.IdempotencyKey, d.CreatedAt, d.PaidAt)
	return err
}

func (r *DonationRepository) GetDonationByID(ctx context.Context, id uuid.UUID) (*domain.Donation, error) {
	query := `
		SELECT d.id, d.campaign_id, d.user_id, d.amount, d.channel, d.status, d.idempotency_key, d.created_at, d.paid_at,
		       c.id, c.mosque_id, c.title, c.target_amount, c.collected_amount, c.status
		FROM donations d
		JOIN donation_campaigns c ON c.id = d.campaign_id
		WHERE d.id = $1
	`
	var d domain.Donation
	var c domain.DonationCampaign
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&d.ID, &d.CampaignID, &d.UserID, &d.Amount, &d.Channel, &d.Status, &d.IdempotencyKey, &d.CreatedAt, &d.PaidAt,
		&c.ID, &c.MosqueID, &c.Title, &c.TargetAmount, &c.CollectedAmount, &c.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	d.Campaign = &c
	return &d, nil
}

func (r *DonationRepository) GetDonationByIdempotencyKey(ctx context.Context, key string) (*domain.Donation, error) {
	query := `
		SELECT d.id, d.campaign_id, d.user_id, d.amount, d.channel, d.status, d.idempotency_key, d.created_at, d.paid_at,
		       c.id, c.mosque_id, c.title, c.target_amount, c.collected_amount, c.status
		FROM donations d
		JOIN donation_campaigns c ON c.id = d.campaign_id
		WHERE d.idempotency_key = $1
	`
	var d domain.Donation
	var c domain.DonationCampaign
	err := r.pool.QueryRow(ctx, query, key).Scan(
		&d.ID, &d.CampaignID, &d.UserID, &d.Amount, &d.Channel, &d.Status, &d.IdempotencyKey, &d.CreatedAt, &d.PaidAt,
		&c.ID, &c.MosqueID, &c.Title, &c.TargetAmount, &c.CollectedAmount, &c.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	d.Campaign = &c
	return &d, nil
}

func (r *DonationRepository) UpdateDonationPaid(ctx context.Context, id uuid.UUID, paidAt time.Time) error {
	query := `
		UPDATE donations
		SET status = 'paid', paid_at = $1
		WHERE id = $2 AND status = 'pending'
	`
	_, err := r.pool.Exec(ctx, query, paidAt, id)
	return err
}

func (r *DonationRepository) ListUserDonations(ctx context.Context, userID uuid.UUID) ([]domain.Donation, error) {
	query := `
		SELECT d.id, d.campaign_id, d.user_id, d.amount, d.channel, d.status, d.idempotency_key, d.created_at, d.paid_at,
		       c.id, c.mosque_id, c.title, c.target_amount, c.collected_amount, c.status,
		       m.id, m.name, m.slug
		FROM donations d
		JOIN donation_campaigns c ON c.id = d.campaign_id
		JOIN mosques m ON m.id = c.mosque_id
		WHERE d.user_id = $1
		ORDER BY d.created_at DESC
	`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.Donation
	for rows.Next() {
		var d domain.Donation
		var c domain.DonationCampaign
		var m domain.Mosque
		err := rows.Scan(
			&d.ID, &d.CampaignID, &d.UserID, &d.Amount, &d.Channel, &d.Status, &d.IdempotencyKey, &d.CreatedAt, &d.PaidAt,
			&c.ID, &c.MosqueID, &c.Title, &c.TargetAmount, &c.CollectedAmount, &c.Status,
			&m.ID, &m.Name, &m.Slug)
		if err != nil {
			return nil, err
		}
		c.Mosque = &m
		d.Campaign = &c
		list = append(list, d)
	}
	return list, nil
}

// Payment Transactions
func (r *DonationRepository) CreatePaymentTransaction(ctx context.Context, tx *domain.PaymentTransaction) error {
	query := `
		INSERT INTO payment_transactions (id, donation_id, gateway_provider, gateway_ref, gross_amount, fee_amount, net_amount)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.pool.Exec(ctx, query,
		tx.ID, tx.DonationID, tx.GatewayProvider, tx.GatewayRef, tx.GrossAmount, tx.FeeAmount, tx.NetAmount)
	return err
}

func (r *DonationRepository) GetPaymentTransactionByRef(ctx context.Context, provider, gatewayRef string) (*domain.PaymentTransaction, error) {
	query := `
		SELECT id, donation_id, gateway_provider, gateway_ref, gross_amount, fee_amount, net_amount
		FROM payment_transactions
		WHERE gateway_provider = $1 AND gateway_ref = $2
	`
	var tx domain.PaymentTransaction
	err := r.pool.QueryRow(ctx, query, provider, gatewayRef).Scan(
		&tx.ID, &tx.DonationID, &tx.GatewayProvider, &tx.GatewayRef, &tx.GrossAmount, &tx.FeeAmount, &tx.NetAmount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &tx, nil
}

func (r *DonationRepository) GetPaymentTransactionByID(ctx context.Context, id uuid.UUID) (*domain.PaymentTransaction, error) {
	query := `
		SELECT id, donation_id, gateway_provider, gateway_ref, gross_amount, fee_amount, net_amount
		FROM payment_transactions
		WHERE id = $1
	`
	var tx domain.PaymentTransaction
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&tx.ID, &tx.DonationID, &tx.GatewayProvider, &tx.GatewayRef, &tx.GrossAmount, &tx.FeeAmount, &tx.NetAmount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &tx, nil
}

func (r *DonationRepository) GetPaymentTransactionByDonationID(ctx context.Context, donationID uuid.UUID) (*domain.PaymentTransaction, error) {
	query := `
		SELECT id, donation_id, gateway_provider, gateway_ref, gross_amount, fee_amount, net_amount
		FROM payment_transactions
		WHERE donation_id = $1
	`
	var tx domain.PaymentTransaction
	err := r.pool.QueryRow(ctx, query, donationID).Scan(
		&tx.ID, &tx.DonationID, &tx.GatewayProvider, &tx.GatewayRef, &tx.GrossAmount, &tx.FeeAmount, &tx.NetAmount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &tx, nil
}

func (r *DonationRepository) ListPaymentTransactions(ctx context.Context, limit int, offset int) ([]domain.PaymentTransaction, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `
		SELECT id, donation_id, gateway_provider, gateway_ref, gross_amount, fee_amount, net_amount
		FROM payment_transactions
		ORDER BY id DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.PaymentTransaction
	for rows.Next() {
		var tx domain.PaymentTransaction
		err := rows.Scan(
			&tx.ID, &tx.DonationID, &tx.GatewayProvider, &tx.GatewayRef, &tx.GrossAmount, &tx.FeeAmount, &tx.NetAmount)
		if err != nil {
			return nil, err
		}
		list = append(list, tx)
	}
	return list, nil
}

func (r *DonationRepository) UpdatePaymentTransaction(ctx context.Context, id uuid.UUID, fee, net int64) error {
	query := `
		UPDATE payment_transactions
		SET fee_amount = $1, net_amount = $2
		WHERE id = $3
	`
	_, err := r.pool.Exec(ctx, query, fee, net, id)
	return err
}

// Webhook Events
func (r *DonationRepository) InsertWebhookEvent(ctx context.Context, event *domain.WebhookEvent) (bool, error) {
	query := `
		INSERT INTO webhook_events (id, provider, event_id, payload_hash, payload, process_status, received_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (provider, event_id) DO NOTHING
	`
	res, err := r.pool.Exec(ctx, query,
		event.ID, event.Provider, event.EventID, event.PayloadHash, event.Payload, event.ProcessStatus, event.ReceivedAt)
	if err != nil {
		return false, err
	}
	return res.RowsAffected() > 0, nil
}

func (r *DonationRepository) UpdateWebhookEventStatus(ctx context.Context, id uuid.UUID, status string) error {
	query := `UPDATE webhook_events SET process_status = $1 WHERE id = $2`
	_, err := r.pool.Exec(ctx, query, status, id)
	return err
}

func (r *DonationRepository) ListWebhookEvents(ctx context.Context, status, provider *string) ([]domain.WebhookEvent, error) {
	query := `
		SELECT id, provider, event_id, payload_hash, payload, process_status, received_at
		FROM webhook_events
		WHERE ($1::varchar IS NULL OR process_status = $1 OR ($1 = 'success' AND process_status = 'processed'))
		  AND ($2::varchar IS NULL OR provider = $2)
		ORDER BY received_at DESC
		LIMIT 100
	`
	rows, err := r.pool.Query(ctx, query, status, provider)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []domain.WebhookEvent
	for rows.Next() {
		var w domain.WebhookEvent
		if err := rows.Scan(&w.ID, &w.Provider, &w.EventID, &w.PayloadHash, &w.Payload, &w.ProcessStatus, &w.ReceivedAt); err != nil {
			return nil, err
		}
		list = append(list, w)
	}
	return list, nil
}

func (r *DonationRepository) GetWebhookEventByID(ctx context.Context, id uuid.UUID) (*domain.WebhookEvent, error) {
	query := `
		SELECT id, provider, event_id, payload_hash, payload, process_status, received_at
		FROM webhook_events
		WHERE id = $1
	`
	var w domain.WebhookEvent
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&w.ID, &w.Provider, &w.EventID, &w.PayloadHash, &w.Payload, &w.ProcessStatus, &w.ReceivedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return &w, nil
}
