package ratelimit

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	rldom "gateway-service/internal/domain/ratelimit"

	"github.com/redis/go-redis/v9"
)

const tokenBucketLua = `
local key = KEYS[1]

local now = tonumber(ARGV[1])
local capacity = tonumber(ARGV[2])
local refill_rate = tonumber(ARGV[3])

local bucket = redis.call("HMGET", key, "tokens", "last_refill")

local tokens = tonumber(bucket[1])
local last_refill = tonumber(bucket[2])

if tokens == nil then
    tokens = capacity
    last_refill = now
end

local elapsed = now - last_refill
tokens = math.min(capacity, tokens + (elapsed * refill_rate))

local allowed = 0
if tokens >= 1 then
    tokens = tokens - 1
    allowed = 1
end

redis.call("HMSET", key, "tokens", tokens, "last_refill", now)
redis.call("EXPIRE", key, math.ceil(capacity / refill_rate) * 2)

return { allowed, tokens }
`

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(addr, password string, db int) *RedisStore {
	return &RedisStore{
		client: redis.NewClient(&redis.Options{
			Addr:     strings.TrimSpace(addr),
			Password: password,
			DB:       db,
		}),
	}
}

func (r *RedisStore) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *RedisStore) ConsumeToken(
	ctx context.Context,
	profileID string,
	tier string,
	capacity int,
	refillRatePerSecond float64,
	now time.Time,
) (rldom.BucketDecision, error) {
	key := redisKey(profileID, tier)
	result, err := r.client.Eval(
		ctx,
		tokenBucketLua,
		[]string{key},
		now.Unix(),
		capacity,
		refillRatePerSecond,
	).Result()
	if err != nil {
		return rldom.BucketDecision{}, err
	}

	values, ok := result.([]interface{})
	if !ok || len(values) != 2 {
		return rldom.BucketDecision{}, fmt.Errorf("invalid lua response shape")
	}

	allowed, err := toFloat(values[0])
	if err != nil {
		return rldom.BucketDecision{}, fmt.Errorf("parse allowed value: %w", err)
	}

	remainingTokens, err := toFloat(values[1])
	if err != nil {
		return rldom.BucketDecision{}, fmt.Errorf("parse remaining tokens: %w", err)
	}

	return rldom.BucketDecision{
		Allowed:         allowed == 1,
		RemainingTokens: remainingTokens,
	}, nil
}

func redisKey(profileID, tier string) string {
	return fmt.Sprintf(
		"ratelimit:%s:%s",
		strings.TrimSpace(profileID),
		strings.ToLower(strings.TrimSpace(tier)),
	)
}

func toFloat(raw interface{}) (float64, error) {
	switch v := raw.(type) {
	case int64:
		return float64(v), nil
	case float64:
		return v, nil
	case string:
		n, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, err
		}
		return n, nil
	case []byte:
		n, err := strconv.ParseFloat(string(v), 64)
		if err != nil {
			return 0, err
		}
		return n, nil
	default:
		return 0, fmt.Errorf("unsupported type %T", raw)
	}
}
