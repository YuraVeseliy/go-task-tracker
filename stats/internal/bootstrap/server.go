package bootstrap

import (
	"context"

	runtime "github.com/student/go-task-tracker/internal/bootstrap"
	"github.com/student/go-task-tracker/stats/config"
	"github.com/student/go-task-tracker/stats/internal/api/stats_service_api"
	statspb "github.com/student/go-task-tracker/stats/internal/pb/stats_api"
	"github.com/student/go-task-tracker/stats/internal/pb/swagger"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

var serviceLogger = runtime.ServiceLogger("stats-service")

type eventConsumer interface {
	Consume(context.Context) error
	Close() error
}

type App struct {
	cfg            config.Config
	api            *stats_service_api.StatsServiceAPI
	taskEvents     eventConsumer
	academicEvents eventConsumer
	closeClients   func()
}

func AppRun(app *App) {
	defer app.closeClients()
	run := runtime.NewRuntime(serviceLogger())
	defer run.Close()
	defer app.taskEvents.Close()
	defer app.academicEvents.Close()

	grpcServer := runtime.NewGRPCServer(run.Logger)
	statspb.RegisterStatsServiceServer(grpcServer, app.api)

	httpServer, closeGateway, err := runtime.NewHTTPServer(run.Context, app.cfg.GRPCAddr,
		statspb.RegisterStatsServiceHandler, swagger.Spec)
	run.Check(err)
	defer closeGateway()

	group, groupCtx := errgroup.WithContext(run.Context)
	group.Go(func() error { return runtime.ServeGRPC(groupCtx, grpcServer, app.cfg.GRPCAddr) })
	group.Go(func() error { return app.taskEvents.Consume(groupCtx) })
	group.Go(func() error { return app.academicEvents.Consume(groupCtx) })
	group.Go(func() error { return runtime.ServeHTTP(groupCtx, httpServer, app.cfg.HTTPAddr) })
	run.Logger.Info("service_started", zap.String("grpc", app.cfg.GRPCAddr), zap.String("http", app.cfg.HTTPAddr),
		zap.String("topic", app.cfg.Kafka.TaskTopic), zap.String("academic_topic", app.cfg.Kafka.AcademicTopic))
	run.Check(group.Wait())
}
