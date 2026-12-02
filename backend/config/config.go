package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

const (
	DefaultSystemUserID = "00000000-0000-7000-8000-000000000001"
)

type Config struct {
	AppPort          string
	AppEnv           string
	DBDSN            string
	RedisURL         string
	RedisAddr        string
	RedisPassword    string
	RedisDB          int
	RedisTLS         bool
	JWTSecret        string
	JWTAccessTTL     time.Duration
	JWTRefreshTTL    time.Duration
	UploadDir        string
	BaseURL          string
	SystemUserID     string
	FrontendURL      string
	TakmirURL        string
	CORSOrigins      string
	CaptchaEnabled   bool
	CaptchaProvider  string
	CaptchaSecretKey string
	SMTPHost         string
	SMTPPort         string
	SMTPUser         string
	SMTPPass         string
	SMTPFrom         string
	PaymentProvider    string
	XenditSecretKey    string
	XenditWebhookToken string
	S3Endpoint         string
	S3Region           string
	S3Bucket           string
	S3AccessKeyID      string
	S3SecretAccessKey  string
}

func LoadConfig() (*Config, error) {
	// Load .env if present
	for _, envFile := range []string{".env", "../.env", "../../.env"} {
		if err := godotenv.Load(envFile); err == nil {
			break
		}
	}

	appPort := getEnv("PORT", "8080")
	appEnv := getEnv("APP_ENV", "development")

	// Database DSN
	dbDSN := os.Getenv("DB_DSN")
	if dbDSN == "" {
		dbHost := getEnv("DB_HOST", "localhost")
		dbPort := getEnv("DB_PORT", "5432")
		dbUser := getEnv("DB_USER", "appuser")
		dbPass := getEnv("DB_PASSWORD", "secretpassword")
		dbName := getEnv("DB_NAME", "appdb")
		dbSSL := getEnv("DB_SSLMODE", "disable")
		dbDSN = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
			dbUser, dbPass, dbHost, dbPort, dbName, dbSSL)
	}

	// Redis
	redisURL := os.Getenv("REDIS_URL")
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisHost := getEnv("REDIS_HOST", "localhost")
		redisPort := getEnv("REDIS_PORT", "6379")
		redisAddr = fmt.Sprintf("%s:%s", redisHost, redisPort)
	}
	redisPassword := getEnv("REDIS_PASSWORD", "")
	redisDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))
	redisTLSStr := getEnv("REDIS_TLS", "false")
	redisTLS := redisTLSStr == "true" || redisTLSStr == "1"

	jwtSecret := getEnv("JWT_SECRET", "masjidgo-secret-super-key-2026")
	uploadDir := getEnv("UPLOAD_DIR", "./uploads")
	baseURL := getEnv("BASE_URL", "http://localhost:8080")

	systemUserID := getEnv("SYSTEM_USER_ID", DefaultSystemUserID)

	frontendURL := getEnv("FRONTEND_URL", "http://localhost:3000")
	takmirURL := os.Getenv("TAKMIR_URL")
	corsOrigins := os.Getenv("CORS_ORIGINS")
	captchaEnabledStr := getEnv("CAPTCHA_ENABLED", "false")
	captchaEnabled := captchaEnabledStr == "true" || captchaEnabledStr == "1"
	captchaProvider := getEnv("CAPTCHA_PROVIDER", "turnstile")
	captchaSecretKey := getEnv("CAPTCHA_SECRET_KEY", "")

	smtpHost := getEnv("SMTP_HOST", "")
	smtpPort := getEnv("SMTP_PORT", "587")
	smtpUser := getEnv("SMTP_USER", "")
	smtpPass := getEnv("SMTP_PASS", "")
	smtpFrom := getEnv("SMTP_FROM", "no-reply@masjidgo.id")

	paymentProvider := getEnv("PAYMENT_PROVIDER", "xendit")
	xenditSecretKey := getEnv("XENDIT_SECRET_KEY", "")
	xenditWebhookToken := getEnv("XENDIT_WEBHOOK_TOKEN", "")

	s3Endpoint := getEnv("S3_ENDPOINT", "")
	s3Region := getEnv("S3_REGION", "")
	s3Bucket := getEnv("S3_BUCKET", "")
	s3AccessKeyID := getEnv("S3_ACCESS_KEY_ID", "")
	s3SecretAccessKey := getEnv("S3_SECRET_ACCESS_KEY", "")

	return &Config{
		AppPort:            appPort,
		AppEnv:             appEnv,
		DBDSN:              dbDSN,
		RedisURL:           redisURL,
		RedisAddr:          redisAddr,
		RedisPassword:      redisPassword,
		RedisDB:            redisDB,
		RedisTLS:           redisTLS,
		JWTSecret:          jwtSecret,
		JWTAccessTTL:       15 * time.Minute,
		JWTRefreshTTL:      30 * 24 * time.Hour,
		UploadDir:          uploadDir,
		BaseURL:            baseURL,
		SystemUserID:       systemUserID,
		FrontendURL:        frontendURL,
		TakmirURL:          takmirURL,
		CORSOrigins:        corsOrigins,
		CaptchaEnabled:     captchaEnabled,
		CaptchaProvider:    captchaProvider,
		CaptchaSecretKey:   captchaSecretKey,
		SMTPHost:           smtpHost,
		SMTPPort:           smtpPort,
		SMTPUser:           smtpUser,
		SMTPPass:           smtpPass,
		SMTPFrom:           smtpFrom,
		PaymentProvider:    paymentProvider,
		XenditSecretKey:    xenditSecretKey,
		XenditWebhookToken: xenditWebhookToken,
		S3Endpoint:         s3Endpoint,
		S3Region:           s3Region,
		S3Bucket:           s3Bucket,
		S3AccessKeyID:      s3AccessKeyID,
		S3SecretAccessKey:  s3SecretAccessKey,
	}, nil
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
