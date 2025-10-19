package model

import "time"

type CacheData struct {
	Key        string        `json:"key"`
	Value      interface{}   `json:"value"`
	TTLSeconds int           `json:"TTL"` // "3m","1h" 문자열 자동 파싱
	TTL        time.Duration `json:"-"`
}
