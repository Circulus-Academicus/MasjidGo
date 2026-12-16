package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/kelompok-k04/masjidgo-backend/config"
	"github.com/kelompok-k04/masjidgo-backend/internal/delivery/http/handler"
	"github.com/kelompok-k04/masjidgo-backend/internal/delivery/http/middleware"
	"github.com/kelompok-k04/masjidgo-backend/internal/domain"
	pgRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/postgres"
	redisRepo "github.com/kelompok-k04/masjidgo-backend/internal/repository/redis"
	"github.com/kelompok-k04/masjidgo-backend/internal/usecase"
	"github.com/kelompok-k04/masjidgo-backend/pkg/response"
	"github.com/kelompok-k04/masjidgo-backend/pkg/storage"
)

func main() {
	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	log.Printf("Starting MasjidGo Backend on port %s (env: %s)...", cfg.AppPort, cfg.AppEnv)

	// 2. Initialize Database pgxpool
	db, err := pgRepo.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()
	log.Println("Connected to PostgreSQL successfully")

	// 3. Initialize Redis client
	rClient, err := redisRepo.NewRedisClient(cfg)
	if err != nil {
		log.Printf("Warning: Redis connection failed (%v). Continuing with cache fallback...", err)
	} else {
		defer rClient.Close()
		log.Println("Connected to Redis successfully")
	}

	// 4. Repositories
	userRepo := pgRepo.NewUserRepository(db.Pool)
	mosqueRepo := pgRepo.NewMosqueRepository(db.Pool)
	dutyRepo := pgRepo.NewDutyRepository(db.Pool)
	eventRepo := pgRepo.NewEventRepository(db.Pool)
	voucherRepo := pgRepo.NewVoucherRepository(db.Pool)
	donationRepo := pgRepo.NewDonationRepository(db.Pool)
	ledgerRepo := pgRepo.NewLedgerRepository(db.Pool)
	notifRepo := pgRepo.NewNotificationRepository(db.Pool)

	// 5. Middlewares & JWT
	jwtManager := middleware.NewJWTManager(cfg, rClient)
	captchaMiddleware := middleware.CaptchaMiddleware()

	// 6. Usecases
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

	// 6.5. Object Storage (S3-compatible / Backblaze B2 with local UPLOAD_DIR fallback)
	store, err := storage.New(context.Background(), storage.Config{
		Endpoint:        cfg.S3Endpoint,
		Region:          cfg.S3Region,
		Bucket:          cfg.S3Bucket,
		AccessKeyID:     cfg.S3AccessKeyID,
		SecretAccessKey: cfg.S3SecretAccessKey,
		UploadDir:       cfg.UploadDir,
	})
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	if store.IsS3() {
		log.Printf("Object storage initialized in S3 mode (bucket: %s, endpoint: %s)", cfg.S3Bucket, cfg.S3Endpoint)
	} else {
		log.Printf("Object storage initialized in local fallback mode (dir: %s)", cfg.UploadDir)
	}

	// 7. HTTP Handlers
	authHandler := handler.NewAuthHandler(authUc)
	mosqueHandler := handler.NewMosqueHandlerWithStorage(mosqueUc, store)
	dutyHandler := handler.NewDutyHandler(dutyUc)
	eventHandler := handler.NewEventHandler(eventUc)
	voucherHandler := handler.NewVoucherHandler(voucherUc)
	scannerHandler := handler.NewScannerHandler(scannerUc)
	ledgerHandler := handler.NewLedgerHandler(ledgerUc)
	notifHandler := handler.NewNotificationHandler(notifUc)
	donationHandler := handler.NewDonationHandlerWithStorage(donationUc, donationRepo, mosqueRepo, store)
	adminHandler := handler.NewAdminHandler(adminUc, store)
	prayerHandler := handler.NewPrayerHandler(mosqueRepo, eventRepo)

	// 8. Background Workers (Notification Dispatcher & Duty Reminder)
	ctxWorker, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()

	go func() {
		notifTicker := time.NewTicker(30 * time.Second)
		reminderTicker := time.NewTicker(1 * time.Hour)
		defer notifTicker.Stop()
		defer reminderTicker.Stop()

		// Initial duty reminder check
		_, _ = notifUc.GenerateDutyReminders(ctxWorker)
		_, _ = notifUc.ProcessQueuedNotifications(ctxWorker)

		for {
			select {
			case <-ctxWorker.Done():
				return
			case <-notifTicker.C:
				_, _ = notifUc.ProcessQueuedNotifications(ctxWorker)
			case <-reminderTicker.C:
				_, _ = notifUc.GenerateDutyReminders(ctxWorker)
			}
		}
	}()

	// 9. Initialize Fiber App
	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.CustomErrorHandler,
		BodyLimit:    10 * 1024 * 1024, // 10MB
	})

	app.Use(recover.New())
	app.Use(logger.New())
	corsInputs := []string{cfg.FrontendURL, cfg.TakmirURL, cfg.CORSOrigins}
	if cfg.CORSOrigins != "*" {
		corsInputs = append(corsInputs,
			fmt.Sprintf("http://localhost:%s", cfg.AppPort),
			fmt.Sprintf("http://127.0.0.1:%s", cfg.AppPort),
		)
	}
	app.Use(middleware.NewCORS(corsInputs...))

	// Static files for uploads
	app.Static("/uploads", cfg.UploadDir)

	// Interactive API Documentation (Public, no JWT middleware)
	docsHandler := handler.NewDocsHandler()
	app.Get("/openapi.yaml", docsHandler.ServeOpenAPISpec)
	app.Get("/docs", docsHandler.ServeScalarUI)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{
			"status": "ok",
			"app":    "MasjidGo API",
			"time":   time.Now().UTC(),
		})
	})

	// Root API Router
	api := app.Group("/api/v1")

	// ==================== AUTH & PROFILE ====================
	auth := api.Group("/auth")
	auth.Post("/register", captchaMiddleware, authHandler.Register)
	auth.Get("/verify-email", authHandler.VerifyEmail)
	auth.Post("/verify-email", authHandler.VerifyEmail)
	auth.Post("/resend-verification", captchaMiddleware, authHandler.ResendVerification)
	auth.Post("/login", captchaMiddleware, authHandler.Login)
	auth.Post("/refresh", authHandler.RefreshToken)
	auth.Post("/logout", authHandler.Logout)
	auth.Post("/forgot-password", authHandler.ForgotPassword)
	auth.Post("/reset-password", authHandler.ResetPassword)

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

	// ==================== PUBLIC ENDPOINTS ====================
	api.Get("/prayer-times", prayerHandler.GetPrayerTimes)
	api.Get("/qibla", prayerHandler.GetQiblaDirection)
	api.Get("/dzikir", prayerHandler.GetDzikir)
	api.Get("/feed", prayerHandler.GetHyperlocalFeed)

	api.Get("/mosques", mosqueHandler.ListMosques)
	api.Get("/mosques/:id", jwtManager.OptionalAuth(), mosqueHandler.GetMosque)
	api.Get("/mosques/:id/donation-campaigns", donationHandler.ListCampaigns)
	api.Get("/mosques/:id/ledger/summary", ledgerHandler.GetPublicSummary)
	api.Get("/donation-campaigns", donationHandler.ListPublicCampaigns)

	api.Get("/events", jwtManager.OptionalAuth(), eventHandler.ListEvents)
	api.Get("/events/:id", jwtManager.OptionalAuth(), eventHandler.GetEvent)

	api.Get("/donations/by-key/:idempotency_key", donationHandler.GetDonationByIdempotencyKey)
	api.Post("/upload", jwtManager.OptionalAuth(), mosqueHandler.UploadFile)

	// ==================== JAMAAH: EVENT, VOUCHER, DONATION ====================
	api.Post("/events/:id/registrations", jwtManager.Protected(), eventHandler.RegisterEvent)
	api.Post("/events/:id/rsvp", jwtManager.Protected(), eventHandler.RegisterEvent)
	api.Delete("/events/:id/registrations", jwtManager.Protected(), eventHandler.CancelRegistration)
	api.Get("/registrations/:id/qr", jwtManager.Protected(), eventHandler.GetTicketQR)

	api.Post("/vouchers/claim", jwtManager.Protected(), voucherHandler.ClaimVoucher)
	api.Post("/vouchers/campaigns/:id/claims", jwtManager.Protected(), voucherHandler.ClaimVoucher)
	api.Post("/voucher-campaigns/:id/claim", jwtManager.Protected(), voucherHandler.ClaimVoucher)
	api.Get("/vouchers/claims/:id/qr", jwtManager.Protected(), voucherHandler.GetVoucherQR)
	api.Get("/mosques/:id/voucher-campaigns", jwtManager.OptionalAuth(), voucherHandler.ListMosqueCampaigns)

	// Donation: anonymous requires CAPTCHA (handled in usecase), requires Idempotency-Key
	api.Post("/donations", jwtManager.OptionalAuth(), middleware.RequireIdempotencyKey(), donationHandler.CreateDonation)
	api.Get("/donations/:id", jwtManager.Protected(), donationHandler.GetDonation)
	api.Post("/donations/:id/simulate", jwtManager.OptionalAuth(), donationHandler.SimulateDonation)

	// ==================== SCANNER (TAKMIR & GROUND OPERATORS) ====================
	scan := api.Group("/scan", jwtManager.Protected())
	scan.Post("/checkin", scannerHandler.Checkin)
	scan.Post("/redeem", scannerHandler.Redeem)

	// ==================== TAKMIR MOSQUE MANAGEMENT ====================
	mosques := api.Group("/mosques", jwtManager.Protected())
	mosques.Post("/upload", mosqueHandler.UploadFile)
	mosques.Post("/", mosqueHandler.CreateMosque)
	mosques.Patch("/:id", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer), mosqueHandler.UpdateMosque)
	mosques.Post("/:id/cover", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer, domain.MemberRoleCommittee), mosqueHandler.UploadCover)

	// Verification KYC (Takmir)
	mosques.Post("/:id/verification", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner), mosqueHandler.SubmitVerification)
	mosques.Get("/:id/verification", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner), mosqueHandler.GetVerification)
	mosques.Get("/:id/verification/document", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner), mosqueHandler.DownloadVerificationDocument)

	// Members (100% free multi-panitia)
	mosques.Get("/:id/members", middleware.RequireMosqueRole(mosqueRepo), mosqueHandler.ListMembers)
	mosques.Post("/:id/members", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner), mosqueHandler.InviteMember)
	mosques.Patch("/:id/members/:user_id", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner), mosqueHandler.UpdateMemberRole)
	mosques.Delete("/:id/members/:user_id", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner), mosqueHandler.RemoveMember)

	// Events (Takmir)
	mosques.Post("/:id/events", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleCommittee), eventHandler.CreateEvent)
	mosques.Patch("/:id/events/:eid", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleCommittee), eventHandler.UpdateEvent)
	mosques.Delete("/:id/events/:eid", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleCommittee), eventHandler.DeleteEvent)
	mosques.Get("/:id/events/:eid/registrations", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleCommittee), eventHandler.ListEventRegistrations)
	mosques.Post("/:id/events/:eid/voucher-campaign", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleCommittee), voucherHandler.CreateCampaign)

	// Voucher Campaigns / Jumat Berkah (Takmir)
	mosques.Post("/:id/voucher-campaigns", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleCommittee), voucherHandler.CreateCampaign)
	mosques.Patch("/:id/voucher-campaigns/:cid", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleCommittee), voucherHandler.UpdateCampaign)
	mosques.Get("/:id/voucher-campaigns", middleware.RequireMosqueRole(mosqueRepo), voucherHandler.ListMosqueCampaigns)

	// Ledger (Takmir Private: template download, bulk import, reversal, reports)
	mosques.Get("/:id/ledger/template", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer), ledgerHandler.DownloadTemplate)
	mosques.Post("/:id/ledger/import", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer), ledgerHandler.ImportLedger)
	mosques.Get("/:id/ledger", middleware.RequireMosqueRole(mosqueRepo), ledgerHandler.ListEntries)
	mosques.Post("/:id/ledger/:lid/reversal", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer), ledgerHandler.CreateReversal)
	mosques.Get("/:id/reports", middleware.RequireMosqueRole(mosqueRepo), ledgerHandler.GetReports)

	// Duty Rosters (Takmir & Jamaah)
	mosques.Get("/:id/duty-rosters", dutyHandler.ListDutyRosters)
	mosques.Put("/:id/duty-rosters", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleCommittee), dutyHandler.SetDutyRosters)
	mosques.Get("/:id/duty-swaps", middleware.RequireMosqueRole(mosqueRepo), dutyHandler.ListSwaps)
	api.Post("/duty-rosters/:id/swaps", jwtManager.Protected(), dutyHandler.RequestSwap)
	api.Patch("/duty-swaps/:id", jwtManager.Protected(), dutyHandler.ProcessSwapDecision)

	// Donation Campaigns (Takmir)
	mosques.Post("/:id/donation-campaigns", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer), donationHandler.CreateCampaign)
	mosques.Patch("/:id/donation-campaigns/:cid", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer), donationHandler.UpdateCampaign)
	mosques.Post("/:id/donation-campaigns/:cid/cover", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer), donationHandler.UploadCampaignCover)
	mosques.Get("/:id/donations", middleware.RequireMosqueRole(mosqueRepo, domain.MemberRoleOwner, domain.MemberRoleTreasurer), donationHandler.ListMosqueDonations)

	// ==================== WEBHOOKS ====================
	api.Post("/webhooks/payment", donationHandler.HandlePaymentWebhook)
	api.Post("/webhooks/xendit", donationHandler.HandlePaymentWebhook)

	// ==================== ADMIN PUSAT ====================
	admin := api.Group("/admin", jwtManager.Protected(), middleware.RequireAdmin())
	admin.Get("/verifications", adminHandler.ListVerifications)
	admin.Get("/verifications/:id", adminHandler.GetVerification)
	admin.Get("/kyc-queue", adminHandler.ListVerifications)
	admin.Get("/verifications/:id/document", adminHandler.DownloadVerificationDocument)
	admin.Post("/verifications/:id/approve", adminHandler.ApproveVerification)
	admin.Post("/mosques/:id/verify", adminHandler.ApproveMosque)
	admin.Post("/verifications/:id/reject", adminHandler.RejectVerification)
	admin.Get("/webhooks", adminHandler.ListWebhooks)
	admin.Post("/webhooks/:id/replay", adminHandler.ReplayWebhook)
	admin.Get("/moderation/events", adminHandler.ListEventsForModeration)
	admin.Post("/moderation/events/:id/flag", adminHandler.FlagEvent)
	admin.Post("/moderation/events/:id/remove", adminHandler.RemoveEvent)
	admin.Post("/moderation/events/:id/restore", adminHandler.RestoreEvent)
	admin.Get("/mosques", adminHandler.ListMosques)
	admin.Post("/mosques/:id/suspend", adminHandler.SuspendMosque)
	admin.Post("/mosques/:id/unsuspend", adminHandler.UnsuspendMosque)
	admin.Get("/users", adminHandler.ListUsers)
	admin.Patch("/users/:id/status", adminHandler.UpdateUserStatus)
	admin.Get("/stats", adminHandler.GetStats)

	// 10. Start Server with Graceful Shutdown
	go func() {
		addr := fmt.Sprintf(":%s", cfg.AppPort)
		if err := app.Listen(addr); err != nil {
			log.Printf("Server shut down: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("Gracefully shutting down server...")
	cancelWorker()

	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
