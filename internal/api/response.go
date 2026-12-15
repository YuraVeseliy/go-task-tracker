package api

import (
	"context"
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const CreatedHeader = "x-tracker-created"

func MarkCreated(ctx context.Context) {
	_ = grpc.SetHeader(ctx, metadata.Pairs(CreatedHeader, "true"))
}

func InternalError(logger *zap.Logger, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return status.FromContextError(err).Err()
	}
	logger.Error("operation_failed", zap.Error(err))
	return status.Error(codes.Internal, "internal server error")
}
