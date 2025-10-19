package handlers

import (
	"context"
	"log"
	"net/http"
	"redis-service/internal/config"
	"redis-service/internal/model"
	redisrepo "redis-service/internal/repository/redis" // ★ go-redis와 이름 충돌 방지용 alias
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
)

type HealthHandler struct {
	store *redisrepo.RedisStore
}

func NewHealthHandler(store *redisrepo.RedisStore) *HealthHandler {
	return &HealthHandler{store: store}
}

func HelloServiceGetHandler(c *gin.Context) {
	ip := c.ClientIP()
	ua := c.Request.UserAgent()
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	_, span := tracer.Start(ctx, "HelloSession")
	defer span.End()

	log.Printf("Connection test from IP: %s | UA: %s", ip, ua)

	c.JSON(http.StatusOK, 0)
}

func (h *HealthHandler) HelloRedisGetHandler(c *gin.Context) {
	ip := c.ClientIP()
	ua := c.Request.UserAgent()
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "HelloRedis")
	defer span.End()

	// Redis 상태 체크 (2초 타임아웃)
	redisStatus := "unKnown"
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := h.store.Ping(pingCtx); err != nil {
		redisStatus = "redis connection fail : " + err.Error()
	} else {
		redisStatus = "redis connection success"
	}

	log.Printf("Connection test from IP: %s | UA: %s", ip, ua)

	data := gin.H{
		"ip":                ip,
		"user_agent":        ua,
		"redis_connecntion": redisStatus,
	}

	c.JSON(http.StatusOK, model.NewSuccess("Connected to redis-serivce", data))
}
