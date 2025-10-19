package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"redis-service/internal/config"
	servicegrps "redis-service/internal/grpc"
	"redis-service/internal/http/handlers"
	"redis-service/internal/middleware"
	"redis-service/internal/model"
	"redis-service/internal/repository/redis"
	"redis-service/internal/service"
	"redis-service/internal/store"
	"redis-service/internal/store/mariadb"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace/noop"
)

func initTracer(ctx context.Context, cfg config.Config) (func(context.Context) error, error) {

	if !cfg.Tracing.Enabled {
		// Tracing 비활성화 → noop tracer provider
		otel.SetTracerProvider(noop.NewTracerProvider())
		return func(context.Context) error { return nil }, nil
	}

	// OTLP exporter 구성
	opts := []otlptracegrpc.Option{
		otlptracegrpc.WithEndpoint(cfg.Tracing.OTLP.Endpoint),
	}

	if cfg.Tracing.OTLP.Insecure {
		opts = append(opts, otlptracegrpc.WithInsecure())
	}

	exporter, err := otlptracegrpc.New(ctx, opts...)
	if err != nil {
		return nil, err
	}

	// ✅ gRPC 기반 OTLP exporter 생성
	//exporter, err := otlptracegrpc.New(ctx,
	//	otlptracegrpc.WithInsecure(),                          // TLS 없이 gRPC 통신
	//	otlptracegrpc.WithEndpoint(cfg.Tracing.OTLP.Endpoint), // OTLP gRPC 포트 (기본값 4317)
	//	otlptracegrpc.WithDialOption(grpc.WithBlock()),        // 연결 완료될 때까지 block
	//)

	if err != nil {
		return nil, err
	}

	// ✅ 리소스 (서비스 정보 등)
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.Application.Name),
			attribute.String("env", "dev"),
		),
	)
	if err != nil {
		return nil, err
	}

	// ✅ TracerProvider 구성
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	return tp.Shutdown, nil

}

func main() {

	config.LoadConfig("config.yaml")

	grpcPort := fmt.Sprintf(":%d", config.AppConfig.Application.GrpcPort)
	httpPort := fmt.Sprintf(":%d", config.AppConfig.Application.HttpPort)
	// 의존성 연결 , 리시버가 있으면 바로 참조 불가
	store := redis.NewRedisStore()
	// Repository (업스트림 meta / 동적 데이터 등)
	repo, err := buildRepoFromConfig()
	if err != nil {
		log.Fatalf("failed to initialize repository: %v", err)
	}
	defer repo.Close()

	sessionService := service.NewSessionService(repo, store)
	fwService := service.NewFwService(store)
	cacheService := service.NewCacheService(store)

	httpSessionHandler := handlers.NewHttpSessionService(sessionService)
	httpFwHandler := handlers.NewHttpFwService(fwService)
	httpCacheHandler := handlers.NewHttpCacheService(cacheService)

	redisConnecntionHandler := handlers.NewHealthHandler(store)

	ctx := context.Background()
	// 모니터링 연결
	tp, err := initTracer(ctx, config.AppConfig)
	if err != nil {
		log.Printf("fail to initalize tracer : %v", err)
	}
	defer func() {
		if err := tp(context.Background()); err != nil {
			log.Printf("failed to shut down tracer provider: %v", err)
		}
	}()

	// go routine
	go func() {
		// grpc 서버 오픈 준비
		lis, err := net.Listen("tcp", grpcPort)
		if err != nil {
			log.Fatalf("failed to listen: %v", err)

		}
		log.Printf("Session Sevice gRPC listening on %s", grpcPort)
		servicegrps.StartServer(sessionService, lis)
	}()

	// HTTP 통신
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(middleware.RecoveryMiddleware())
	r.Use(middleware.URLValidator()) //-> New 로해야댐
	r.Use(middleware.EchoHeader())   //-> New 로해야댐
	r.Use(otelgin.Middleware(config.AppConfig.Application.Name))

	r.GET("/sid/session/hello", handlers.HelloServiceGetHandler)
	r.GET("/v1/redis/hello", redisConnecntionHandler.HelloRedisGetHandler)

	r.POST("/v1/session/set", httpSessionHandler.SetSession)

	r.POST("/v1/session/create/user", httpSessionHandler.UserSaveSession)
	r.POST("/v1/session/update/user", httpSessionHandler.UserUpdateSession)
	r.POST("/v1/session/find/user", httpSessionHandler.UserFindFieldSession)
	r.GET("/v1/session/delete/user", httpSessionHandler.UserDeleteSession)

	r.POST("/v1/session/create", httpSessionHandler.CreateSession)
	r.POST("/v1/session/update", httpSessionHandler.UpdateSession)
	r.GET("/v1/session/get", httpSessionHandler.GetSession)
	r.GET("/v1/session/delete", httpSessionHandler.DeleteSession)

	r.POST("/v1/session/target/set", httpSessionHandler.SetSessionWithTarget)
	r.POST("/v1/session/target/get", httpSessionHandler.GetSessionWithTarget)

	r.POST("/v1/session/save", httpSessionHandler.SaveSession)
	r.POST("/v1/session/find/field", httpSessionHandler.FindFieldSession)

	r.POST("/v1/cache/create", httpCacheHandler.CreateCache)
	r.PUT("/v1/cache/update", httpCacheHandler.UpdateCache)
	r.GET("/v1/cache/get/:key", httpCacheHandler.GetCache)
	r.DELETE("/v1/cache/delete/:key", httpCacheHandler.DeleteCache)

	r.POST("/v1/session/fw/set", httpFwHandler.FwSetSession)
	r.POST("/v1/session/fw/delete", httpFwHandler.FwDeleteSession)

	// ✅ 커스텀 404/405 등록
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, model.NewError("route not found", err))
	})
	r.HandleMethodNotAllowed = true
	r.NoMethod(func(c *gin.Context) {
		c.JSON(405, model.NewError("method not allowed", err))
	})
	log.Printf("Session Sevice Http listening on %s", httpPort)

	r.Run(httpPort)

}

// buildRepoFromConfig: 설정 기반 저장소 생성 (DB 비활성 시 mock/확장 지점)
func buildRepoFromConfig() (store.Repository, error) {
	enabled := config.AppConfig.DB.Enabled
	if !enabled {
		log.Println("DB disabled, using mock repository")
		// TODO: return mock repo if needed
	}
	driver := config.AppConfig.DB.Driver
	switch driver {
	case "mysql":
		return mariadb.New(mariadb.Config{
			Enabled:  enabled,
			User:     config.AppConfig.DB.User,
			Password: config.AppConfig.DB.Password,
			Host:     config.AppConfig.DB.Host,
			Port:     config.AppConfig.DB.Port,
			DBName:   config.AppConfig.DB.Name,
		})
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER: %s", driver)
	}
}
