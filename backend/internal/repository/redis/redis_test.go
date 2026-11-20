package redis

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/kelompok-k04/masjidgo-backend/config"
)

func getTestRedisConfig() *config.Config {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "127.0.0.1:6380"
	}
	return &config.Config{
		RedisAddr: addr,
		RedisDB:   1, // Use DB 1 for testing
	}
}

func TestFlashClaimLua(t *testing.T) {
	cfg := getTestRedisConfig()

	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skipf("skipping redis test (cannot connect): %v", err)
		return
	}
	defer client.Close()

	ctx := context.Background()
	_ = client.Client().FlushDB(ctx).Err()

	campaignID := "test-camp-01"
	userID1 := "user-01"
	userID2 := "user-02"

	// Init quota to 1
	err = client.InitCampaignQuota(ctx, campaignID, 1, time.Minute)
	if err != nil {
		t.Fatalf("failed to init quota: %v", err)
	}

	// First claim by user 1 -> should succeed (return 1)
	res1, err := client.FlashClaim(ctx, campaignID, userID1)
	if err != nil {
		t.Fatalf("flash claim failed: %v", err)
	}
	if res1 != 1 {
		t.Fatalf("expected res1 = 1, got %d", res1)
	}

	// Repeat claim by user 1 -> should return -1 (ALREADY_CLAIMED)
	resDuplicate, err := client.FlashClaim(ctx, campaignID, userID1)
	if err != nil {
		t.Fatalf("flash claim failed: %v", err)
	}
	if resDuplicate != -1 {
		t.Fatalf("expected resDuplicate = -1, got %d", resDuplicate)
	}

	// Claim by user 2 -> quota exhausted (return 0)
	resExhausted, err := client.FlashClaim(ctx, campaignID, userID2)
	if err != nil {
		t.Fatalf("flash claim failed: %v", err)
	}
	if resExhausted != 0 {
		t.Fatalf("expected resExhausted = 0, got %d", resExhausted)
	}

	// Test Rollback: rollback user 1
	err = client.RollbackFlashClaim(ctx, campaignID, userID1)
	if err != nil {
		t.Fatalf("rollback failed: %v", err)
	}

	// Now user 2 can claim!
	res2, err := client.FlashClaim(ctx, campaignID, userID2)
	if err != nil {
		t.Fatalf("flash claim after rollback failed: %v", err)
	}
	if res2 != 1 {
		t.Fatalf("expected res2 = 1, got %d", res2)
	}
}

func TestEmailVerificationAndRateLimit(t *testing.T) {
	cfg := getTestRedisConfig()

	client, err := NewRedisClient(cfg)
	if err != nil {
		t.Skipf("skipping redis test (cannot connect): %v", err)
		return
	}
	defer client.Close()

	ctx := context.Background()

	token := "sample-verify-token-12345"
	userID := "01931d80-1234-7000-8000-000000000001"

	// 1. Set and get token
	if err := client.SetEmailVerificationToken(ctx, token, userID, 24*time.Hour); err != nil {
		t.Fatalf("failed to set email verification token: %v", err)
	}

	gotID, err := client.GetEmailVerificationToken(ctx, token)
	if err != nil {
		t.Fatalf("failed to get email verification token: %v", err)
	}
	if gotID != userID {
		t.Fatalf("expected userID %s, got %s", userID, gotID)
	}

	// 2. Del token
	if err := client.DelEmailVerificationToken(ctx, token); err != nil {
		t.Fatalf("failed to del email verification token: %v", err)
	}

	gotID2, err := client.GetEmailVerificationToken(ctx, token)
	if err != nil {
		t.Fatalf("failed to get deleted token: %v", err)
	}
	if gotID2 != "" {
		t.Fatalf("expected empty token after delete, got %s", gotID2)
	}

	// 3. Rate limit (60s)
	email := "test-limit@example.com"
	allowed1, err := client.SetEmailResendLimit(ctx, email, 60*time.Second)
	if err != nil || !allowed1 {
		t.Fatalf("expected first rate limit check to be allowed: %v, %v", allowed1, err)
	}

	allowed2, err := client.SetEmailResendLimit(ctx, email, 60*time.Second)
	if err != nil || allowed2 {
		t.Fatalf("expected second rate limit check to be rejected: %v, %v", allowed2, err)
	}
}

