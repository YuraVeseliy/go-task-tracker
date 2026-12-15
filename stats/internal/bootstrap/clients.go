package bootstrap

import (
	"fmt"

	grpcclient "github.com/student/go-task-tracker/internal/clients"
	"github.com/student/go-task-tracker/stats/config"
	"github.com/student/go-task-tracker/stats/internal/clients"
)

func InitTaskClient(cfg config.Config) *clients.TaskClient {
	conn, err := grpcclient.NewGRPCClient(cfg.TaskTarget)
	if err != nil {
		panic(fmt.Errorf("create task gRPC client: %w", err))
	}
	return clients.NewTaskClient(conn)
}

func InitAcademicClient(cfg config.Config) (*clients.AcademicClient, error) {
	conn, err := grpcclient.NewGRPCClient(cfg.AcademicTarget)
	if err != nil {
		return nil, fmt.Errorf("create academic gRPC client: %w", err)
	}
	return clients.NewAcademicClient(conn), nil
}
