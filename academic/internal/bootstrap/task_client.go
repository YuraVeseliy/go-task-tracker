package bootstrap

import (
	"fmt"

	"github.com/student/go-task-tracker/academic/config"
	"github.com/student/go-task-tracker/academic/internal/clients"
	grpcclient "github.com/student/go-task-tracker/internal/clients"
)

func InitTaskClient(cfg config.Config) *clients.TaskClient {
	conn, err := grpcclient.NewGRPCClient(cfg.TaskTarget)
	if err != nil {
		panic(fmt.Errorf("create task gRPC client: %w", err))
	}
	return clients.NewTaskClient(conn)
}
