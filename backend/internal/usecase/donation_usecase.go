package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/config"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	"github.com/kelompok-k04/masjidgo-backend/pkg/captcha"
	"github.com/kelompok-k04/masjidgo-backend/pkg/xendit"
)

type DonationUsecase struct {
	donationRepo domain.DonationRepository
	ledgerRepo   domain.LedgerRepository
	cfg          *config.Config
	xenditClient *xendit.Client
}

func NewDonationUsecase(
	donationRepo domain.DonationRepository,
	ledgerRepo domain.LedgerRepository,
	cfg *config.Config,
) *DonationUsecase {
	return &DonationUsecase{
		donationRepo: donationRepo,
		ledgerRepo:   ledgerRepo,
		cfg:          cfg,
	}
}

func (u *DonationUsecase) SetXenditClient(c *xendit.Client) {
	u.xenditClient = c
}

func (u *DonationUsecase) CreateDonation(ctx context.Context, userID *uuid.UUID, idempotencyKey string, req *domain.CreateDonationRequest) (*domain.CreateDonationResponse, error) {
	// For anonymous donations, verify CAPTCHA
	if userID == nil {
		if err := captcha.VerifyToken(req.CaptchaToken); err != nil {
			return nil, err
		}
	}

	// Check idempotency key first
	existing, _ := u.donationRepo.GetDonationByIdempotencyKey(ctx, idempotencyKey)
	if existing != nil {
		gatewayRef := existing.ID.String()
		qr := fmt.Sprintf("qris://xendit.co/qr/%s", existing.ID)
		if tx, err := u.donationRepo.GetPaymentTransactionByDonationID(ctx, existing.ID); err == nil && tx != nil {
			gatewayRef = tx.GatewayRef
		}
		return &domain.CreateDonationResponse{
			DonationID: existing.ID,
			Amount:     existing.Amount,
			Channel:    existing.Channel,
			Status:     existing.Status,
			QRString:   &qr,
			GatewayRef: gatewayRef,
		}, nil
	}

	donationID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	donation := &domain.Donation{
		ID:             donationID,
		CampaignID:     req.CampaignID,
		UserID:         userID,
		Amount:         req.Amount,
		Channel:        req.Channel,
		Status:         domain.DonationStatusPending,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      time.Now().UTC(),
	}

	if err := u.donationRepo.CreateDonation(ctx, donation); err != nil {
		return nil, err
	}

	// Create initial pending payment_transaction
	payTxID, _ := uuid.NewV7()
	fee := int64(float64(req.Amount) * 0.007) // 0.7% MDR simulation
	net := req.Amount - fee

	var qrString string
	var gatewayRef string
	var providerName string

	providerName = "xendit"
	gatewayRef = donationID.String()

	if u.cfg.XenditSecretKey != "" || u.xenditClient != nil {
		client := u.xenditClient
		if client == nil {
			client = xendit.NewClient(u.cfg.XenditSecretKey)
		}

		qrResp, err := client.CreateQRCode(ctx, gatewayRef, req.Amount)
		if err != nil {
			return nil, domain.NewAppError(502, "PAYMENT_GATEWAY_ERROR", "Gagal membuat kode QRIS melalui Xendit", err.Error())
		}
		qrString = qrResp.QRString
		if qrResp.ID != "" {
			gatewayRef = qrResp.ID
		}
	} else {
		qrString = fmt.Sprintf("qris://xendit.co/qr/%s", donationID)
	}

	payTx := &domain.PaymentTransaction{
		ID:              payTxID,
		DonationID:      donationID,
		GatewayProvider: providerName,
		GatewayRef:      gatewayRef,
		GrossAmount:     req.Amount,
		FeeAmount:       fee,
		NetAmount:       net,
	}
	_ = u.donationRepo.CreatePaymentTransaction(ctx, payTx)

	return &domain.CreateDonationResponse{
		DonationID: donationID,
		Amount:     donation.Amount,
		Channel:    donation.Channel,
		Status:     donation.Status,
		QRString:   &qrString,
		GatewayRef: gatewayRef,
	}, nil
}

func (u *DonationUsecase) GetDonation(ctx context.Context, id uuid.UUID) (*domain.Donation, error) {
	return u.donationRepo.GetDonationByID(ctx, id)
}

func (u *DonationUsecase) GetDonationByIdempotencyKey(ctx context.Context, key string) (*domain.Donation, error) {
	return u.donationRepo.GetDonationByIdempotencyKey(ctx, key)
}

func (u *DonationUsecase) ListUserDonations(ctx context.Context, userID uuid.UUID) ([]domain.Donation, error) {
	return u.donationRepo.ListUserDonations(ctx, userID)
}

