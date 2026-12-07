package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/google/uuid"
	"github.com/kelompok-k04/masjidgo-backend/config"
	"github.com/kelompok-k04/masjidgo-backend/internal/delivery/http/handler"
	"github.com/kelompok-k04/masjidgo-backend/internal/delivery/http/middleware"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	pgRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/postgres"
	redisRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/redis"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/excel"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
)

func setupTestApp(t *testing.T) (*fiber.App, *pgRepo.DB, *redisRepo.RedisClient, *middleware.JWTManager) {
	t.Setenv("PORT", "8080")
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "5433") // Test port mapping to container
	t.Setenv("DB_USER", "appuser")
	t.Setenv("DB_PASSWORD", "secretpassword")
	t.Setenv("DB_NAME", "appdb")
	t.Setenv("REDIS_HOST", "127.0.0.1")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("JWT_SECRET", "test-secret-key-32bytes-secure-masjidgo")
	t.Setenv("CAPTCHA_ENABLED", "true")

	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	db, err := pgRepo.NewPostgresPool(cfg)
	if err != nil {
		t.Skipf("skipping api test, postgres not reachable: %v", err)
	}

	rClient, err := redisRepo.NewRedisClient(cfg)
	if err != nil {
		t.Skipf("skipping api test, redis not reachable: %v", err)
	}

	_ = rClient.Client().FlushDB(context.Background()).Err()

	userRepo := pgRepo.NewUserRepository(db.Pool)
	mosqueRepo := pgRepo.NewMosqueRepository(db.Pool)
	dutyRepo := pgRepo.NewDutyRepository(db.Pool)
	eventRepo := pgRepo.NewEventRepository(db.Pool)
	voucherRepo := pgRepo.NewVoucherRepository(db.Pool)
	donationRepo := pgRepo.NewDonationRepository(db.Pool)
	ledgerRepo := pgRepo.NewLedgerRepository(db.Pool)
	notifRepo := pgRepo.NewNotificationRepository(db.Pool)

	jwtManager := middleware.NewJWTManager(cfg, rClient)
	captchaMiddleware := middleware.CaptchaMiddleware()

	authUc := usecase.NewAuthUsecase(userRepo, mosqueRepo, jwtManager, rClient, cfg)
	mosqueUc := usecase.NewMosqueUsecase(mosqueRepo, userRepo)
	dutyUc := usecase.NewDutyUsecase(dutyRepo, mosqueRepo)
	eventUc := usecase.NewEventUsecase(eventRepo, mosqueRepo, rClient)
	voucherUc := usecase.NewVoucherUsecase(voucherRepo, eventRepo, mosqueRepo, rClient)
	scannerUc := usecase.NewScannerUsecase(eventRepo, voucherRepo, userRepo, rClient, mosqueRepo)
	ledgerUc := usecase.NewLedgerUsecase(ledgerRepo, mosqueRepo)
	notifUc := usecase.NewNotificationUsecase(notifRepo, dutyRepo)
	donationUc := usecase.NewDonationUsecase(donationRepo, ledgerRepo, cfg)
	adminUc := usecase.NewAdminUsecase(mosqueRepo, donationRepo, donationUc, notifRepo, eventRepo, userRepo)

	authHandler := handler.NewAuthHandler(authUc)
	mosqueHandler := handler.NewMosqueHandler(mosqueUc)
	dutyHandler := handler.NewDutyHandler(dutyUc)
	eventHandler := handler.NewEventHandler(eventUc)
	voucherHandler := handler.NewVoucherHandler(voucherUc)
	scannerHandler := handler.NewScannerHandler(scannerUc)
	ledgerHandler := handler.NewLedgerHandler(ledgerUc)
	notifHandler := handler.NewNotificationHandler(notifUc)
	donationHandler := handler.NewDonationHandler(donationUc, donationRepo, mosqueRepo)
	adminHandler := handler.NewAdminHandler(adminUc)
	prayerHandler := handler.NewPrayerHandler(mosqueRepo, eventRepo)

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.CustomErrorHandler,
	})
	app.Use(recover.New())

	api := app.Group("/api/v1")

	// Auth
	auth := api.Group("/auth")
	auth.Post("/register", captchaMiddleware, authHandler.Register)
	auth.Get("/verify-email", authHandler.VerifyEmail)
	auth.Post("/verify-email", authHandler.VerifyEmail)
	auth.Post("/resend-verification", captchaMiddleware, authHandler.ResendVerification)
	auth.Post("/login", captchaMiddleware, authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)
	auth.Post("/logout", authHandler.Logout)

	// Me
	me := api.Group("/me", jwtManager.Protected())
	me.Get("/", authHandler.GetMe)
	me.Patch("/", authHandler.UpdateMe)
	me.Put("/password", authHandler.ChangePassword)
	me.Get("/mosques", authHandler.GetMeMosques)
	me.Get("/tickets", eventHandler.GetMeTickets)
	me.Get("/vouchers", voucherHandler.GetMeVouchers)
	me.Get("/donations", donationHandler.ListUserDonations)
	me.Get("/notifications", notifHandler.GetNotifications)
	me.Patch("/notifications/:id/read", notifHandler.MarkAsRead)
	me.Post("/notifications/read-all", notifHandler.MarkAllAsRead)

	// Public
	api.Get("/prayer-times", prayerHandler.GetPrayerTimes)
	api.Get("/qibla", prayerHandler.GetQiblaDirection)
	api.Get("/dzikir", prayerHandler.GetDzikir)
	api.Get("/feed", prayerHandler.GetHyperlocalFeed)
	api.Get("/mosques", mosqueHandler.ListMosques)
	api.Get("/mosques/:id", jwtManager.OptionalAuth(), mosqueHandler.GetMosque)
	api.Get("/events", jwtManager.OptionalAuth(), eventHandler.ListEvents)
	api.Get("/events/:id", jwtManager.OptionalAuth(), eventHandler.GetEvent)
	api.Get("/donations/by-key/:idempotency_key", donationHandler.GetDonationByIdempotencyKey)

	// Events & Vouchers
	api.Post("/events/:id/registrations", jwtManager.Protected(), eventHandler.RegisterEvent)
	api.Delete("/events/:id/registrations", jwtManager.Protected(), eventHandler.CancelRegistration)
	api.Get("/registrations/:id/qr", jwtManager.Protected(), eventHandler.GetTicketQR)
	api.Post("/vouchers/claim", jwtManager.Protected(), voucherHandler.ClaimVoucher)
	api.Post("/vouchers/campaigns/:id/claims", jwtManager.Protected(), voucherHandler.ClaimVoucher)
	api.Post("/voucher-campaigns/:id/claim", jwtManager.Protected(), voucherHandler.ClaimVoucher)
	api.Get("/vouchers/claims/:id/qr", jwtManager.Protected(), voucherHandler.GetVoucherQR)
	api.Get("/mosques/:id/voucher-campaigns", jwtManager.OptionalAuth(), voucherHandler.ListMosqueCampaigns)

	// Scanner (2 separate endpoints)
	scan := api.Group("/scan", jwtManager.Protected())
	scan.Post("/checkin", scannerHandler.Checkin)
	scan.Post("/redeem", scannerHandler.Redeem)

	// Mosque (Takmir)
	mosques := api.Group("/mosques", jwtManager.Protected())
	mosques.Post("/", mosqueHandler.CreateMosque)
	mosques.Patch("/:id", mosqueHandler.UpdateMosque)
	mosques.Post("/:id/verification", mosqueHandler.SubmitVerification)
	mosques.Get("/:id/verification", mosqueHandler.GetVerification)
	mosques.Get("/:id/members", mosqueHandler.ListMembers)
	mosques.Post("/:id/members", mosqueHandler.InviteMember)
	mosques.Delete("/:id/members/:user_id", mosqueHandler.RemoveMember)
	mosques.Post("/:id/events", eventHandler.CreateEvent)
	mosques.Patch("/:id/events/:eid", eventHandler.UpdateEvent)
	mosques.Post("/:id/events/:eid/voucher-campaign", voucherHandler.CreateCampaign)
	mosques.Post("/:id/voucher-campaigns", voucherHandler.CreateCampaign)
	mosques.Get("/:id/voucher-campaigns", voucherHandler.ListMosqueCampaigns)

	// Ledger (Private Takmir)
	mosques.Get("/:id/ledger/template", ledgerHandler.DownloadTemplate)
	mosques.Post("/:id/ledger/import", ledgerHandler.ImportLedger)
	mosques.Get("/:id/ledger", ledgerHandler.ListEntries)
	mosques.Post("/:id/ledger/:lid/reversal", ledgerHandler.CreateReversal)
	mosques.Get("/:id/reports", ledgerHandler.GetReports)

	// Duty Rosters
	mosques.Get("/:id/duty-rosters", dutyHandler.ListDutyRosters)
	mosques.Put("/:id/duty-rosters", dutyHandler.SetDutyRosters)
	mosques.Post("/:id/donation-campaigns", donationHandler.CreateCampaign)
	mosques.Get("/:id/donation-campaigns", donationHandler.ListCampaigns)

	// Donations & Webhooks
	api.Post("/donations", jwtManager.OptionalAuth(), middleware.RequireIdempotencyKey(), donationHandler.CreateDonation)
	api.Get("/donations/:id", jwtManager.Protected(), donationHandler.GetDonation)
	api.Post("/donations/:id/simulate", jwtManager.OptionalAuth(), donationHandler.SimulateDonation)
	api.Post("/webhooks/payment", donationHandler.HandlePaymentWebhook)
	api.Post("/webhooks/xendit", donationHandler.HandlePaymentWebhook)

	// Admin
	admin := api.Group("/admin", jwtManager.Protected(), middleware.RequireAdmin())
	admin.Get("/verifications", adminHandler.ListVerifications)
	admin.Post("/verifications/:id/approve", adminHandler.ApproveVerification)
	admin.Post("/verifications/:id/reject", adminHandler.RejectVerification)
	admin.Get("/webhooks", adminHandler.ListWebhooks)
	admin.Post("/webhooks/:id/replay", adminHandler.ReplayWebhook)
	admin.Get("/moderation/events", adminHandler.ListEventsForModeration)
	admin.Post("/moderation/events/:id/flag", adminHandler.FlagEvent)
	admin.Post("/moderation/events/:id/remove", adminHandler.RemoveEvent)
	admin.Post("/moderation/events/:id/restore", adminHandler.RestoreEvent)
	admin.Post("/mosques/:id/suspend", adminHandler.SuspendMosque)

	return app, db, rClient, jwtManager
}

