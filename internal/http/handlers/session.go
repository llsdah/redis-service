package handlers

import (
	"bytes"
	"database/sql"
	"errors"
	"io"
	"log"
	"net/http"
	"redis-service/internal/config"
	"redis-service/internal/model"
	"strings"

	"redis-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel"
)

// grpc 서비스의 인터페이시 내장 구조체 생성
type HttpSessionService struct {
	service *service.SessionService
}

func NewHttpSessionService(svc *service.SessionService) *HttpSessionService {
	return &HttpSessionService{service: svc}
}

func (s *HttpSessionService) SetSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Set")
	defer span.End()

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	req.Prefix = c.GetString("BizSrvcCd")

	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.SetSession(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis Save error", err))

		return
	}

	c.JSON(http.StatusOK, model.NewSuccess("session saved", nil))
}

func (s *HttpSessionService) UserSaveSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "UserSave")
	defer span.End()
	// 1) 현재 요청 URL Path로 DB 조회
	reqData := model.RequestData{
		RequestURL:     c.Request.URL.RequestURI(), // "/path?query" 형태, 포트 뒤부터
		BizServiceCode: c.GetString("BizSrvcCd"),
	}

	// Body 읽기(없으면 nil). 이후 사용을 위해 복원
	body := readBodyIfAny(c)

	_, err := s.service.FindRequestData(ctx, reqData, c.GetHeader("X-Fw-Header"), body)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.AbortWithStatusJSON(http.StatusNotFound, model.NewError("not found", err))
		} else {
			c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("db error", err))
		}
		return
	}

	// 2) X-Fw-Session-Id 조회, 없으면 생성 후 응답 헤더에 설정
	sessionID := c.GetHeader("X-Fw-Session-Id")
	if strings.TrimSpace(sessionID) == "" {
		sessionID = uuid.NewString()
	}
	c.Writer.Header().Set("X-Fw-Session-Id", sessionID)
	c.Set("X-Fw-Session-Id", sessionID)

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	// key는 "BizSrvcCd:SessionID" 형태로 설정
	req.Key = sessionID
	req.Prefix = c.GetString("BizSrvcCd")

	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.SaveSession(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis Save error", err))

		return
	}

	c.JSON(http.StatusOK, model.NewSuccess("session saved", nil))
}

func (s *HttpSessionService) UserUpdateSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "UserUpdate")
	defer span.End()

	// 1) 현재 요청 URL Path로 DB 조회
	reqData := model.RequestData{
		RequestURL:     c.Request.URL.RequestURI(),
		BizServiceCode: c.GetString("BizSrvcCd"),
	}
	// Body 읽기(없으면 nil). 이후 사용을 위해 복원
	body := readBodyIfAny(c)

	_, err := s.service.FindRequestData(ctx, reqData, c.GetHeader("X-Fw-Header"), body)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("db error", err))
		return
	}

	sessionID := c.GetHeader("X-Fw-Session-Id")
	if strings.TrimSpace(sessionID) == "" {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("X-Fw-Session-Id header is missing", err))
		return
	}

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	// key는 "BizSrvcCd:SessionID" 형태로 설정
	req.Key = sessionID
	req.Prefix = c.GetString("BizSrvcCd")

	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.UpdateSession(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis Save error", err))

		return
	}

	c.JSON(http.StatusOK, model.NewSuccess("session updated", nil))
}

func (s *HttpSessionService) UserDeleteSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "UserDelete")
	defer span.End()

	// 1) 현재 요청 URL Path로 DB 조회
	reqData := model.RequestData{
		RequestURL:     c.Request.URL.RequestURI(),
		BizServiceCode: c.GetString("BizSrvcCd"),
	}
	// Body 읽기(없으면 nil). 이후 사용을 위해 복원
	body := readBodyIfAny(c)

	_, err := s.service.FindRequestData(ctx, reqData, c.GetHeader("X-Fw-Header"), body)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("db error", err))
		return
	}

	sessionID := c.GetHeader("X-Fw-Session-Id")
	if strings.TrimSpace(sessionID) == "" {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("X-Fw-Session-Id header is missing", err))
		return
	}

	var req model.SessionData
	req.Key = s.service.ApplyPrefix(c.GetString("BizSrvcCd"), sessionID)
	req.Prefix = c.GetString("BizSrvcCd")

	err = s.service.DeleteSession(ctx, req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewError("server error", err))
		return
	}

	c.JSON(http.StatusOK, model.NewSuccess("delete session key", nil))

}

