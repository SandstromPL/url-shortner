package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client is the shared Redis client. Thread-safe, reuse across the app.
var Client *redis.Client

// Connect initialises the Redis client from REDIS_URL env var.
func Connect() error {
	url := os.Getenv("REDIS_URL")
	if url == "" {
		return fmt.Errorf("REDIS_URL env variable is not set")
	}

	opts, err := redis.ParseURL(url)
	if err != nil {
		return fmt.Errorf("parsing REDIS_URL: %w", err)
	}

	Client = redis.NewClient(opts)

	// Confirm connection
	if err := Client.Ping(context.Background()).Err(); err != nil {
		return fmt.Errorf("failed to ping Redis: %w", err)
	}

	return nil
}

// Close releases the shared Redis client if it exists.
func Close() error {
	if Client == nil {
		return nil
	}

	err := Client.Close()
	Client = nil
	return err
}

// ---- Cache helpers --------------------------------------------------------

const cacheTTL = 1 * time.Hour

// LinkValue is the cached representation of a short link.
// We keep the link ID so redirect cache hits can still write analytics correctly.
type LinkValue struct {
	LinkID    string     `json:"link_id"`
	LongURL   string     `json:"long_url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// SetLink stores a short code → link metadata mapping in Redis with a 1h TTL.
func SetLink(ctx context.Context, code string, value LinkValue) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return Client.Set(ctx, "code:"+code, payload, cacheTTL).Err()
}

// GetLink retrieves link metadata for a short code from Redis.
// Returns (nil, redis.Nil) if the key does not exist.
func GetLink(ctx context.Context, code string) (*LinkValue, error) {
	raw, err := Client.Get(ctx, "code:"+code).Result()
	if err != nil {
		return nil, err
	}

	var value LinkValue
	if err := json.Unmarshal([]byte(raw), &value); err != nil {
		return nil, err
	}

	return &value, nil
}

// DeleteURL removes a short code from the Redis cache (e.g. on link delete).
func DeleteURL(ctx context.Context, code string) error {
	return Client.Del(ctx, "code:"+code).Err()
}

// ---- Rate limiting --------------------------------------------------------

// AllowRequest implements a simple sliding-window counter per IP.
// Returns true if the request is allowed (under limit), false if throttled.
func AllowRequest(ctx context.Context, ip string, limit int, window time.Duration) (bool, error) {
	key := "ratelimit:" + ip

	count, err := Client.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}

	// On the first increment, set the expiry window
	if count == 1 {
		Client.Expire(ctx, key, window)
	}

	return count <= int64(limit), nil
}
