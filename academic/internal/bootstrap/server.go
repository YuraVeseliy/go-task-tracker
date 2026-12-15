package bootstrap

import (
	"github.com/student/go-task-tracker/academic/config"
	"github.com/student/go-task-tracker/academic/internal/api/academic_service_api"
	academicpb "github.com/student/go-task-tracker/academic/internal/pb/academic_api"
	"github.com/student/go-task-tracker/academic/internal/pb/swagger"
	"github.com/student/go-task-tracker/academic/internal/storage/pgstorage"
	runtime "github.com/student/go-task-tracker/internal/bootstrap"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

var serviceLogger = runtime.ServiceLogger("academic-service")

type App struct {
	cfg         config.Config
	api         *academic_service_api.AcademicServiceAPI
	storage     *pgstorage.PGStorage
	closeClient func() error
}

func AppRun(app *App) {
	defer app.closeClient()
	publisher := InitAcademicPublisher(app.cfg, app.storage)
	defer publisher.Close()

	run := runtime.NewRuntime(serviceLogger())
	defer run.Close()

	grpcServer := runtime.NewGRPCServer(run.Logger)
	academicpb.RegisterAcademicServiceServer(grpcServer, app.api)

	httpServer, closeGateway, err := runtime.NewHTTPServer(run.Context, app.cfg.GRPCAddr,
		academicpb.RegisterAcademicServiceHandler, swagger.Spec)
	run.Check(err)
	defer closeGateway()

	group, groupCtx := errgroup.WithContext(run.Context)
	group.Go(func() error { return runtime.ServeGRPC(groupCtx, grpcServer, app.cfg.GRPCAddr) })
	group.Go(func() error {
		publisher.Run(groupCtx)
		return nil
	})
	group.Go(func() error { return runtime.ServeHTTP(groupCtx, httpServer, app.cfg.HTTPAddr) })
	run.Logger.Info("service_started", zap.String("grpc", app.cfg.GRPCAddr), zap.String("http", app.cfg.HTTPAddr), zap.String("topic", app.cfg.Kafka.AcademicTopic))
	run.Check(group.Wait())
}
