package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"redis-service/internal/config"
	"redis-service/internal/model"
	"redis-service/internal/repository"
)

type CacheService struct {
	store repository.Cache
}

func NewCacheService(store repository.Cache) *CacheService {
	return &CacheService{
		store: store,
	}
}

func (s *CacheService) CreateCache(ctx context.Context, data model.CacheData) error {

	// key 검증
	if data.Key == "" {
		return errors.New("need to cache key")
	}

	// TTL 검증 및 기본값
	var ttl time.Duration

	if data.TTLSeconds < 0 {
		data.TTLSeconds = 0
	} else if data.TTLSeconds == 0 {
		data.TTLSeconds = int(config.AppConfig.Redis.DefaultTTLSeconds)
	}

	ttl = time.Duration(data.TTLSeconds) * time.Second

	// value type 체크

	// JSON으로 직렬화해서 저장 (value가 어떤 타입이든!)
	value, err := json.Marshal(data.Value)
	if err != nil {
		// 로그
		return err
	}

	return s.store.CreateCache(ctx, data.Key, value, ttl)
}

func (s *CacheService) UpdateCache(ctx context.Context, data model.CacheData) error {

	// key 검증
	if data.Key == "" {
		return errors.New("need to cache key")
	}

	// TTL 검증 및 기본값
	var ttl time.Duration

	if data.TTLSeconds < 0 {
		data.TTLSeconds = 0
	} else if data.TTLSeconds == 0 {
		data.TTLSeconds = int(config.AppConfig.Redis.DefaultTTLSeconds)
	}

	ttl = time.Duration(data.TTLSeconds) * time.Second

	// value type 체크

	// JSON으로 직렬화해서 저장 (value가 어떤 타입이든!)
	value, err := json.Marshal(data.Value)
	if err != nil {
		// 로그
		return err
	}

	return s.store.UpdateCache(ctx, data.Key, value, ttl)
}

func (s *CacheService) GetCache(ctx context.Context, key string) (interface{}, int, error) {
	// key 검증
	if key == "" {
		return nil, 0, errors.New("need to cache key")
	}

	// 값 검증
	val, ttl, err := s.store.GetCache(ctx, key)

	if err != nil {
		return nil, 0, err
	}
	if val == "" {
		return nil, 0, errors.New("cache value is empty") // cache miss
	}
	// 값이 JSON으로 저장되어 있으므로, interface{}로 언마샬
	var result interface{}
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		return nil, 0, errors.New("JSON unmarshal error : " + err.Error())
	}

	// 시간 변환 why?
	var ttlSec int
	switch {
	case ttl <= 0:
		ttlSec = 0 // 무제한 또는 key 없음 → 0으로 처리
	default:
		ttlSec = int(ttl.Seconds())
	}

	return result, ttlSec, err
}

func (s *CacheService) DeleteCache(ctx context.Context, key string) error {
	// key 검증
	if key == "" {
		return errors.New("need to cache key")
	}

	return s.store.DeleteCache(ctx, key)
}

// ✅ 타겟 Redis에 저장
func (s *CacheService) CreateCacheWithTarget(ctx context.Context, host string, username string, password string, key string, value string, ttl int) error {
	if storeWithTarget, ok := s.store.(interface {
		CreateCacheWithTarget(context.Context, string, string, string, string, string, int) error
	}); ok {
		return storeWithTarget.CreateCacheWithTarget(ctx, host, username, password, key, value, ttl)
	}
	return ErrCacheUnsupportedTarget
}

// ✅ 타겟 Redis에서 조회
func (s *CacheService) GetCacheWithTarget(ctx context.Context, host, username, password, key string) (string, int, error) {
	if storeWithTarget, ok := s.store.(interface {
		GetCacheWithTarget(context.Context, string, string, string, string) (string, int, error)
	}); ok {
		return storeWithTarget.GetCacheWithTarget(ctx, host, username, password, key)
	}
	return "", 0, ErrCacheUnsupportedTarget
}

// 사용자 정의 에러
var ErrCacheUnsupportedTarget = fmt.Errorf("store does not support target-based Redis access")
