package bootstrap

import (
	"github.com/student/go-task-tracker/task/internal/services/taskService"
	"github.com/student/go-task-tracker/task/internal/storage/pgstorage"
)

func InitTaskService(taskStorage *pgstorage.PGStorage) *taskService.TaskService {
	return taskService.NewTaskService(taskStorage)
}
