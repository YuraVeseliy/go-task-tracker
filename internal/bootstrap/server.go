package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/student/go-task-tracker/internal/config"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

type Runtime struct {
	Context context.Context
	Logger  *zap.Logger
	stop    context.CancelFunc
}

func ServiceLogger(service string) func() *zap.Logger {
	return sync.OnceValue(func() *zap.Logger {
		logger, err := NewLogger(service)
		if err != nil {
			panic(err)
		}
		return logger
	})
}

func ShutdownContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

func NewRuntime(logger *zap.Logger) *Runtime {
	ctx, stop := ShutdownContext()
	return &Runtime{Context: ctx, Logger: logger, stop: stop}
}

func (r *Runtime) Close() {
	r.stop()
	_ = r.Logger.Sync()
}

func (r *Runtime) Check(err error) {
	if err != nil {
		r.Logger.Panic("service_stopped", zap.Error(err))
	}
}

func NewLogger(service string) (*zap.Logger, error) {
	loggerConfig := zap.NewProductionConfig()
	loggerConfig.OutputPaths = []string{"stdout"}
	loggerConfig.ErrorOutputPaths = []string{"stderr"}
	loggerConfig.Sampling = nil
	if err := loggerConfig.Level.UnmarshalText([]byte(config.Env("LOG_LEVEL", "info"))); err != nil {
		return nil, fmt.Errorf("LOG_LEVEL: %w", err)
	}
	logger, err := loggerConfig.Build()
	if err != nil {
		return nil, err
	}
	return logger.With(zap.String("service", service)), nil
}

func NewGRPCServer(logger *zap.Logger) *grpc.Server {
	return grpc.NewServer(grpc.UnaryInterceptor(func(ctx context.Context, request any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		response, err := handler(ctx, request)
		logger.Info("grpc_request",
			zap.String("method", info.FullMethod),
			zap.String("code", status.Code(err).String()),
			zap.Duration("duration", time.Since(start)),
		)
		return response, err
	}))
}

func ServeGRPC(ctx context.Context, server *grpc.Server, addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	defer listener.Close()

	stop := context.AfterFunc(ctx, server.Stop)
	defer stop()
	if err := server.Serve(listener); err != nil && ctx.Err() == nil {
		return fmt.Errorf("gRPC server: %w", err)
	}
	return nil
}

func ServeHTTP(ctx context.Context, server *http.Server, addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}
	defer listener.Close()

	stopped := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(stopped)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
		}
	})
	err = server.Serve(listener)
	if !stop() {
		<-stopped
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP gateway: %w", err)
	}
	return nil
}
