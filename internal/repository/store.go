// internal/repository/store.go
package repository

import (
	"context"
	"time"
)

type Session interface {
	SetSession(ctx context.Context, key string, value []byte, ttl time.Duration) error

	CreateSession(ctx context.Context, key string, value []byte, ttl time.Duration) error
	UpdateSession(ctx context.Context, key string, value []byte, ttl time.Duration) error
	GetSession(ctx context.Context, key string) (string, time.Duration, error)
	DeleteSession(ctx context.Context, key string) error

	SetSessionWithTarget(ctx context.Context, host, username, password, key string, value []byte, ttl time.Duration) error
	GetSessionWithTarget(ctx context.Context, host, username, password, key string) (string, time.Duration, error)

	SaveSession(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	LoadSession(ctx context.Context, key string) (map[string]string, error)
	LoadSessionField(ctx context.Context, key, field string) (string, error)
	LoadSessionFields(ctx context.Context, key string, fields ...string) (map[string]*string, error)
	SessionTTL(ctx context.Context, key string) (time.Duration, error)
}

type Fw interface {
	FwSetSession(ctx context.Context, value string) error
	FwDeleteSession(ctx context.Context, value string) error

	FwCreateCache(ctx context.Context, value string) error
	FwDeleteCache(ctx context.Context, value string) error
}

type Cache interface {
	CreateCache(ctx context.Context, key string, value []byte, ttl time.Duration) error
	UpdateCache(ctx context.Context, key string, value []byte, ttl time.Duration) error
	GetCache(ctx context.Context, key string) (string, time.Duration, error)
	DeleteCache(ctx context.Context, key string) error
}