func (u *DonationUsecase) CreateCampaign(ctx context.Context, mosqueID uuid.UUID, req *domain.CreateDonationCampaignRequest) (*domain.DonationCampaign, error) {
	campID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	camp := &domain.DonationCampaign{
		ID:              campID,
		MosqueID:        mosqueID,
		Title:           req.Title,
		TargetAmount:    req.TargetAmount,
		CollectedAmount: 0,
		Status:          domain.DonationCampaignStatusActive,
	}

	if err := u.donationRepo.CreateCampaign(ctx, camp); err != nil {
		return nil, err
	}

	return camp, nil
}

func (u *DonationUsecase) ListCampaigns(ctx context.Context, mosqueID uuid.UUID) ([]domain.DonationCampaign, error) {
	return u.donationRepo.ListCampaigns(ctx, mosqueID)
}

func (u *DonationUsecase) GetCampaign(ctx context.Context, id uuid.UUID) (*domain.DonationCampaign, error) {
	return u.donationRepo.GetCampaignByID(ctx, id)
}

// HandlePaymentWebhook processes incoming payment webhook
func (u *DonationUsecase) HandlePaymentWebhook(ctx context.Context, rawBody []byte, signature, callbackToken, providerHeader, eventIDHeader string) (bool, error) {
	// 1. Verify Xendit x-callback-token if configured or active
	isXenditMode := strings.ToLower(u.cfg.PaymentProvider) == "xendit"
	if isXenditMode {
		if u.cfg.XenditWebhookToken != "" {
			if callbackToken == "" || callbackToken != u.cfg.XenditWebhookToken {
				return false, domain.NewAppError(401, "INVALID_CALLBACK_TOKEN", "Token callback Xendit tidak valid")
			}
		}
	} else if callbackToken != "" && u.cfg.XenditWebhookToken != "" {
		if callbackToken != u.cfg.XenditWebhookToken {
			return false, domain.NewAppError(401, "INVALID_CALLBACK_TOKEN", "Token callback Xendit tidak valid")
		}
	}

	// 2. Verify webhook HMAC signature if secret configured
	if u.cfg.JWTSecret != "" && signature != "" {
		mac := hmac.New(sha256.New, []byte(u.cfg.JWTSecret))
		mac.Write(rawBody)
		expectedMAC := hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(signature), []byte(expectedMAC)) {
			// Mock secret fallback for development
			mockMac := hmac.New(sha256.New, []byte("masjidgo-payment-secret"))
			mockMac.Write(rawBody)
			if !hmac.Equal([]byte(signature), []byte(hex.EncodeToString(mockMac.Sum(nil)))) {
				return false, domain.NewAppError(401, "INVALID_SIGNATURE", "Tanda tangan webhook HMAC tidak valid")
			}
		}
	}

	// 3. Compute payload SHA-256 hash for deduplication
	hash := sha256.Sum256(rawBody)
	payloadHash := hex.EncodeToString(hash[:])

	var payload map[string]interface{}
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return false, domain.NewAppError(400, "INVALID_JSON", "Format body webhook tidak valid")
	}

	provider := providerHeader
	if provider == "" {
		if p, ok := payload["provider"].(string); ok && p != "" {
			provider = p
		} else {
			provider = "xendit"
		}
	}

	eventID := eventIDHeader
	if eventID == "" {
		if eID, ok := payload["event_id"].(string); ok && eID != "" {
			eventID = eID
		} else if id, ok := payload["id"].(string); ok && id != "" {
			eventID = id
		} else if data, ok := payload["data"].(map[string]interface{}); ok {
			if id, ok := data["id"].(string); ok && id != "" {
				eventID = id
			}
		}
		if eventID == "" {
			eventID = payloadHash[:16]
		}
	}

	webhookEventID, err := uuid.NewV7()
	if err != nil {
		return false, err
	}

	webhookEvent := &domain.WebhookEvent{
		ID:            webhookEventID,
		Provider:      provider,
		EventID:       eventID,
		PayloadHash:   payloadHash,
		Payload:       json.RawMessage(rawBody),
		ProcessStatus: "received",
		ReceivedAt:    time.Now().UTC(),
	}

	// 4. Save to webhook_events ON CONFLICT (provider, event_id) DO NOTHING
	isNew, err := u.donationRepo.InsertWebhookEvent(ctx, webhookEvent)
	if err != nil {
		return false, err
	}

	// If duplicate, immediately return
	if !isNew {
		return false, nil
	}

	// 5. If new, process settlement immediately and update mosque ledger
	go func(ev *domain.WebhookEvent, p map[string]interface{}) {
		bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = u.ProcessWebhookSettlement(bgCtx, ev, p)
	}(webhookEvent, payload)

	return true, nil
}