func TestCompleteWorkflow(t *testing.T) {
	app, db, rClient, _ := setupTestApp(t)
	defer db.Close()

	// 1. Register Takmir Owner
	uniquePhone := fmt.Sprintf("+62812%08d", time.Now().UnixNano()%100000000)
	uniqueEmail := fmt.Sprintf("takmir-%d@masjidgo.test", time.Now().UnixNano()%100000000)
	regBody, _ := json.Marshal(map[string]interface{}{
		"phone":         uniquePhone,
		"email":         uniqueEmail,
		"name":          "Takmir Owner",
		"password":      "secretpassword",
		"captcha_token": "valid-captcha",
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("register failed: %v, status %d", err, resp.StatusCode)
	}

	// Activate Takmir Owner Email via Redis token
	var takmirID string
	_ = db.Pool.QueryRow(context.Background(), "SELECT id::text FROM users WHERE email = $1", uniqueEmail).Scan(&takmirID)
	takmirTokenStr := fmt.Sprintf("token-takmir-%d", time.Now().UnixNano())
	_ = rClient.SetEmailVerificationToken(context.Background(), takmirTokenStr, takmirID, time.Hour)

	req = httptest.NewRequest("POST", "/api/v1/auth/verify-email", bytes.NewReader([]byte(fmt.Sprintf(`{"token":"%s"}`, takmirTokenStr))))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("takmir email verify failed: %v, status %d", err, resp.StatusCode)
	}
	var takmirAuthResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&takmirAuthResp)
	takmirToken := takmirAuthResp.Data.(map[string]interface{})["access_token"].(string)

	// 2. Takmir creates Mosque
	mosqueSlug := fmt.Sprintf("masjid-al-huda-%d", time.Now().UnixNano())
	createMosqueBody, _ := json.Marshal(map[string]interface{}{
		"name":    "Masjid Al-Huda",
		"slug":    mosqueSlug,
		"address": "Jl. Sudirman No. 1, Jakarta",
		"lat":     -6.2088,
		"lng":     106.8456,
	})
	req = httptest.NewRequest("POST", "/api/v1/mosques", bytes.NewReader(createMosqueBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("create mosque failed: %v, status %d", err, resp.StatusCode)
	}
	var mosqueResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&mosqueResp)
	mosqueID := mosqueResp.Data.(map[string]interface{})["id"].(string)

	// Manually verify mosque for full platform feature testing
	_, _ = db.Pool.Exec(context.Background(), "UPDATE mosques SET status = 'verified' WHERE id = $1", mosqueID)

	// 3. Register & Activate Jamaah User
	jamaahPhone := fmt.Sprintf("+62813%08d", time.Now().UnixNano()%100000000)
	jamaahEmail := fmt.Sprintf("jamaah-%d@masjidgo.test", time.Now().UnixNano()%100000000)
	regJamaahBody, _ := json.Marshal(map[string]interface{}{
		"phone":         jamaahPhone,
		"email":         jamaahEmail,
		"name":          "Ahmad Jamaah",
		"password":      "secretpassword",
		"captcha_token": "valid-captcha",
	})
	req = httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(regJamaahBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("jamaah register failed: %v, status %d", err, resp.StatusCode)
	}

	var jamaahID string
	_ = db.Pool.QueryRow(context.Background(), "SELECT id::text FROM users WHERE email = $1", jamaahEmail).Scan(&jamaahID)
	jamaahTokenStr := fmt.Sprintf("token-jamaah-%d", time.Now().UnixNano())
	_ = rClient.SetEmailVerificationToken(context.Background(), jamaahTokenStr, jamaahID, time.Hour)

	req = httptest.NewRequest("POST", "/api/v1/auth/verify-email", bytes.NewReader([]byte(fmt.Sprintf(`{"token":"%s"}`, jamaahTokenStr))))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("jamaah email verify failed: %v, status %d", err, resp.StatusCode)
	}
	var jamaahAuthResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&jamaahAuthResp)
	jamaahToken := jamaahAuthResp.Data.(map[string]interface{})["access_token"].(string)

	// 4. Create Event & Voucher Campaign (with sponsor_name)
	eventID, _ := uuid.NewV7()
	startsAt := time.Now().Add(24 * time.Hour)
	_, _ = db.Pool.Exec(context.Background(),
		`INSERT INTO events (id, mosque_id, title, speaker, starts_at, quota, status, moderation_status)
		 VALUES ($1, $2, 'Kajian Jumat Berkah', 'Ustadz Hanan', $3, 100, 'published', 'ok')`,
		eventID, mosqueID, startsAt)

	campID, _ := uuid.NewV7()
	_, _ = db.Pool.Exec(context.Background(),
		`INSERT INTO voucher_campaigns (id, event_id, sponsor_name, quota_total, quota_claimed, claim_opens_at, status)
		 VALUES ($1, $2, 'Sponsor Berkah', 10, 0, $3, 'open')`,
		campID, eventID, time.Now().Add(-1*time.Hour))

	// 5. Jamaah RSVP Event
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/events/%s/registrations", eventID), nil)
	req.Header.Set("Authorization", "Bearer "+jamaahToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("rsvp failed: %v, status %d", err, resp.StatusCode)
	}
	var rsvpResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&rsvpResp)
	regID := rsvpResp.Data.(map[string]interface{})["id"].(string)

	// 6. Get Ticket QR
	req = httptest.NewRequest("GET", fmt.Sprintf("/api/v1/registrations/%s/qr", regID), nil)
	req.Header.Set("Authorization", "Bearer "+jamaahToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("get ticket qr failed: %v, status %d", err, resp.StatusCode)
	}
	var qrResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&qrResp)
	ticketToken := qrResp.Data.(map[string]interface{})["token"].(string)

	// 7. Standalone Checkin Scanner (/scan/checkin)
	checkinBody, _ := json.Marshal(map[string]interface{}{
		"token": ticketToken,
	})
	req = httptest.NewRequest("POST", "/api/v1/scan/checkin", bytes.NewReader(checkinBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("standalone checkin failed: %v, status %d", err, resp.StatusCode)
	}

	// Re-checkin should be rejected with 409 ALREADY_CHECKED_IN
	req = httptest.NewRequest("POST", "/api/v1/scan/checkin", bytes.NewReader(checkinBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409 ALREADY_CHECKED_IN on duplicate checkin, got %d", resp.StatusCode)
	}

	// 8. Jamaah Claims Voucher
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/vouchers/campaigns/%s/claims", campID), nil)
	req.Header.Set("Authorization", "Bearer "+jamaahToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("voucher claim failed: %v, status %d", err, resp.StatusCode)
	}
	var claimResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&claimResp)
	claimID := claimResp.Data.(map[string]interface{})["claim_id"].(string)

	// Get Voucher QR
	req = httptest.NewRequest("GET", fmt.Sprintf("/api/v1/vouchers/claims/%s/qr", claimID), nil)
	req.Header.Set("Authorization", "Bearer "+jamaahToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("get voucher qr failed: %v, status %d", err, resp.StatusCode)
	}
	var vQrResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&vQrResp)
	voucherToken := vQrResp.Data.(map[string]interface{})["token"].(string)

	// 9. Standalone Voucher Redeem Scanner (/scan/redeem)
	redeemBody, _ := json.Marshal(map[string]interface{}{
		"token": voucherToken,
	})
	req = httptest.NewRequest("POST", "/api/v1/scan/redeem", bytes.NewReader(redeemBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("standalone redeem failed: %v, status %d", err, resp.StatusCode)
	}

	// Re-redeem should be rejected with 409 ALREADY_REDEEMED
	req = httptest.NewRequest("POST", "/api/v1/scan/redeem", bytes.NewReader(redeemBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409 ALREADY_REDEEMED on duplicate redeem, got %d", resp.StatusCode)
	}

	// 10. Platform 100% Free: PSAK report accessible directly for verified mosque
	req = httptest.NewRequest("GET", fmt.Sprintf("/api/v1/mosques/%s/reports?format=psak", mosqueID), nil)
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 OK for PSAK report on verified mosque, got %d", resp.StatusCode)
	}

	// 11. Download Excel Template
	req = httptest.NewRequest("GET", fmt.Sprintf("/api/v1/mosques/%s/ledger/template", mosqueID), nil)
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("download template failed: %v, status %d", err, resp.StatusCode)
	}

	// 12. Import Valid Excel Ledger
	templateBytes, err := excel.GenerateLedgerTemplate()
	if err != nil {
		t.Fatalf("failed to generate template: %v", err)
	}

	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	part, _ := w.CreateFormFile("file", "Template_Buku_Kas_MasjidGo.xlsx")
	_, _ = part.Write(templateBytes)
	_ = w.Close()

	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/mosques/%s/ledger/import", mosqueID), &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("excel import failed: %v, status %d", err, resp.StatusCode)
	}
}

