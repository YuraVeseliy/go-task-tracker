package bootstrap

import (
	runtime "github.com/student/go-task-tracker/internal/bootstrap"
	"github.com/student/go-task-tracker/stats/config"
	"github.com/student/go-task-tracker/stats/internal/storage/pgstorage"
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