// ExtractGatewayRef extracts the reference or gateway tracking id from various payload schemas
func ExtractGatewayRef(payload map[string]interface{}) string {
	if data, ok := payload["data"].(map[string]interface{}); ok {
		if ref, ok := data["reference_id"].(string); ok && ref != "" {
			return ref
		}
		if ref, ok := data["gateway_ref"].(string); ok && ref != "" {
			return ref
		}
		if ref, ok := data["external_id"].(string); ok && ref != "" {
			return ref
		}
		if ref, ok := data["qr_id"].(string); ok && ref != "" {
			return ref
		}
		if ref, ok := data["payment_request_id"].(string); ok && ref != "" {
			return ref
		}
		if ref, ok := data["id"].(string); ok && ref != "" {
			return ref
		}
	}

	if qrCode, ok := payload["qr_code"].(map[string]interface{}); ok {
		if ref, ok := qrCode["reference_id"].(string); ok && ref != "" {
			return ref
		}
		if ref, ok := qrCode["external_id"].(string); ok && ref != "" {
			return ref
		}
		if ref, ok := qrCode["id"].(string); ok && ref != "" {
			return ref
		}
	}

	if ref, ok := payload["gateway_ref"].(string); ok && ref != "" {
		return ref
	}
	if ref, ok := payload["reference_id"].(string); ok && ref != "" {
		return ref
	}
	if ref, ok := payload["external_id"].(string); ok && ref != "" {
		return ref
	}
	if id, ok := payload["id"].(string); ok && id != "" {
		return id
	}

	return ""
}

// ProcessWebhookSettlement settles payment, donation, and ledger directly
func (u *DonationUsecase) ProcessWebhookSettlement(ctx context.Context, ev *domain.WebhookEvent, payload map[string]interface{}) error {
	gatewayRef := ExtractGatewayRef(payload)
	if gatewayRef == "" {
		_ = u.donationRepo.UpdateWebhookEventStatus(ctx, ev.ID, "failed")
		return errors.New("gateway_ref not found in webhook payload")
	}

	payTx, err := u.donationRepo.GetPaymentTransactionByRef(ctx, ev.Provider, gatewayRef)
	if err != nil {
		if ev.Provider != "xendit" {
			if tx, err2 := u.donationRepo.GetPaymentTransactionByRef(ctx, "xendit", gatewayRef); err2 == nil {
				payTx = tx
				err = nil
			}
		}
		if err != nil {
			if donUUID, parseErr := uuid.Parse(gatewayRef); parseErr == nil {
				if tx, err2 := u.donationRepo.GetPaymentTransactionByDonationID(ctx, donUUID); err2 == nil {
					payTx = tx
					err = nil
				}
			}
		}
	}
	if err != nil {
		_ = u.donationRepo.UpdateWebhookEventStatus(ctx, ev.ID, "failed")
		return err
	}

	donation, err := u.donationRepo.GetDonationByID(ctx, payTx.DonationID)
	if err != nil {
		_ = u.donationRepo.UpdateWebhookEventStatus(ctx, ev.ID, "failed")
		return err
	}

	statusStr := ""
	if s, ok := payload["status"].(string); ok {
		statusStr = strings.ToUpper(s)
	}
	if statusStr == "" {
		if data, ok := payload["data"].(map[string]interface{}); ok {
			if s, ok := data["status"].(string); ok {
				statusStr = strings.ToUpper(s)
			}
		}
	}

	if statusStr == "FAILED" || statusStr == "EXPIRED" {
		_ = u.donationRepo.UpdateWebhookEventStatus(ctx, ev.ID, "processed")
		return nil
	}

	if donation.Status == domain.DonationStatusPaid {
		_ = u.donationRepo.UpdateWebhookEventStatus(ctx, ev.ID, "processed")
		return nil
	}

	// Update fee and net if provided
	feeAmount := payTx.FeeAmount
	netAmount := payTx.NetAmount
	if fee, ok := payload["fee_amount"].(float64); ok {
		feeAmount = int64(fee)
		netAmount = payTx.GrossAmount - feeAmount
	}

	if err := u.settleDonation(ctx, donation, payTx, ev.Provider, gatewayRef, feeAmount, netAmount); err != nil {
		_ = u.donationRepo.UpdateWebhookEventStatus(ctx, ev.ID, "failed")
		return err
	}

	_ = u.donationRepo.UpdateWebhookEventStatus(ctx, ev.ID, "processed")
	return nil
}