func TestBlueprintV5Requirements(t *testing.T) {
	app, db, rClient, _ := setupTestApp(t)
	defer db.Close()

	ctx := context.Background()

	// 1. CAPTCHA rejection on Register
	badCaptchaBody, _ := json.Marshal(map[string]interface{}{
		"phone":         "+6281112223334",
		"email":         "badcaptcha@masjidgo.test",
		"name":          "Bad Captcha",
		"password":      "secretpassword",
		"captcha_token": "invalid",
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(badCaptchaBody))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := app.Test(req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 CAPTCHA_INVALID, got %d", resp.StatusCode)
	}
	var errResp response.ErrorResponse
	_ = json.NewDecoder(resp.Body).Decode(&errResp)
	if errResp.Error.Code != "CAPTCHA_INVALID" {
		t.Fatalf("expected code CAPTCHA_INVALID, got %s", errResp.Error.Code)
	}

	// 2. Register valid user
	userPhone := fmt.Sprintf("+62815%08d", time.Now().UnixNano()%100000000)
	userEmail := fmt.Sprintf("v5-%d@masjidgo.test", time.Now().UnixNano()%100000000)
	regBody, _ := json.Marshal(map[string]interface{}{
		"phone":         userPhone,
		"email":         userEmail,
		"name":          "User V5",
		"password":      "secretpassword",
		"captcha_token": "valid-captcha",
	})
	req = httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201 for register, got %d", resp.StatusCode)
	}

	// 3. Resend verification and Rate Limit (60s)
	resendBody, _ := json.Marshal(map[string]interface{}{
		"email":         userEmail,
		"captcha_token": "valid-captcha",
	})
	req = httptest.NewRequest("POST", "/api/v1/auth/resend-verification", bytes.NewReader(resendBody))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for first resend-verification, got %d", resp.StatusCode)
	}

	// Second resend within 60s -> MUST return 429 RATE_LIMITED
	req = httptest.NewRequest("POST", "/api/v1/auth/resend-verification", bytes.NewReader(resendBody))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusTooManyRequests {
		t.Fatalf("expected 429 RATE_LIMITED on fast resend, got %d", resp.StatusCode)
	}

	// 4. Verify email using token from Redis
	vToken := fmt.Sprintf("token-%d", time.Now().UnixNano())
	var uID string
	_ = db.Pool.QueryRow(ctx, "SELECT id::text FROM users WHERE email = $1", userEmail).Scan(&uID)
	_ = rClient.SetEmailVerificationToken(ctx, vToken, uID, 24*time.Hour)

	req = httptest.NewRequest("POST", "/api/v1/auth/verify-email", bytes.NewReader([]byte(fmt.Sprintf(`{"token":"%s"}`, vToken))))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for verify-email, got %d", resp.StatusCode)
	}
	var vResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&vResp)
	userToken := vResp.Data.(map[string]interface{})["access_token"].(string)

	// 5. System user login forbidden
	sysLoginBody, _ := json.Marshal(map[string]interface{}{
		"phone":         "system",
		"password":      "any",
		"captcha_token": "valid-captcha",
	})
	req = httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(sysLoginBody))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusForbidden && resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected system user login to be rejected, got %d", resp.StatusCode)
	}

	// 6. Mosque Creation & KYC Reject
	mosqueID, _ := uuid.NewV7()
	userIDParsed, _ := uuid.Parse(uID)
	_, _ = db.Pool.Exec(ctx,
		"INSERT INTO mosques (id, name, slug, address, lat, lng, status) VALUES ($1, 'Masjid V5', $2, 'Alamat V5', -6.2, 106.8, 'pending')",
		mosqueID, fmt.Sprintf("slug-%d", time.Now().UnixNano()))
	_, _ = db.Pool.Exec(ctx,
		"INSERT INTO mosque_members (id, mosque_id, user_id, member_role) VALUES ($1, $2, $3, 'owner')",
		uuid.New(), mosqueID, userIDParsed)

	// Admin token
	adminID, _ := uuid.NewV7()
	adminPhone := fmt.Sprintf("+62899%08d", time.Now().UnixNano()%100000000)
	adminEmail := fmt.Sprintf("admin-%d@masjidgo.test", time.Now().UnixNano()%100000000)
	adminPass := "secretpassword"
	_, err := db.Pool.Exec(ctx,
		"INSERT INTO users (id, phone, email, name, password_hash, system_role, email_verified_at) VALUES ($1, $2, $3, 'Admin Pusat', $4, 'admin', now())",
		adminID, adminPhone, adminEmail, adminPass)
	if err != nil {
		t.Fatalf("failed to insert admin user: %v", err)
	}
	adminUser := &domain.User{
		ID:         adminID,
		Phone:      adminPhone,
		Email:      &adminEmail,
		Name:       "Admin Pusat",
		SystemRole: domain.SystemRoleAdmin,
	}
	jwtMgr := middleware.NewJWTManager(&config.Config{
		JWTSecret:    "test-secret-key-32bytes-secure-masjidgo",
		JWTAccessTTL: time.Hour,
	})
	adminToken, _, _, _ := jwtMgr.GenerateTokens(adminUser)

	// Takmir submits KYC
	kycBody, _ := json.Marshal(map[string]interface{}{
		"sk_document_url": "private/kyc/sk-123.pdf",
		"dmi_number":      "DMI-9999",
	})
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/mosques/%s/verification", mosqueID), bytes.NewReader(kycBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201 for KYC submission, got %d", resp.StatusCode)
	}
	var kycResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&kycResp)
	verifID := kycResp.Data.(map[string]interface{})["id"].(string)

	// Admin rejects KYC with review note
	rejectBody, _ := json.Marshal(map[string]interface{}{
		"review_note": "Nomor DMI tidak sesuai dengan SK terlampir",
	})
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/admin/verifications/%s/reject", verifID), bytes.NewReader(rejectBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for KYC rejection, got %d", resp.StatusCode)
	}

	// Verify in-app notification arrived for Takmir owner
	req = httptest.NewRequest("GET", "/api/v1/me/notifications", nil)
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp, _ = app.Test(req)
	var notifListResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&notifListResp)
	notifData := notifListResp.Data.(map[string]interface{})
	notifications := notifData["notifications"].([]interface{})
	if len(notifications) == 0 {
		t.Fatal("expected in-app rejection notification for takmir owner, but found 0")
	}

	// 7. Creating Donation Campaign on pending mosque -> Expect 403 MOSQUE_NOT_VERIFIED
	campBody, _ := json.Marshal(map[string]interface{}{
		"title":         "Wakaf Karpet",
		"target_amount": 10000000,
	})
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/mosques/%s/donation-campaigns", mosqueID), bytes.NewReader(campBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusForbidden {
		t.Fatalf("expected 403 MOSQUE_NOT_VERIFIED, got %d", resp.StatusCode)
	}

	// Admin approves KYC
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/admin/verifications/%s/approve", verifID), nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for KYC approval, got %d", resp.StatusCode)
	}

	// Now creating donation campaign succeeds!
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/mosques/%s/donation-campaigns", mosqueID), bytes.NewReader(campBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+userToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201 for donation campaign after mosque verified, got %d", resp.StatusCode)
	}
	var cCreatedResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&cCreatedResp)
	activeCampID := cCreatedResp.Data.(map[string]interface{})["id"].(string)

	// 8. Anonymous Donation requires CAPTCHA
	anonDonBody, _ := json.Marshal(map[string]interface{}{
		"campaign_id": activeCampID,
		"amount":      50000,
		"channel":     "qris",
	})
	// Without captcha -> 400 CAPTCHA_INVALID
	req = httptest.NewRequest("POST", "/api/v1/donations", bytes.NewReader(anonDonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", fmt.Sprintf("anon-%d", time.Now().UnixNano()))
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 CAPTCHA_INVALID for anon donation without captcha, got %d", resp.StatusCode)
	}

	// With valid captcha -> 201 Created
	anonDonBodyWithCaptcha, _ := json.Marshal(map[string]interface{}{
		"campaign_id":   activeCampID,
		"amount":        50000,
		"channel":       "qris",
		"captcha_token": "valid-captcha",
	})
	req = httptest.NewRequest("POST", "/api/v1/donations", bytes.NewReader(anonDonBodyWithCaptcha))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", fmt.Sprintf("anon-ok-%d", time.Now().UnixNano()))
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201 for anon donation with captcha, got %d", resp.StatusCode)
	}

	// 9. Event Moderation by Admin (flag, remove, restore)
	modEventID, _ := uuid.NewV7()
	_, _ = db.Pool.Exec(ctx,
		`INSERT INTO events (id, mosque_id, title, speaker, starts_at, quota, status, moderation_status)
		 VALUES ($1, $2, 'Kajian Moderasi', 'Ustadz Fulan', now() + interval '1 day', 50, 'published', 'ok')`,
		modEventID, mosqueID)

	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/admin/moderation/events/%s/flag", modEventID), nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for flag event, got %d", resp.StatusCode)
	}

	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/admin/moderation/events/%s/remove", modEventID), nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for remove event, got %d", resp.StatusCode)
	}

	// Public event listing should exclude removed event!
	req = httptest.NewRequest("GET", "/api/v1/events", nil)
	resp, _ = app.Test(req)
	var eventsResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&eventsResp)
	eventsList := eventsResp.Data.([]interface{})
	for _, ev := range eventsList {
		evMap := ev.(map[string]interface{})
		if evMap["id"] == modEventID.String() {
			t.Fatal("removed event should not appear in public event list")
		}
	}

	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/admin/moderation/events/%s/restore", modEventID), nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for restore event, got %d", resp.StatusCode)
	}

	// 10. Admin Suspend Mosque
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/admin/mosques/%s/suspend", mosqueID), nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for suspend mosque, got %d", resp.StatusCode)
	}
	var mStatus string
	_ = db.Pool.QueryRow(ctx, "SELECT status FROM mosques WHERE id = $1", mosqueID).Scan(&mStatus)
	if mStatus != "suspended" {
		t.Fatalf("expected mosque status to be suspended, got %s", mStatus)
	}
}

