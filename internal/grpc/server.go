package grpc

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"

	"redis-service/internal/model"
	"redis-service/internal/service"
	pb "redis-service/proto"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// grpc 서비스의 인터페이시 내장 구조체 생성
type HelloServiceStruct struct {
	pb.UnimplementedHelloServiceServer
}

type SessionServiceStruct struct {
	pb.UnimplementedSessionServiceServer
	sessionService *service.SessionService
}

func StartServer(sessionService *service.SessionService, lis net.Listener) {

	handler := otelgrpc.NewServerHandler() // ✅ 새로운 핸들러 기반 인터셉터

	s := grpc.NewServer(
		grpc.StatsHandler(handler),
		grpc.ChainUnaryInterceptor(
			RecoveryInterceptor,
		),
	)
	/*
		s := grpc.NewServer(
			// 단건
			//grpc.UnaryInterceptor(RecoveryInterceptor),
			// 복수 적용
			grpc.ChainUnaryInterceptor(
				RecoveryInterceptor,
				otelgrpc.UnaryServerInterceptor(),
			),
		)
	*/
	// gRPC gatewayServer 서비스 등록 부분
	pb.RegisterSessionServiceServer(s, &SessionServiceStruct{sessionService: sessionService})
	pb.RegisterHelloServiceServer(s, &HelloServiceStruct{})

	// postman test를 위한 로직
	reflection.Register(s)
	//s.Serve(lis)

	log.Println("\u2705 gRPC Gateway listening on", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("\u274c gRPC Serve failed: %v", err)
	}
}

// gRPC 통해 호출되는 핸들러 메소드
/**
req = 클라이언트 호출 데이터
ctx = 메타데이터
redis 저장 후 응답 반환
*/

func (s *SessionServiceStruct) SetSession(ctx context.Context, req *pb.SetSessionRequest) (*pb.GenericResponse, error) {

	//err := redis.SaveSession(ctx, req.Key, req.Value, time.Duration(req.Ttl)*time.Second)

	var v interface{}
	if err := json.Unmarshal([]byte(req.Value), &v); err == nil {
		// JSON 가능
	} else {
		v = req.Value
	}
	data := model.SessionData{
		Key:        req.Key,
		Value:      v,
		TTLSeconds: int(req.Ttl),
	}

	err := s.sessionService.SetSession(ctx, data)
	if err != nil {
		//return nil, status.Errorf(codes.Internal, "failed to set session : %v", err)
		return &pb.GenericResponse{Success: false, Message: err.Error()}, nil
	}
	return &pb.GenericResponse{Success: true, Message: "Saved"}, nil

}

func (s *SessionServiceStruct) CreateSession(ctx context.Context, req *pb.CreateSessionRequest) (*pb.GenericResponse, error) {

	//err := redis.SaveSession(ctx, req.Key, req.Value, time.Duration(req.Ttl)*time.Second)

	var v interface{}
	if err := json.Unmarshal([]byte(req.Value), &v); err == nil {
		// JSON 가능
	} else {
		v = req.Value
	}
	data := model.SessionData{
		Key:        req.Key,
		Value:      v,
		TTLSeconds: int(req.Ttl),
	}

	err := s.sessionService.CreateSession(ctx, data)
	if err != nil {
		//return nil, status.Errorf(codes.Internal, "failed to set session : %v", err)
		return &pb.GenericResponse{Success: false, Message: err.Error()}, nil
	}
	return &pb.GenericResponse{Success: true, Message: "Saved"}, nil

}

func (s *SessionServiceStruct) GetSession(ctx context.Context, req *pb.GetSessionRequest) (*pb.GenericResponse, error) {

	value, ttl, err := s.sessionService.GetSession(ctx, req.Key)

	if err != nil {
		return &pb.GenericResponse{Success: false, Message: err.Error()}, err
	}
	return &pb.GenericResponse{Success: true, Message: fmt.Sprintf("value: %s, TTL: %d", value, ttl)}, nil
}

// ip port 용도
func (s *SessionServiceStruct) SetSessionWithTarget(ctx context.Context, req *pb.SetSessionWithTargetRequest) (*pb.GenericResponse, error) {

	var v interface{}
	if err := json.Unmarshal([]byte(req.Value), &v); err == nil {
		// JSON 가능
	} else {
		v = req.Value
	}
	data := model.SessionData{
		Key:        req.Key,
		Value:      v,
		TTLSeconds: int(req.Ttl),
	}
	err := s.sessionService.SetSessionWithTarget(ctx, data)

	if err != nil {
		return &pb.GenericResponse{Success: false, Message: err.Error()}, nil
	}
	return &pb.GenericResponse{Success: true, Message: "Saved"}, nil
}

func (s *SessionServiceStruct) GetSessionWithTarget(ctx context.Context, req *pb.GetSessionWithTargetRequest) (*pb.GenericResponse, error) {

	data := model.SessionData{
		Host:     req.Host,
		Username: req.Username,
		Password: req.Password,
		Key:      req.Key,
	}

	value, ttl, err := s.sessionService.GetSessionWithTarget(ctx, data)

	if err != nil {
		return &pb.GenericResponse{Success: false, Message: err.Error()}, err
	}
	return &pb.GenericResponse{Success: true, Message: fmt.Sprintf("value: %s, TTL: %d", value, ttl)}, nil
}

func (s *HelloServiceStruct) SayHello(ctx context.Context, req *pb.HelloRequest) (*pb.HelloResponse, error) {
	name := req.GetName()
	if name == "" {
		name = "Connected redis-service"
	}

	message := "Hello, " + name + "!"
	return &pb.HelloResponse{Message: message}, nil
}
