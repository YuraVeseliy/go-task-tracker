package bootstrap

import (
	"fmt"

	"github.com/student/go-task-tracker/stats/config"
	"github.com/student/go-task-tracker/stats/internal/clients"
)

func InitTaskClient(cfg config.Config) *clients.TaskClient {
	conn, err := clients.NewGRPCClient(cfg.TaskTarget)
	if err != nil {
		panic(fmt.Errorf("create task gRPC client: %w", err))
	}
	return clients.NewTaskClient(conn)
}

func InitAcademicClient(cfg config.Config) (*clients.AcademicClient, error) {
	conn, err := clients.NewGRPCClient(cfg.AcademicTarget)
	if err != nil {
		return nil, fmt.Errorf("create academic gRPC client: %w", err)
	}
	return clients.NewAcademicClient(conn), nil
}
