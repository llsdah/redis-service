package redis

import (
	"context"
	"errors"
	"fmt"
	"log"
	"redis-service/internal/config"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	defaultRdb redis.UniversalClient
	clientPool sync.Map // key : "ip:port" -> value : *redis.Client
}

func NewRedisStore() *RedisStore {
	cfg := config.AppConfig.Redis

	var rdb redis.UniversalClient
	// 기본 redis 설정
	options := &redis.Options{
		Username: cfg.Username,
		Password: cfg.Password,
	}

	if cfg.Mode == "standalone" {
		options.Addr = cfg.Host

		// 기본 localhost Redis 연결
		client := redis.NewClient(options)
		rdb = client

		// 연결 테스트 (Standalone 모드)
		_, err := rdb.Ping(context.Background()).Result()
		if err != nil {
			// 에러 처리
			fmt.Println("Redis 연결 실패:", err)
			return nil
		}

	} else if cfg.Mode == "cluster" {
		clusterOptions := &redis.ClusterOptions{
			Addrs:    cfg.Nodes, // Redis 클러스터 노드 목록
			Password: cfg.Password,
			Username: cfg.Username, // 사용자명이 비어있다면 빈 문자열이 됨
		}

		// 클러스터 모드 클라이언트 생성
		clusterClient := redis.NewClusterClient(clusterOptions)

		rdb = clusterClient
		// 연결 테스트
		_, err := rdb.Ping(context.Background()).Result()
		if err != nil {
			// 에러 처리
			fmt.Println("Redis 클러스터 연결 실패:", err)
			return nil
		}

	} else {
		fmt.Println("Redis mode error")
		return nil
	}

	return &RedisStore{defaultRdb: rdb}
}

// set key-value 저장, 0 TTL
// redis는 비동기/병렬성 고려 context.Context 로 받는다

func (r *RedisStore) SetSession(ctx context.Context, key string, value []byte, ttl time.Duration) error {

	sessionKey := "session:" + key

	return r.defaultRdb.Set(ctx, sessionKey, value, ttl).Err()
}

// localhost 입력, 조회
func (r *RedisStore) CreateSession(ctx context.Context, key string, value []byte, ttl time.Duration) error {

	sessionKey := "session:" + key

	result, err := r.defaultRdb.SetNX(ctx, sessionKey, value, ttl).Result()

	if err != nil {
		return fmt.Errorf("redis error: %w", err)
	}

	if result {
		log.Println("Key set successfully")
		return nil
	} else {
		log.Println("Key already exists, not overwritten")
		return fmt.Errorf("session key '%s' already exists", sessionKey)
	}

}

// localhost 입력, 조회
func (r *RedisStore) UpdateSession(ctx context.Context, key string, value []byte, ttl time.Duration) error {

	sessionKey := "session:" + key

	return r.defaultRdb.SetXX(ctx, sessionKey, value, ttl).Err()
}

func (r *RedisStore) GetSession(ctx context.Context, key string) (string, time.Duration, error) {
	sessionKey := "session:" + key

	val, err := r.defaultRdb.Get(ctx, sessionKey).Result()

	if err == redis.Nil {
		return "", 0, ErrSessionKeyNotFound // 🔥 키 없음 명시적 처리
	}

	if err != nil {
		return "", 0, err
	}

	ttl, err := r.defaultRdb.TTL(ctx, sessionKey).Result()
	if err != nil {
		return val, 0, nil // TTL 조회 실패지만 값은 반환
	}

	return val, ttl, nil
}

func (r *RedisStore) DeleteSession(ctx context.Context, key string) error {
	sessionKey := "session:" + key

	return r.defaultRdb.Del(ctx, sessionKey).Err()
}

// 내부용 : IP:PORT 기준 레디스 클라이언트 가져오지 (없으면 새로 연결)
func (r *RedisStore) getClient(host string, username string, password string) *redis.Client {
	if client, ok := r.clientPool.Load(host); ok {
		return client.(*redis.Client)
	}

	// 새연결
	newClient := redis.NewClient(&redis.Options{
		Addr:     host,
		Username: username,
		Password: password,
	})

	r.clientPool.Store(host, newClient)

	return newClient

}

// ip port 기반 연결
func (r *RedisStore) SetSessionWithTarget(ctx context.Context, host, username, password, key string, value []byte, ttl time.Duration) error {

	client := r.getClient(host, username, password)

	return client.Set(ctx, key, value, ttl).Err()
}

func (r *RedisStore) GetSessionWithTarget(ctx context.Context, host, username, password, key string) (string, time.Duration, error) {

	client := r.getClient(host, username, password)

	val, err := client.Get(ctx, key).Result()

	if err == redis.Nil {
		return "", 0, ErrSessionKeyNotFound // 🔥 키 없음 명시적 처리
	}

	if err != nil {
		return "", 0, err
	}

	ttl, err := client.TTL(ctx, key).Result()
	if err != nil {
		return val, 0, nil // TTL 조회 실패지만 값은 반환
	}

	// 4. 반환
	return val, ttl, nil
}

