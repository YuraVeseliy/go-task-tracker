package bootstrap

import (
	"github.com/student/go-task-tracker/academic/internal/clients"
	"github.com/student/go-task-tracker/academic/internal/services/academicService"
	"github.com/student/go-task-tracker/academic/internal/storage/pgstorage"
)

func InitAcademicService(academicStorage *pgstorage.PGStorage, taskClient *clients.TaskClient) *academicService.AcademicService {
	return academicService.NewAcademicService(academicStorage, taskClient)
}
