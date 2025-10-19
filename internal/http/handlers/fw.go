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
type HttpFwService struct {
	service *service.FwService
}

func NewHttpFwService(svc *service.FwService) *HttpFwService {
	return &HttpFwService{service: svc}
}

func (s *HttpFwService) FwSetSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "FwSet")
	defer span.End()

	var req model.FwData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	// redis 저장
	if err := s.service.FwSetSession(ctx, req); err != nil {
		log.Printf("FwSetSession Error : %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("save error", err))
		return
	}

	data := gin.H{"fw-session-key": req.Value}
	c.JSON(http.StatusOK, model.NewSuccess("add fw session key", data))
}

func (s *HttpFwService) FwDeleteSession(c *gin.Context) {

	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "FwDelete")
	defer span.End()

	var req model.FwData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("invalid JSON", err))
		return
	}

	// redis 저장
	if err := s.service.FwDeleteSession(ctx, req); err != nil {
		log.Printf("JSON Marshal Error : %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("Redis delete error", err))
		return
	}

	data := gin.H{"fw-session-key": req.Value}
	c.JSON(http.StatusOK, model.NewSuccess("delete fw session key", data))
}