// 커넥션 체크용
func (r *RedisStore) Ping(ctx context.Context) error {
	if r == nil || r.defaultRdb == nil {
		return errors.New("redis store not initialized")
	}
	return r.defaultRdb.Ping(ctx).Err()
}

var (
	// 무제한/0/음수 TTL 금지
	ErrSessionKeyNotFound = errors.New("session key not found in Redis")
	ErrTTLUnlimited       = errors.New("invalid TTL: must be > 0 (unlimited not allowed)")
)

func (r *RedisStore) SaveSession(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	/**
	// 향후 prefix 정책확인 후 쌩각
	fwAuthoried := r.fwAuthorizedCheck(ctx, "session", key)
	if fwAuthoried != nil {
		return fwAuthoried
	}
	*/

	// JSON으로 직렬화해서 저장 (value가 어떤 타입이든!)
	convertv, converterr := toMapStringInterface(value)

	if converterr != nil {
		return converterr
	}

	log.Printf("SaveSession : %v", convertv)

	sessionKey := "session:" + key

	ttlSeconds := int64(ttl / time.Second)

	args := make([]interface{}, 0, 1+len(convertv)*2)
	args = append(args, ttlSeconds)
	for field, raw := range convertv {
		if field == "" {
			return fmt.Errorf("empty field name")
		}
		ser, err := toRedisString(raw) // ★ 직렬화 규칙 적용
		if err != nil {
			return fmt.Errorf("serialize field %q: %w", field, err)
		}
		args = append(args, field, ser)
	}
	_, err := hsetWithTTL.Run(ctx, r.defaultRdb, []string{sessionKey}, args...).Result()

	/**
	trxpipe := r.defaultRdb.TxPipeline()
	trxpipe.HSet(ctx, sessionKey, value)
	trxpipe.Expire(ctx, sessionKey, 30*time.Minute)
	_, err := trxpipe.Exec(ctx)
	*/
	return err

}

var hsetWithTTL = redis.NewScript(`
local ttl = tonumber(ARGV[1])
if not ttl or ttl <= 0 then
  return redis.error_reply("invalid ttl: must be > 0")
end
-- 필드가 있는 경우에만 HSET (ARGV[2]부터 field/value 쌍)
if #ARGV >= 3 then
  redis.call("HSET", KEYS[1], unpack(ARGV, 2))
end
-- ttl > 0 이면 만료 설정
if ttl and ttl > 0 then
  redis.call("EXPIRE", KEYS[1], ttl)
end
return 1
`)

func (r *RedisStore) LoadSession(ctx context.Context, key string) (map[string]string, error) {
	sessionKey := "session:" + key

	// 타입 체크
	t, err := r.defaultRdb.Type(ctx, sessionKey).Result()
	if err != nil {
		return nil, err
	}
	if t == "none" {
		log.Printf("[WARN] LoadSession: key not found, sessionKey=%s", sessionKey)

		return nil, errors.New("session key , it dosen't exist")
	}

	if t != "hash" {
		return nil, errors.New("session key is not a correct type")
	}

	m, err := r.defaultRdb.HGetAll(ctx, sessionKey).Result()

	if err != nil {
		return nil, err
	}
	return m, nil

}

func (r *RedisStore) LoadSessionField(ctx context.Context, key, field string) (string, error) {
	sessionKey := "session:" + key
	log.Printf("sessionKey : %s", sessionKey)
	val, err := r.defaultRdb.HGet(ctx, sessionKey, field).Result()
	if err == redis.Nil {
		log.Printf("[WARN] LoadSessionField: key not found, field=%s", field)

		return "", errors.New("session field, it doesn't exist") // 필드가 없습니다.
	}
	return val, err
}

// 여러 필드 한번에 읽기 (존재하지 않는 필드는 nil로 채워짐)
func (r *RedisStore) LoadSessionFields(ctx context.Context, key string, fields ...string) (map[string]*string, error) {
	sessionKey := "session:" + key
	res, err := r.defaultRdb.HMGet(ctx, sessionKey, fields...).Result()
	if err != nil {
		return nil, err
	}
	out := make(map[string]*string, len(fields))
	for i, v := range res {
		if v == nil {
			log.Printf("[WARN] LoadSessionField: key not found, field=%s", v)

			return nil, errors.New("session field, it doesn't exist") // 필드가 없습니다.

			//out[fields[i]] = nil
			//continue
		}
		s := v.(string)
		out[fields[i]] = &s
	}

	return out, nil
}

// TTL 남은 시간 조회 (없으면 (0, nil), 무제한이면 -1 반환)
func (r *RedisStore) SessionTTL(ctx context.Context, key string) (time.Duration, error) {
	sessionKey := "session:" + key
	d, err := r.defaultRdb.TTL(ctx, sessionKey).Result()
	if err != nil {
		return 0, err
	}
	// d == -2 (없음), d == -1 (무제한) 는 그대로 전달
	return d, nil
}
