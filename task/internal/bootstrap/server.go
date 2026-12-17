package bootstrap

import (
	"github.com/student/go-task-tracker/task/config"
	"github.com/student/go-task-tracker/task/internal/api/task_service_api"
	"github.com/student/go-task-tracker/task/internal/pb/swagger"
	taskpb "github.com/student/go-task-tracker/task/internal/pb/task_api"
	"github.com/student/go-task-tracker/task/internal/storage/pgstorage"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

var serviceLogger = ServiceLogger("task-service")

type App struct {
	cfg     config.Config
	api     *task_service_api.TaskServiceAPI
	storage *pgstorage.PGStorage
}

func AppRun(app *App) {
	publisher := InitTaskPublisher(app.cfg, app.storage)
	defer publisher.Close()

	run := NewRuntime(serviceLogger())
	defer run.Close()

	grpcServer := NewGRPCServer(run.Logger)
	taskpb.RegisterTaskServiceServer(grpcServer, app.api)

	httpServer, closeGateway, err := NewHTTPServer(run.Context, app.cfg.GRPCAddr,
		taskpb.RegisterTaskServiceHandler, swagger.Spec)
	run.Check(err)
	defer closeGateway()

	group, groupCtx := errgroup.WithContext(run.Context)
	group.Go(func() error { return ServeGRPC(groupCtx, grpcServer, app.cfg.GRPCAddr) })
	group.Go(func() error {
		publisher.Run(groupCtx)
		return nil
	})
	group.Go(func() error { return ServeHTTP(groupCtx, httpServer, app.cfg.HTTPAddr) })
	run.Logger.Info("service_started", zap.String("grpc", app.cfg.GRPCAddr), zap.String("http", app.cfg.HTTPAddr))
	run.Check(group.Wait())
}
