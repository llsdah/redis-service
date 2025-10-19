package handlers

import (
	"log"
	"net/http"
	"redis-service/internal/config"
	"redis-service/internal/model"

	"redis-service/internal/service"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
)

// grpc 서비스의 인터페이시 내장 구조체 생성
type HttpCacheService struct {
	service *service.CacheService
}

func NewHttpCacheService(svc *service.CacheService) *HttpCacheService {
	return &HttpCacheService{service: svc}
}

func (s *HttpCacheService) CreateCache(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Cache")
	defer span.End()

	var req model.CacheData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.CreateCache(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis Save error", err))

		return
	}

	data := gin.H{"key": req.Key}
	c.JSON(http.StatusOK, model.NewSuccess("cache saved", data))

}

func (s *HttpCacheService) UpdateCache(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Cache")
	defer span.End()

	var req model.CacheData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.UpdateCache(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis Save error", err))

		return
	}

	data := gin.H{"key": req.Key}
	c.JSON(http.StatusOK, model.NewSuccess("cache saved", data))

}

func (s *HttpCacheService) GetCache(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Cache")
	defer span.End()

	key := c.Param("key")

	value, ttl, err := s.service.GetCache(ctx, key)

	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewError("server error", err))
		return
	}

	if value == nil {
		c.JSON(http.StatusNotFound, model.NewError("cache miss", err))
		return
	}

	data := gin.H{"key": key, "value": value, "TTL": ttl}
	c.JSON(http.StatusOK, model.NewSuccess("get Cache", data))
}

func (s *HttpCacheService) DeleteCache(c *gin.Context) {
	ctx := c.Request.Context()

	// background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "DeleteCache")
	defer span.End()

	key := c.Param("key")

	err := s.service.DeleteCache(ctx, key)

	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewError("server error", err))
		return
	}

	data := gin.H{"key": key}
	c.JSON(http.StatusOK, model.NewSuccess("delete Cache key", data))

}
