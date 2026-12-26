package middleware_test

import (
	"context"
	"testing"

	"github.com/lihai1/stat-tree-server/internal/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGRPCRecovery_PanicBecomesInternalError(t *testing.T) {
	info := &grpc.UnaryServerInfo{FullMethod: "/lottery.v1.LotteryService/GenerateForm"}

	resp, err := middleware.GRPCRecovery(context.Background(), nil, info,
		func(ctx context.Context, req any) (any, error) {
			return []int{}[len(info.FullMethod)], nil
		})
	if status.Code(err) != codes.Internal || resp != nil {
		t.Fatalf("expected an Internal error and no response, got %v, %v", resp, err)
	}

	resp, err = middleware.GRPCRecovery(context.Background(), nil, info,
		func(ctx context.Context, req any) (any, error) { return "ok", nil })
	if err != nil || resp != "ok" {
		t.Fatalf("expected a healthy call to pass through, got %v, %v", resp, err)
	}
}
