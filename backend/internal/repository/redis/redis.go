package redis

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/kelompok-k04/masjidgo-backend/config"
	"github.com/redis/go-redis/v9"
)

var (
	flashClaimScript = redis.NewScript(`
		local quotaKey = KEYS[1]
		local claimedKey = KEYS[2]
		local userID = ARGV[1]

		-- 1. Check if user already claimed
		if redis.call('SISMEMBER', claimedKey, userID) == 1 then
			return -1
		end

		-- 2. Check quota
		local quota = tonumber(redis.call('GET', quotaKey) or "0")
		if quota <= 0 then
			return 0
		end

		-- 3. Decrement quota and record user
		redis.call('DECR', quotaKey)
		redis.call('SADD', claimedKey, userID)

		return 1
	`)
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient(cfg *config.Config) (*RedisClient, error) {
	var opts *redis.Options
	if cfg.RedisURL != "" {
		var err error
		opts, err = redis.ParseURL(cfg.RedisURL)
		if err != nil {
			return nil, fmt.Errorf("failed to parse redis url: %w", err)
		}
		if cfg.RedisTLS && opts.TLSConfig == nil {
			opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
		}
	} else {
		opts = &redis.Options{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		}
		if cfg.RedisTLS {
			opts.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
		}
	}

	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisClient{client: client}, nil
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}

func (r *RedisClient) Client() *redis.Client {
	return r.client
}

// FlashClaim executes the atomic voucher claim Lua script
// Returns:
// -1: ALREADY_CLAIMED
//  0: QUOTA_EXHAUSTED
//  1: SUCCESS
func (r *RedisClient) FlashClaim(ctx context.Context, campaignID, userID string) (int64, error) {
	quotaKey := fmt.Sprintf("voucher:quota:%s", campaignID)
	claimedKey := fmt.Sprintf("voucher:claimed:%s", campaignID)

	res, err := flashClaimScript.Run(ctx, r.client, []string{quotaKey, claimedKey}, userID).Int64()
	if err != nil {
		return 0, err
	}

	return res, nil
}

// RollbackFlashClaim rolls back quota decrement and user claim set in Redis
func (r *RedisClient) RollbackFlashClaim(ctx context.Context, campaignID, userID string) error {
	quotaKey := fmt.Sprintf("voucher:quota:%s", campaignID)
	claimedKey := fmt.Sprintf("voucher:claimed:%s", campaignID)

	pipe := r.client.Pipeline()
	pipe.Incr(ctx, quotaKey)
	pipe.SRem(ctx, claimedKey, userID)
	_, err := pipe.Exec(ctx)
	return err
}

// InitCampaignQuota initializes quota if not yet present
func (r *RedisClient) InitCampaignQuota(ctx context.Context, campaignID string, quota int, ttl time.Duration) error {
	quotaKey := fmt.Sprintf("voucher:quota:%s", campaignID)
	// Use SetNX to avoid overwriting ongoing campaign
	return r.client.SetNX(ctx, quotaKey, quota, ttl).Err()
}

// SetCampaignQuota force sets campaign quota
func (r *RedisClient) SetCampaignQuota(ctx context.Context, campaignID string, quota int, ttl time.Duration) error {
	quotaKey := fmt.Sprintf("voucher:quota:%s", campaignID)
	return r.client.Set(ctx, quotaKey, quota, ttl).Err()
}

// Secret Cache
func (r *RedisClient) SetTicketSecret(ctx context.Context, regID, secret string, ttl time.Duration) error {
	key := fmt.Sprintf("ticket:secret:%s", regID)
	return r.client.Set(ctx, key, secret, ttl).Err()
}

func (r *RedisClient) GetTicketSecret(ctx context.Context, regID string) (string, error) {
	key := fmt.Sprintf("ticket:secret:%s", regID)
	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return val, err
}

func (r *RedisClient) SetVoucherSecret(ctx context.Context, claimID, secret string, ttl time.Duration) error {
	key := fmt.Sprintf("voucher:secret:%s", claimID)
	return r.client.Set(ctx, key, secret, ttl).Err()
}

func (r *RedisClient) GetVoucherSecret(ctx context.Context, claimID string) (string, error) {
	key := fmt.Sprintf("voucher:secret:%s", claimID)
	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return val, err
}

// Checkin & Redeem Locking via SET NX
// Returns true if key was set (first time), false if key already existed
func (r *RedisClient) SetNXCheckin(ctx context.Context, regID string, ttl time.Duration) (bool, error) {
	key := fmt.Sprintf("checkin:%s", regID)
	return r.client.SetNX(ctx, key, "1", ttl).Result()
}

func (r *RedisClient) SetNXRedeem(ctx context.Context, claimID string, ttl time.Duration) (bool, error) {
	key := fmt.Sprintf("redeem:%s", claimID)
	return r.client.SetNX(ctx, key, "1", ttl).Result()
}

// Email Verification & Rate Limit
func (r *RedisClient) SetEmailVerificationToken(ctx context.Context, token, userID string, ttl time.Duration) error {
	key := fmt.Sprintf("email_verify:%s", token)
	return r.client.Set(ctx, key, userID, ttl).Err()
}

func (r *RedisClient) GetEmailVerificationToken(ctx context.Context, token string) (string, error) {
	key := fmt.Sprintf("email_verify:%s", token)
	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return val, err
}

func (r *RedisClient) DelEmailVerificationToken(ctx context.Context, token string) error {
	key := fmt.Sprintf("email_verify:%s", token)
	return r.client.Del(ctx, key).Err()
}

func (r *RedisClient) SetEmailResendLimit(ctx context.Context, email string, ttl time.Duration) (bool, error) {
	key := fmt.Sprintf("email_resend_limit:%s", email)
	return r.client.SetNX(ctx, key, "1", ttl).Result()
}

// Password Reset & Rate Limit
func (r *RedisClient) SetPasswordResetToken(ctx context.Context, token, userID string, ttl time.Duration) error {
	key := fmt.Sprintf("password_reset:%s", token)
	return r.client.Set(ctx, key, userID, ttl).Err()
}

func (r *RedisClient) GetPasswordResetToken(ctx context.Context, token string) (string, error) {
	key := fmt.Sprintf("password_reset:%s", token)
	val, err := r.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return val, err
}

func (r *RedisClient) DelPasswordResetToken(ctx context.Context, token string) error {
	key := fmt.Sprintf("password_reset:%s", token)
	return r.client.Del(ctx, key).Err()
}

func (r *RedisClient) SetPasswordResetLimit(ctx context.Context, email string, ttl time.Duration) (bool, error) {
	key := fmt.Sprintf("password_reset_limit:%s", email)
	return r.client.SetNX(ctx, key, "1", ttl).Result()
}

func tokenBlacklistKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return fmt.Sprintf("blacklist:token:%s", hex.EncodeToString(sum[:]))
}

// BlacklistToken stores a revoked JWT token hash in Redis until its expiration.
func (r *RedisClient) BlacklistToken(ctx context.Context, token string, ttl time.Duration) error {
	if r == nil || r.client == nil || token == "" || ttl <= 0 {
		return nil
	}
	return r.client.Set(ctx, tokenBlacklistKey(token), "1", ttl).Err()
}

// IsTokenBlacklisted checks whether a JWT token has been revoked.
func (r *RedisClient) IsTokenBlacklisted(ctx context.Context, token string) (bool, error) {
	if r == nil || r.client == nil || token == "" {
		return false, nil
	}
	n, err := r.client.Exists(ctx, tokenBlacklistKey(token)).Result()
	return n > 0, err
}

