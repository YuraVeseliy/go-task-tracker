package bootstrap

import (
	"github.com/student/go-task-tracker/academic/config"
	"github.com/student/go-task-tracker/academic/internal/storage/pgstorage"
	"go.uber.org/zap"
)

func InitPGStorage(cfg config.Config) *pgstorage.PGStorage {
	ctx, stop := ShutdownContext()
	defer stop()
	storage, err := pgstorage.NewPGStorage(ctx, cfg.DatabaseURL)
	if err != nil {
		serviceLogger().Panic("service_stopped", zap.Error(err))
	}
	return storage
}