func (s *HttpSessionService) UserFindFieldSession(c *gin.Context) {

	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "UserFindField")
	defer span.End()

	// 1) 현재 요청 URL Path로 DB 조회
	reqData := model.RequestData{
		RequestURL:     c.Request.URL.RequestURI(),
		BizServiceCode: c.GetString("BizSrvcCd"),
	}
	// Body 읽기(없으면 nil). 이후 사용을 위해 복원
	body := readBodyIfAny(c)

	_, err := s.service.FindRequestData(ctx, reqData, c.GetHeader("X-Fw-Header"), body)

	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("db error", err))
		return
	}

	sessionID := c.GetHeader("X-Fw-Session-Id")
	if strings.TrimSpace(sessionID) == "" {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("X-Fw-Session-Id header is missing", err))
		return
	}

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	// key는 "BizSrvcCd:SessionID" 형태로 설정
	req.Key = sessionID
	req.Prefix = c.GetString("BizSrvcCd")

	value, err := s.service.FindFieldSession(ctx, req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewError("server error", err))
		return
	}

	if value == nil {
		c.JSON(http.StatusNotFound, model.NewError("session miss", err))
		return
	}

	data := gin.H{"field": req.Field, "value": value}
	c.JSON(http.StatusOK, model.NewSuccess("get session", data))

}

func (s *HttpSessionService) CreateSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Create")
	defer span.End()

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	req.Prefix = c.GetString("BizSrvcCd")
	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.CreateSession(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis Save error", err))

		return
	}

	c.JSON(http.StatusOK, model.NewSuccess("session saved", nil))
}

func (s *HttpSessionService) UpdateSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Update")
	defer span.End()

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	req.Prefix = c.GetString("BizSrvcCd")

	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.UpdateSession(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis Save error", err))

		return
	}

	c.JSON(http.StatusOK, model.NewSuccess("session updated", nil))

}

func (s *HttpSessionService) GetSession(c *gin.Context) {

	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Get")
	defer span.End()

	// 1) 현재 요청 URL Path로 DB 조회
	reqData := model.RequestData{
		RequestURL:     c.Request.URL.Path,
		BizServiceCode: c.GetString("BizSrvcCd"),
	}
	// Body 읽기(없으면 nil). 이후 사용을 위해 복원
	body := readBodyIfAny(c)

	_, err := s.service.FindRequestData(ctx, reqData, c.GetHeader("X-Fw-Header"), body)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.AbortWithStatusJSON(http.StatusNotFound, model.NewError("not found", err))
		} else {
			c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("db error", err))
		}
		return
	}

	var req model.SessionData
	req.Key = s.service.ApplyPrefix(c.GetString("BizSrvcCd"), c.Query("key"))
	log.Printf("req.Key: %s", req.Key)
	value, ttl, err := s.service.GetSession(ctx, req.Key)

	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewError("server error", err))
		return
	}

	if value == nil {
		c.JSON(http.StatusNotFound, model.NewError("session miss", err))
		return
	}

	data := gin.H{"value": value, "TTL": ttl}
	c.JSON(http.StatusOK, model.NewSuccess("get session", data))

}

