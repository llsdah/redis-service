package redis

import (
	"context"
	"encoding/json"
	"errors"
	"redis-service/internal/config"
	"time"

	"github.com/redis/go-redis/v9"
)

func (r *RedisStore) CreateCache(ctx context.Context, key string, value []byte, ttl time.Duration) error {

	cacheKey := "cache:" + key

	return r.defaultRdb.SetNX(ctx, cacheKey, value, ttl).Err()
}

func (r *RedisStore) UpdateCache(ctx context.Context, key string, value []byte, ttl time.Duration) error {

	cacheKey := "cache:" + key

	return r.defaultRdb.SetXX(ctx, cacheKey, value, ttl).Err()
}

func (r *RedisStore) GetCache(ctx context.Context, key string) (string, time.Duration, error) {

	cacheKey := "cache:" + key
	val, err := r.defaultRdb.Get(ctx, cacheKey).Result()
	if err != redis.Nil {
		return "", 0, nil // cache miss
	}
	if err != nil {
		return "", 0, err
	}

	ttl, err := r.defaultRdb.TTL(ctx, cacheKey).Result()

	if err != nil {
		return val, 0, err // TTL 조회 실패지만 값은 반환
	}

	return val, ttl, nil
}

func (r *RedisStore) DeleteCache(ctx context.Context, key string) error {
	cacheKey := "cache:" + key
	return r.defaultRdb.Del(ctx, cacheKey).Err()
}

// ip port 기반 연결
func (r *RedisStore) CreateCacheWithTarget(ctx context.Context, host, username, password, key string, value interface{}, ttlSeconds int) error {
	client := r.getClient(host, username, password)

	var ttl time.Duration

	if ttlSeconds < 0 {
		ttlSeconds = 0 // 무제한
	} else if ttlSeconds == 0 {
		ttlSeconds = int(config.AppConfig.Redis.DefaultTTLSeconds) // 기본 값 10분
	}

	ttl = time.Duration(ttlSeconds) * time.Second

	return client.Set(ctx, key, value, time.Duration(ttl)*time.Second).Err()
}

func (r *RedisStore) GetCacheWithTarget(ctx context.Context, host, username, password, key string) (map[string]interface{}, int, error) {
	client := r.getClient(host, username, password)

	val, err := client.Get(ctx, key).Result()

	if err == redis.Nil {
		return nil, 0, ErrCacheKeyNotFound // 🔥 키 없음 명시적 처리
	}

	if err != nil {
		return nil, 0, err
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		// 파싱 에러 처리
		return nil, 0, err
	}

	ttl, err := client.TTL(ctx, key).Result()
	if err != nil {
		return data, 0, nil // TTL 조회 실패지만 값은 반환
	}

	var ttlSec int
	switch {
	case ttl <= 0:
		ttlSec = 0 // 무제한 또는 key 없음 → 0으로 처리
	default:
		ttlSec = int(ttl.Seconds())
	}

	// 4. 반환
	return data, ttlSec, nil
}

var ErrCacheKeyNotFound = errors.New("cache key not found in Redis")
