package redis

import (
	"context"
	"errors"
	"fmt"
	"log"
	"redis-service/internal/config"
)

// Rest API 별도 세션관리
func (r *RedisStore) FwSetSession(ctx context.Context, value string) error {
	wfCfg := config.AppConfig.FW

	err := r.defaultRdb.SAdd(ctx, wfCfg.ValidSessionKeys, value).Err()

	if err != nil {
		return fmt.Errorf("fail to add : %s ", value)
	}

	return nil

}

func (r *RedisStore) FwDeleteSession(ctx context.Context, value string) error {
	wfCfg := config.AppConfig.FW

	removed, err := r.defaultRdb.SRem(ctx, wfCfg.ValidSessionKeys, value).Result()
	if err != nil {
		return fmt.Errorf("failed to remove value from redis set (%s): %w", wfCfg.ValidSessionKeys, err)
	}

	if removed == 0 {
		// 필요하다면 로그 출력 또는 무시
		log.Printf("value '%s' not found in set '%s'", value, wfCfg.ValidSessionKeys)
	}

	return nil
}

// Rest API 별도 세션관리
func (r *RedisStore) FwCreateCache(ctx context.Context, value string) error {
	wfCfg := config.AppConfig.FW

	err := r.defaultRdb.SAdd(ctx, wfCfg.ValidCacheKeys, value).Err()

	if err != nil {
		return fmt.Errorf("fail to add cache key : %s ", wfCfg.ValidCacheKeys)
	}
	return nil

}

func (r *RedisStore) FwDeleteCache(ctx context.Context, value string) error {
	wfCfg := config.AppConfig.FW

	removed, err := r.defaultRdb.SRem(ctx, wfCfg.ValidCacheKeys, value).Result()
	if err != nil {
		return fmt.Errorf("failed to remove cache value from redis set (%s): %w", wfCfg.ValidCacheKeys, err)
	}

	if removed == 0 {
		// 필요하다면 로그 출력 또는 무시
		log.Printf("value '%s' not found in cache set '%s'", value, wfCfg.ValidSessionKeys)
	}

	return nil
}

func (r *RedisStore) DONTUSEfwAuthorizedCheck(ctx context.Context, redisType, key string) error {
	cfg := config.AppConfig.FW

	var checkKey string

	if redisType == "session" {
		checkKey = cfg.ValidSessionKeys
	} else if redisType == "cache" {
		checkKey = cfg.ValidCacheKeys
	}

	// fw key 존재여부
	exists, err := r.defaultRdb.Exists(ctx, checkKey).Result()

	if err != nil {
		return fmt.Errorf("failed to exist fw main key : %w", err)
	}

	if exists == 0 {
		return fmt.Errorf("this key is not registered by fw")
	}

	// app key 존재 여부
	isAuthoried, err := r.defaultRdb.SIsMember(ctx, checkKey, key).Result()
	if err != nil {
		return fmt.Errorf("failed to check fw set : %w", err)
	} else if !isAuthoried {
		return errors.New("unauthorized: key not in authdata")
	}

	return nil
}