func TestXenditPaymentAndWebhook(t *testing.T) {
	app, db, _, _ := setupTestApp(t)
	defer db.Close()

	ctx := context.Background()

	// 1. Setup Verified Mosque and Active Campaign
	mosqueID, _ := uuid.NewV7()
	_, err := db.Pool.Exec(ctx,
		"INSERT INTO mosques (id, name, slug, address, lat, lng, status) VALUES ($1, 'Masjid Xendit Test', $2, 'Jl. Test No. 1', -6.2, 106.8, 'verified')",
		mosqueID, fmt.Sprintf("masjid-xendit-%d", time.Now().UnixNano()))
	if err != nil {
		t.Fatalf("failed to insert mosque: %v", err)
	}

	campID, _ := uuid.NewV7()
	_, err = db.Pool.Exec(ctx,
		"INSERT INTO donation_campaigns (id, mosque_id, title, target_amount, collected_amount, status) VALUES ($1, $2, 'Kampanye Xendit', 5000000, 0, 'active')",
		campID, mosqueID)
	if err != nil {
		t.Fatalf("failed to insert campaign: %v", err)
	}

	// 2. Create Donation with QRIS
	idempotencyKey := fmt.Sprintf("xendit-test-key-%d", time.Now().UnixNano())
	donBody, _ := json.Marshal(map[string]interface{}{
		"campaign_id":   campID,
		"amount":        50000,
		"channel":       "qris",
		"captcha_token": "valid-captcha",
	})
	req := httptest.NewRequest("POST", "/api/v1/donations", bytes.NewReader(donBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idempotencyKey)
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("create donation failed: %v, status %d", err, resp.StatusCode)
	}

	var donResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&donResp)
	donData := donResp.Data.(map[string]interface{})

	donID := donData["donation_id"].(string)
	gatewayRef := donData["gateway_ref"].(string)
	qrString := donData["qr_string"].(string)

	if donID == "" || gatewayRef == "" || qrString == "" {
		t.Fatalf("incomplete response from create donation: %+v", donData)
	}

	// Verify idempotency
	req = httptest.NewRequest("POST", "/api/v1/donations", bytes.NewReader(donBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idempotencyKey)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("idempotency check failed, got status %d", resp.StatusCode)
	}
	var idemResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&idemResp)
	idemData := idemResp.Data.(map[string]interface{})
	if idemData["donation_id"] != donID || idemData["gateway_ref"] != gatewayRef {
		t.Fatalf("idempotent response does not match: %+v vs %+v", idemData, donData)
	}

	// 3. Webhook: Missing x-callback-token MUST be rejected (401)
	webhookEventID := fmt.Sprintf("qrpy_test_%d", time.Now().UnixNano())
	xenditPayload, _ := json.Marshal(map[string]interface{}{
		"event":       "qr.payment",
		"api_version": "2022-07-31",
		"data": map[string]interface{}{
			"id":           webhookEventID,
			"reference_id": gatewayRef,
			"amount":       50000,
			"status":       "COMPLETED",
		},
	})

	req = httptest.NewRequest("POST", "/api/v1/webhooks/payment", bytes.NewReader(xenditPayload))
	req.Header.Set("Content-Type", "application/json")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401 without x-callback-token, got %d", resp.StatusCode)
	}

	// 4. Webhook: Invalid x-callback-token MUST be rejected (401)
	req = httptest.NewRequest("POST", "/api/v1/webhooks/payment", bytes.NewReader(xenditPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-callback-token", "invalid-token-12345")
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401 with invalid x-callback-token, got %d", resp.StatusCode)
	}

	// 5. Webhook: Valid x-callback-token MUST be accepted (200 OK)
	validToken := "keZzHcNjhD6M5ooP1gTeUtXctrrui71oHLCEzXXkunUTa9jt"
	req = httptest.NewRequest("POST", "/api/v1/webhooks/payment", bytes.NewReader(xenditPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-callback-token", validToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for valid webhook, got status %d, err %v", resp.StatusCode, err)
	}

	var whResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&whResp)
	whData := whResp.Data.(map[string]interface{})
	if whData["status"] != "ok" || whData["message"] != "Webhook received and processing" {
		t.Fatalf("unexpected webhook response: %+v", whData)
	}

	// Allow async background goroutine in HandlePaymentWebhook to complete settlement
	time.Sleep(300 * time.Millisecond)

	// Verify DB state: Donation is PAID
	var donStatus string
	var paidAt *time.Time
	err = db.Pool.QueryRow(ctx, "SELECT status, paid_at FROM donations WHERE id = $1", donID).Scan(&donStatus, &paidAt)
	if err != nil {
		t.Fatalf("failed to query donation: %v", err)
	}
	if donStatus != "paid" || paidAt == nil {
		t.Fatalf("expected donation to be paid, got status: %s, paidAt: %v", donStatus, paidAt)
	}

	// Verify Campaign collected_amount incremented
	var collectedAmount int64
	err = db.Pool.QueryRow(ctx, "SELECT collected_amount FROM donation_campaigns WHERE id = $1", campID).Scan(&collectedAmount)
	if err != nil || collectedAmount != 50000 {
		t.Fatalf("expected collected_amount 50000, got %d, err %v", collectedAmount, err)
	}

	// Verify Kas Masuk entry in ledger_entries
	var ledgerCount int
	var ledgerAmount int64
	err = db.Pool.QueryRow(ctx,
		"SELECT count(*), coalesce(sum(amount), 0) FROM ledger_entries WHERE mosque_id = $1 AND donation_id = $2",
		mosqueID, donID).Scan(&ledgerCount, &ledgerAmount)
	if err != nil || ledgerCount != 1 {
		t.Fatalf("expected 1 ledger entry, got %d, err %v", ledgerCount, err)
	}
	if ledgerAmount <= 0 {
		t.Fatalf("expected positive ledger amount, got %d", ledgerAmount)
	}

	// 6. Webhook Idempotency: Duplicate webhook event should be ignored
	req = httptest.NewRequest("POST", "/api/v1/webhooks/payment", bytes.NewReader(xenditPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-callback-token", validToken)
	resp, _ = app.Test(req)
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for duplicate webhook, got %d", resp.StatusCode)
	}
	var dupWhResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&dupWhResp)
	dupWhData := dupWhResp.Data.(map[string]interface{})
	if dupWhData["status"] != "ok" || dupWhData["message"] != "Webhook duplicate ignored" {
		t.Fatalf("expected duplicate ignored, got: %+v", dupWhData)
	}

	// Verify ledger entries count did NOT duplicate
	_ = db.Pool.QueryRow(ctx,
		"SELECT count(*) FROM ledger_entries WHERE mosque_id = $1 AND donation_id = $2",
		mosqueID, donID).Scan(&ledgerCount)
	if ledgerCount != 1 {
		t.Fatalf("ledger entry was duplicated! count = %d", ledgerCount)
	}
}

