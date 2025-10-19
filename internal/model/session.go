package model

import "time"

type SessionData struct {
	Host       string                 `json:"host"`
	Username   string                 `json:"username"`
	Password   string                 `json:"password"`
	Prefix     string                 `json:"prefix"`
	Key        string                 `json:"key"`
	Fields     map[string]interface{} `json:"fields"`
	Value      interface{}            `json:"value"`
	Field      string                 `json:"field"`
	TTLSeconds int                    `json:"TTL"` // "3m","1h" 문자열 자동 파싱
	TTL        time.Duration          `json:"-"`
}
