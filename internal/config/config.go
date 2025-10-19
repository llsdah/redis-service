package config

import (
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Application struct {
		Environment         string `yaml:"environment"`
		Name                string `yaml:"name"`
		HeaderName          string `yaml:"header_name"`
		SessionIDHeaderName string `yaml:"session_id_header_name"`
		GroupCode           string `yaml:"group_code"`
		GrpcPort            int    `yaml:"grpc_port"`
		HttpPort            int    `yaml:"http_port"`
		Log                 struct {
			Topic   string `yaml:"topic"`
			Inbound struct {
				Request  string `yaml:"request"`
				Response string `yaml:"response"`
			} `yaml:"inbound"`
			Outbound struct {
				Request  string `yaml:"request"`
				Response string `yaml:"response"`
			} `yaml:"outbound"`
		} `yaml:"log"`
	}

	// ★ 추가: gateway.yaml의 db 블록
	DB struct {
		Enabled  bool   `yaml:"enabled"`
		Driver   string `yaml:"driver"` // "mysql" (MariaDB)
		Host     string `yaml:"host"`
		Port     int    `yaml:"port"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
		Name     string `yaml:"name"`
	} `yaml:"db"`

	Kafka KafkaConfig `yaml:"kafka"`

	Redis struct {
		Mode              string   `yaml:"mode"`  // "cluster" or "standalone"
		Host              string   `yaml:"host"`  // standalone
		Nodes             []string `yaml:"nodes"` // cluster
		Username          string   `yaml:"username"`
		Password          string   `yaml:"password"`
		DefaultTTLSeconds int64    `yaml:"default_ttl_seconds"`
	} `yaml:"redis"`

	FW struct {
		ValidSessionKeys string `yaml:"valid_session_keys"`
		ValidCacheKeys   string `yaml:"valid_cache_keys"`
	} `yaml:"fw"`

	Tracing struct {
		Enabled bool `yaml:"enabled"`
		OTLP    struct {
			Endpoint string `yaml:"endpoint"`
			Insecure bool   `yaml:"insecure"`
		}
	} `yaml:"tracing"`
}

type KafkaSASL struct {
	Enabled   bool   `yaml:"enabled"`
	Mechanism string `yaml:"mechanism"` // "PLAIN"|"SCRAM-SHA-256"|"SCRAM-SHA-512"
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
}
type KafkaTLS struct {
	Enabled            bool `yaml:"enabled"`
	InsecureSkipVerify bool `yaml:"insecure_skip_verify"`
}
type KafkaConfig struct {
	Enabled        bool      `yaml:"enabled"`
	Brokers        []string  `yaml:"brokers"`
	ClientID       string    `yaml:"client_id"`
	Acks           string    `yaml:"acks"`
	Compression    string    `yaml:"compression"`
	TimeoutMs      int       `yaml:"timeout_ms"`
	BatchBytes     int64     `yaml:"batch_bytes"`
	BatchTimeoutMs int       `yaml:"batch_timeout_ms"`
	SASL           KafkaSASL `yaml:"sasl"`
	TLS            KafkaTLS  `yaml:"tls"`
}

var (
	AppConfig Config
	once      sync.Once
)

func LoadConfig(path string) {

	once.Do(func() {

		file, err := os.ReadFile(path)
		if err != nil {
			log.Fatalf("\u274c Failed to read config file: %v", err)
		}

		if err := yaml.Unmarshal(file, &AppConfig); err != nil {
			log.Fatalf("\u274c Failed to parse config YAML: %v", err)
		}

		// 자동 복호화
		secretKey := os.Getenv("CONFIG_SECRET_KEY")
		if secretKey == "" {
			secretKey = "CONFIG"
			//log.Panic("\u274c CONFIG_SECRET_KEY not set")
		}
		fmt.Printf("sample : %s \n", secretKey)

		if err := WalkAndDecrypt(&AppConfig, secretKey); err != nil {
			log.Fatalf("\u274c Failed to decrypt config YAML: %v", err)
		}

		// 환경변수 덮어쓰기
		if v := os.Getenv("REDIS_MODE"); v != "" {
			AppConfig.Redis.Mode = v
		}
		if v := os.Getenv("REDIS_HOST"); v != "" {
			AppConfig.Redis.Host = v
		}
		if v := os.Getenv("REDIS_USER"); v != "" {
			AppConfig.Redis.Username = v
		}

		if v := os.Getenv("REDIS_PASSWORD"); v != "" {
			AppConfig.Redis.Password = v
		}
		if v := os.Getenv("REDIS_NODES"); v != "" {
			AppConfig.Redis.Nodes = strings.Split(v, ",")
		}

		log.Printf("\u2705 Config loaded: GRPC=%d, HTTP=%d, Redis=%s", AppConfig.Application.GrpcPort, AppConfig.Application.HttpPort, AppConfig.Redis.Host)

	})
}
