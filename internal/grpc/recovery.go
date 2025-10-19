package grpc

import (
	"context"
	"log"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func RecoveryInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp interface{}, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("\u274c Panic recovered in gRPC method %s: %v\n%s", info.FullMethod, r, debug.Stack())
			err = status.Errorf(codes.Internal, "Internal server error")
		}
	}()

	resp, err = handler(ctx, req)

	if err != nil {
		log.Printf("gRPC error in %s : %v", info.FullMethod, err)
		// statis error
		if s, ok := status.FromError(err); ok {
			return nil, s.Err()
		}
		// 일반 오류 UnKnown
		return nil, status.Errorf(codes.Unknown, "Unhandled error : %v", err)
	}

	return handler(ctx, req)
}