// settleDonation marks a pending donation as paid, updates campaign collected amount,
// and creates an append-only kas masuk entry in ledger_entries.
func (u *DonationUsecase) settleDonation(
	ctx context.Context,
	donation *domain.Donation,
	payTx *domain.PaymentTransaction,
	provider, gatewayRef string,
	feeAmount, netAmount int64,
) error {
	if donation.Status == domain.DonationStatusPaid {
		return nil
	}

	now := time.Now().UTC()
	if err := u.donationRepo.UpdateDonationPaid(ctx, donation.ID, now); err != nil {
		return err
	}
	donation.Status = domain.DonationStatusPaid
	donation.PaidAt = &now

	if payTx != nil {
		_ = u.donationRepo.UpdatePaymentTransaction(ctx, payTx.ID, feeAmount, netAmount)
	}

	_ = u.donationRepo.IncrementCollectedAmount(ctx, donation.CampaignID, donation.Amount)

	systemUserID, err := uuid.Parse(u.cfg.SystemUserID)
	if err != nil {
		systemUserID = uuid.MustParse(config.DefaultSystemUserID)
	}

	ledgerID, _ := uuid.NewV7()
	mosqueID := uuid.Nil
	if donation.Campaign != nil {
		mosqueID = donation.Campaign.MosqueID
	} else {
		camp, err := u.donationRepo.GetCampaignByID(ctx, donation.CampaignID)
		if err == nil && camp != nil {
			mosqueID = camp.MosqueID
		}
	}

	if mosqueID != uuid.Nil {
		entry := &domain.LedgerEntry{
			ID:         ledgerID,
			MosqueID:   mosqueID,
			Direction:  domain.LedgerDirectionIn,
			Source:     domain.LedgerSourceDonation,
			Amount:     netAmount,
			DonationID: &donation.ID,
			CreatedBy:  systemUserID,
			EntryDate:  now.Format("2006-01-02"),
			Note:       fmt.Sprintf("Donasi online via %s (Ref: %s)", provider, gatewayRef),
		}
		_ = u.ledgerRepo.CreateEntry(ctx, entry)
	}

	return nil
}

// SimulateDonation simulates payment for a pending donation in Xendit Test Mode or mock mode.
func (u *DonationUsecase) SimulateDonation(ctx context.Context, donationID uuid.UUID) (*domain.Donation, error) {
	isTestMode := strings.HasPrefix(u.cfg.XenditSecretKey, "xnd_development_") ||
		strings.ToLower(u.cfg.AppEnv) != "production"
	if !isTestMode {
		return nil, domain.NewAppError(403, "SIMULATION_DISABLED", "Simulasi pembayaran hanya aktif pada mode test atau non-production")
	}

	donation, err := u.donationRepo.GetDonationByID(ctx, donationID)
	if err != nil {
		return nil, err
	}

	if donation.Status == domain.DonationStatusPaid {
		return donation, nil
	}

	payTx, _ := u.donationRepo.GetPaymentTransactionByDonationID(ctx, donation.ID)
	providerRef := ""
	provider := "xendit"
	feeAmount := int64(float64(donation.Amount) * 0.007)
	netAmount := donation.Amount - feeAmount
	if payTx != nil {
		providerRef = payTx.GatewayRef
		if payTx.GatewayProvider != "" {
			provider = payTx.GatewayProvider
		}
		feeAmount = payTx.FeeAmount
		netAmount = payTx.NetAmount
	}

	if strings.HasPrefix(providerRef, "qr_") || strings.HasPrefix(providerRef, "pr-") {
		client := u.xenditClient
		if client == nil && u.cfg.XenditSecretKey != "" {
			client = xendit.NewClient(u.cfg.XenditSecretKey)
		}
		if client == nil {
			return nil, domain.NewAppError(500, "PAYMENT_GATEWAY_ERROR", "Xendit secret key belum dikonfigurasi")
		}

		if strings.HasPrefix(providerRef, "qr_") {
			if err := client.SimulateQRPayment(ctx, providerRef, donation.Amount); err != nil {
				return nil, domain.NewAppError(502, "PAYMENT_GATEWAY_ERROR", "Gagal mensimulasikan pembayaran QRIS Xendit", err.Error())
			}
		} else {
			if err := client.SimulatePaymentRequest(ctx, providerRef, donation.Amount); err != nil {
				return nil, domain.NewAppError(502, "PAYMENT_GATEWAY_ERROR", "Gagal mensimulasikan payment request Xendit", err.Error())
			}
		}

		return donation, nil
	}

	// Mock mode: langsung tandai donasi sebagai paid dan catat pemasukan ke kas masjid
	if providerRef == "" {
		providerRef = donation.ID.String()
	}
	if err := u.settleDonation(ctx, donation, payTx, provider, providerRef, feeAmount, netAmount); err != nil {
		return nil, err
	}

	return donation, nil
}