func (s *HttpSessionService) DeleteSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Delete")
	defer span.End()

	// 1) 현재 요청 URL Path로 DB 조회
	reqData := model.RequestData{
		RequestURL:     c.Request.URL.RequestURI(),
		BizServiceCode: c.GetString("BizSrvcCd"),
	}
	// Body 읽기(없으면 nil). 이후 사용을 위해 복원
	body := readBodyIfAny(c)

	_, errData := s.service.FindRequestData(ctx, reqData, c.GetHeader("X-Fw-Header"), body)

	if errData != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("db error", errData))
		return
	}

	var req model.SessionData
	req.Prefix = c.GetString("BizSrvcCd")
	req.Key = c.Query("key")

	err := s.service.DeleteSession(ctx, req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewError("server error", err))
		return
	}

	c.JSON(http.StatusOK, model.NewSuccess("delete session key", nil))

}

func (s *HttpSessionService) SetSessionWithTarget(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "SetWithTarget")
	defer span.End()

	// 1) 현재 요청 URL Path로 DB 조회
	reqData := model.RequestData{
		RequestURL:     c.Request.URL.RequestURI(),
		BizServiceCode: c.GetString("BizSrvcCd"),
	}
	// Body 읽기(없으면 nil). 이후 사용을 위해 복원
	body := readBodyIfAny(c)

	_, errData := s.service.FindRequestData(ctx, reqData, c.GetHeader("X-Fw-Header"), body)

	if errData != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, model.NewError("db error", errData))
		return
	}

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	req.Prefix = c.GetString("BizSrvcCd")

	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.SetSessionWithTarget(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis save error", err))

		return
	}

	data := gin.H{"host": req.Host}
	c.JSON(http.StatusOK, model.NewSuccess("target session saved", data))

}

func (s *HttpSessionService) GetSessionWithTarget(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "GetWithTarget")
	defer span.End()

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}
	req.Prefix = c.GetString("BizSrvcCd")

	value, ttl, err := s.service.GetSessionWithTarget(ctx, req)
	// redis 저장, 향후 다음과 같이 셋팅
	if err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis save error", err))

		return
	}

	data := gin.H{"host": req.Host, "value": value, "ttl": ttl}
	c.JSON(http.StatusOK, model.NewSuccess("get target session", data))

}

func (s *HttpSessionService) SaveSession(c *gin.Context) {
	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "Save")
	defer span.End()

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}
	req.Prefix = c.GetString("BizSrvcCd")

	// redis 저장, 향후 다음과 같이 셋팅
	if err := s.service.SaveSession(ctx, req); err != nil {

		log.Printf("redis error: %v", err)
		c.JSON(http.StatusInternalServerError, model.NewError("redis Save error", err))

		return
	}

	c.JSON(http.StatusOK, model.NewSuccess("session saved", nil))
}

func (s *HttpSessionService) FindFieldSession(c *gin.Context) {

	ctx := c.Request.Context()

	// trace background 작업
	tracer := otel.Tracer(config.AppConfig.Application.Name)
	ctx, span := tracer.Start(ctx, "FindField")
	defer span.End()

	var req model.SessionData

	// JSON 바인딩
	if err := c.ShouldBindBodyWithJSON(&req); err != nil {
		log.Printf("JSON Bind Error : %v", err)
		c.JSON(http.StatusBadRequest, model.NewError("Invalid JSON", err))
		return
	}

	req.Prefix = c.GetString("BizSrvcCd")
	value, err := s.service.FindFieldSession(ctx, req)

	if err != nil {
		c.JSON(http.StatusInternalServerError, model.NewError("server error", err))
		return
	}

	if value == nil {
		c.JSON(http.StatusNotFound, model.NewError("session miss", err))
		return
	}

	data := gin.H{"field": req.Field, "value": value}
	c.JSON(http.StatusOK, model.NewSuccess("get session", data))

}

// 요청 Body를 읽고 복원. 비어있으면 nil 반환
func readBodyIfAny(c *gin.Context) []byte {
	if c.Request == nil || c.Request.Body == nil {
		return nil
	}
	b, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil
	}
	// 다음 단계에서 다시 읽을 수 있도록 복원
	c.Request.Body = io.NopCloser(bytes.NewBuffer(b))

	trimmed := bytes.TrimSpace(b)
	if len(trimmed) == 0 {
		return nil
	}
	return trimmed
}