func TestEventAndVoucherCampaignSeparation(t *testing.T) {
	app, db, _, jwtManager := setupTestApp(t)
	defer db.Close()
	ctx := context.Background()

	// Setup mosque and owner
	mosqueID, _ := uuid.NewV7()
	ownerID, _ := uuid.NewV7()
	slug := fmt.Sprintf("masjid-pemisahan-%d", time.Now().UnixNano())
	phone := fmt.Sprintf("+62812%08d", time.Now().UnixNano()%100000000)
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO mosques (id, name, slug, address, lat, lng, status)
		 VALUES ($1, 'Masjid Pemisahan Flow', $2, 'Jl. Pemisahan No. 1', -6.2, 106.8, 'verified')`,
		mosqueID, slug); err != nil {
		t.Fatalf("insert mosque failed: %v", err)
	}
	email := fmt.Sprintf("takmir-%d@masjidgo.test", time.Now().UnixNano())
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO users (id, phone, email, password_hash, name, system_role, email_verified_at)
		 VALUES ($1, $2, $3, 'hash123', 'Takmir Event', 'jamaah', now())`,
		ownerID, phone, email); err != nil {
		t.Fatalf("insert user failed: %v", err)
	}
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO mosque_members (id, mosque_id, user_id, member_role)
		 VALUES ($1, $2, $3, 'owner')`,
		uuid.Must(uuid.NewV7()), mosqueID, ownerID); err != nil {
		t.Fatalf("insert member failed: %v", err)
	}

	takmirToken, _, _, _ := jwtManager.GenerateTokens(&domain.User{ID: ownerID, SystemRole: domain.SystemRoleJamaah})

	// Step 1: POST /api/v1/mosques/{id}/events should ONLY create event without voucher campaign
	createEventBody, _ := json.Marshal(map[string]interface{}{
		"title":     "Kajian Tafsir Al-Quran",
		"speaker":   "Ustadz Abdul",
		"starts_at": time.Now().Add(48 * time.Hour).Format(time.RFC3339),
		"quota":     150,
		"status":    "published",
	})

	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/mosques/%s/events", mosqueID), bytes.NewReader(createEventBody))
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		var bodyBytes []byte
		if resp != nil && resp.Body != nil {
			bodyBytes, _ = io.ReadAll(resp.Body)
		}
		t.Fatalf("create event failed: %v, status: %d, body: %s", err, resp.StatusCode, string(bodyBytes))
	}

	var eventResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&eventResp)
	eventData := eventResp.Data.(map[string]interface{})
	eventIDStr := eventData["id"].(string)

	// Verify in database: NO voucher campaign was created automatically
	var vcCount int
	_ = db.Pool.QueryRow(ctx, "SELECT count(*) FROM voucher_campaigns WHERE event_id = $1", eventIDStr).Scan(&vcCount)
	if vcCount != 0 {
		t.Fatalf("expected 0 voucher campaigns automatically created, got %d", vcCount)
	}

	// Verify GET /api/v1/events/{id} returns no voucher campaign
	req = httptest.NewRequest("GET", fmt.Sprintf("/api/v1/events/%s", eventIDStr), nil)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("get event failed: %v, status: %d", err, resp.StatusCode)
	}
	var getEventResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&getEventResp)
	getEventData := getEventResp.Data.(map[string]interface{})
	if getEventData["voucher_campaign"] != nil {
		t.Fatalf("expected voucher_campaign to be nil, got: %+v", getEventData["voucher_campaign"])
	}

	// Step 2: Explicitly submit POST /api/v1/mosques/{id}/events/{eid}/voucher-campaign
	createCampaignBody, _ := json.Marshal(map[string]interface{}{
		"sponsor_name": "Keluarga H. Muhsin",
		"quota_total":  100,
	})
	req = httptest.NewRequest("POST", fmt.Sprintf("/api/v1/mosques/%s/events/%s/voucher-campaign", mosqueID, eventIDStr), bytes.NewReader(createCampaignBody))
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("create voucher campaign failed: %v, status: %d", err, resp.StatusCode)
	}

	// Verify in database: exactly 1 voucher campaign exists now
	_ = db.Pool.QueryRow(ctx, "SELECT count(*) FROM voucher_campaigns WHERE event_id = $1", eventIDStr).Scan(&vcCount)
	if vcCount != 1 {
		t.Fatalf("expected 1 voucher campaign after explicit submit, got %d", vcCount)
	}

	// Verify GET /api/v1/events/{id} now returns the voucher campaign
	req = httptest.NewRequest("GET", fmt.Sprintf("/api/v1/events/%s", eventIDStr), nil)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("get event failed: %v, status: %d", err, resp.StatusCode)
	}
	_ = json.NewDecoder(resp.Body).Decode(&getEventResp)
	getEventData = getEventResp.Data.(map[string]interface{})
	if getEventData["voucher_campaign"] == nil {
		t.Fatalf("expected voucher_campaign to be populated after creation, got nil")
	}
	campData := getEventData["voucher_campaign"].(map[string]interface{})
	if campData["sponsor_name"] != "Keluarga H. Muhsin" || int(campData["quota_total"].(float64)) != 100 {
		t.Fatalf("mismatch in voucher campaign data: %+v", campData)
	}
}

func TestStandaloneVoucherCampaignFlow(t *testing.T) {
	app, db, _, jwtManager := setupTestApp(t)
	ctx := context.Background()

	// 1. Create Mosque and Takmir Owner
	ts := time.Now().UnixNano()
	ownerID, _ := uuid.NewV7()
	ownerPhone := fmt.Sprintf("+62818%08d", ts%100000000)
	ownerEmail := fmt.Sprintf("takmir_%d@test.com", ts)
	_, err := db.Pool.Exec(ctx,
		`INSERT INTO users (id, phone, name, email, password_hash, system_role, email_verified_at) VALUES ($1, $2, 'Takmir Jumat', $3, 'hashedpass', 'jamaah', now())`,
		ownerID, ownerPhone, ownerEmail)
	if err != nil {
		t.Fatalf("insert owner failed: %v", err)
	}

	mosqueID, _ := uuid.NewV7()
	slug := fmt.Sprintf("masjid-berkah-%d", ts)
	_, err = db.Pool.Exec(ctx,
		`INSERT INTO mosques (id, name, slug, address, lat, lng, status)
		 VALUES ($1, 'Masjid Berkah Mandiri', $2, 'Jl. Berkah', -6.2, 106.8, 'verified')`,
		mosqueID, slug)
	if err != nil {
		t.Fatalf("insert mosque failed: %v", err)
	}

	_, err = db.Pool.Exec(ctx,
		`INSERT INTO mosque_members (id, mosque_id, user_id, member_role) VALUES ($1, $2, $3, 'owner')`,
		uuid.Must(uuid.NewV7()), mosqueID, ownerID)
	if err != nil {
		t.Fatalf("insert member failed: %v", err)
	}

	takmirToken, _, _, _ := jwtManager.GenerateTokens(&domain.User{ID: ownerID, SystemRole: domain.SystemRoleJamaah})

	// 2. Takmir creates standalone voucher campaign WITHOUT any event (POST /api/v1/mosques/:id/voucher-campaigns)
	createCampBody, _ := json.Marshal(map[string]interface{}{
		"title":        "Jumat Berkah 100 Porsi Nasi Kebuli",
		"quota_total":  50,
		"sponsor_name": "Hamba Allah",
	})
	req := httptest.NewRequest("POST", fmt.Sprintf("/api/v1/mosques/%s/voucher-campaigns", mosqueID), bytes.NewReader(createCampBody))
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("create standalone voucher campaign failed: %v, status: %d", err, resp.StatusCode)
	}

	var campResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&campResp)
	campData := campResp.Data.(map[string]interface{})
	campID := campData["id"].(string)

	if campData["title"] != "Jumat Berkah 100 Porsi Nasi Kebuli" {
		t.Fatalf("expected title 'Jumat Berkah 100 Porsi Nasi Kebuli', got '%v'", campData["title"])
	}

	// 3. Verify listing standalone campaigns (GET /api/v1/mosques/:id/voucher-campaigns)
	req = httptest.NewRequest("GET", fmt.Sprintf("/api/v1/mosques/%s/voucher-campaigns", mosqueID), nil)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("list voucher campaigns failed: %v, status: %d", err, resp.StatusCode)
	}
	var listResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&listResp)
	campaignsList := listResp.Data.([]interface{})
	if len(campaignsList) == 0 {
		t.Fatalf("expected at least 1 campaign in list, got 0")
	}

	// 4. Jamaah Claims Standalone Voucher using POST /api/v1/vouchers/claim
	jamaahID, _ := uuid.NewV7()
	jamaahPhone := fmt.Sprintf("+62819%08d", ts%100000000)
	jamaahEmail := fmt.Sprintf("jamaah_%d@test.com", ts)
	_, err = db.Pool.Exec(ctx,
		`INSERT INTO users (id, phone, name, email, password_hash, system_role, email_verified_at) VALUES ($1, $2, 'Ahmad Jamaah', $3, 'hashedpass', 'jamaah', now())`,
		jamaahID, jamaahPhone, jamaahEmail)
	if err != nil {
		t.Fatalf("insert jamaah failed: %v", err)
	}
	jamaahToken, _, _, _ := jwtManager.GenerateTokens(&domain.User{ID: jamaahID, SystemRole: domain.SystemRoleJamaah})

	claimBody, _ := json.Marshal(map[string]interface{}{
		"campaign_id": campID,
	})
	req = httptest.NewRequest("POST", "/api/v1/vouchers/claim", bytes.NewReader(claimBody))
	req.Header.Set("Authorization", "Bearer "+jamaahToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("claim standalone voucher failed: %v, status: %d", err, resp.StatusCode)
	}
	var claimResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&claimResp)
	claimData := claimResp.Data.(map[string]interface{})
	claimID := claimData["claim_id"].(string)

	// 5. Jamaah gets Dynamic QR
	req = httptest.NewRequest("GET", fmt.Sprintf("/api/v1/vouchers/claims/%s/qr", claimID), nil)
	req.Header.Set("Authorization", "Bearer "+jamaahToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("get voucher qr failed: %v, status: %d", err, resp.StatusCode)
	}
	var qrResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&qrResp)
	qrData := qrResp.Data.(map[string]interface{})
	qrToken := qrData["token"].(string)

	// 6. Takmir scans & redeems standalone voucher (/scan/redeem)
	redeemBody, _ := json.Marshal(map[string]interface{}{
		"token": qrToken,
	})
	req = httptest.NewRequest("POST", "/api/v1/scan/redeem", bytes.NewReader(redeemBody))
	req.Header.Set("Authorization", "Bearer "+takmirToken)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("scan redeem standalone voucher failed: %v, status: %d", err, resp.StatusCode)
	}

	// 7. Check GET /api/v1/me/vouchers contains redeemed voucher
	req = httptest.NewRequest("GET", "/api/v1/me/vouchers", nil)
	req.Header.Set("Authorization", "Bearer "+jamaahToken)
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("get me vouchers failed: %v, status: %d", err, resp.StatusCode)
	}
	var meResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&meResp)
	meClaims := meResp.Data.([]interface{})
	if len(meClaims) == 0 {
		t.Fatalf("expected me vouchers to have 1 claim, got 0")
	}
	firstClaim := meClaims[0].(map[string]interface{})
	if firstClaim["status"] != "redeemed" {
		t.Fatalf("expected claim status redeemed, got %v", firstClaim["status"])
	}
}

func TestChangePassword(t *testing.T) {
	app, db, rClient, _ := setupTestApp(t)
	defer db.Close()

	// 1. Register a test user
	uniquePhone := fmt.Sprintf("+62813%08d", time.Now().UnixNano()%100000000)
	uniqueEmail := fmt.Sprintf("chgpass-%d@masjidgo.test", time.Now().UnixNano()%100000000)
	originalPassword := "initialPassword123"

	regBody, _ := json.Marshal(map[string]interface{}{
		"phone":         uniquePhone,
		"email":         uniqueEmail,
		"name":          "User Change Password",
		"password":      originalPassword,
		"captcha_token": "valid-captcha",
	})
	req := httptest.NewRequest("POST", "/api/v1/auth/register", bytes.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("register failed: %v, status %d", err, resp.StatusCode)
	}

	// Activate user
	var userID string
	_ = db.Pool.QueryRow(context.Background(), "SELECT id::text FROM users WHERE email = $1", uniqueEmail).Scan(&userID)
	verifyToken := uuid.NewString()
	_ = rClient.SetEmailVerificationToken(context.Background(), verifyToken, userID, 1*time.Hour)

	verifyBody, _ := json.Marshal(map[string]interface{}{"token": verifyToken})
	req = httptest.NewRequest("POST", "/api/v1/auth/verify-email", bytes.NewReader(verifyBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("verify email failed: %v, status %d", err, resp.StatusCode)
	}

	var authResp response.SuccessResponse
	_ = json.NewDecoder(resp.Body).Decode(&authResp)
	authData := authResp.Data.(map[string]interface{})
	token := authData["access_token"].(string)

	// 2. Unauthenticated request should fail (401)
	changeBody, _ := json.Marshal(map[string]interface{}{
		"old_password": originalPassword,
		"new_password": "newSecurePassword88",
	})
	req = httptest.NewRequest("PUT", "/api/v1/me/password", bytes.NewReader(changeBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated change password, got %d", resp.StatusCode)
	}

	// 3. Validation error: new password shorter than 8 chars (422)
	shortPassBody, _ := json.Marshal(map[string]interface{}{
		"old_password": originalPassword,
		"new_password": "short",
	})
	req = httptest.NewRequest("PUT", "/api/v1/me/password", bytes.NewReader(shortPassBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for new password < 8 chars, got %d", resp.StatusCode)
	}

	// 4. Incorrect old password (400)
	wrongOldBody, _ := json.Marshal(map[string]interface{}{
		"old_password": "wrongOldPassword",
		"new_password": "newSecurePassword88",
	})
	req = httptest.NewRequest("PUT", "/api/v1/me/password", bytes.NewReader(wrongOldBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400 for incorrect old password, got %d", resp.StatusCode)
	}

	// 5. Valid change password (200)
	newPassword := "newSecurePassword88"
	validBody, _ := json.Marshal(map[string]interface{}{
		"old_password": originalPassword,
		"new_password": newPassword,
	})
	req = httptest.NewRequest("PUT", "/api/v1/me/password", bytes.NewReader(validBody))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 for valid change password, got %d", resp.StatusCode)
	}

	// 6. Old password should now fail login (401)
	oldLoginBody, _ := json.Marshal(map[string]interface{}{
		"email":         uniqueEmail,
		"password":      originalPassword,
		"captcha_token": "valid-captcha",
	})
	req = httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(oldLoginBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("expected 401 when logging in with old password, got %d", resp.StatusCode)
	}

	// 7. New password should successfully login (200)
	newLoginBody, _ := json.Marshal(map[string]interface{}{
		"email":         uniqueEmail,
		"password":      newPassword,
		"captcha_token": "valid-captcha",
	})
	req = httptest.NewRequest("POST", "/api/v1/auth/login", bytes.NewReader(newLoginBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	if err != nil || resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 when logging in with new password, got %d", resp.StatusCode)
	}
}
