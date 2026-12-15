package bootstrap

import (
	"github.com/student/go-task-tracker/academic/config"
	"github.com/student/go-task-tracker/academic/internal/storage/pgstorage"
	runtime "github.com/student/go-task-tracker/internal/bootstrap"
	"go.uber.org/zap"
)

func InitPGStorage(cfg config.Config) *pgstorage.PGStorage {
	ctx, stop := runtime.ShutdownContext()
	defer stop()
	storage, err := pgstorage.NewPGStorage(ctx, cfg.DatabaseURL)
	if err != nil {
		serviceLogger().Panic("service_stopped", zap.Error(err))
	}
	return storage
}
