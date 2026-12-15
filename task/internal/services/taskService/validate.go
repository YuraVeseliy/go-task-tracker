package taskService

import (
	"fmt"

	"github.com/student/go-task-tracker/task/internal/models"
)

func validateRole(role string) (string, error) {
	switch role {
	case "":
		return models.RoleStudent, nil
	case models.RoleStudent, models.RoleTeacher:
		return role, nil
	default:
		return "", fmt.Errorf("%w: role must be student or teacher", models.ErrInvalidInput)
	}
}

func validateStatus(status string) error {
	if status != models.StatusTodo && status != models.StatusDone {
		return fmt.Errorf("%w: status must be todo or done", models.ErrInvalidInput)
	}
	return nil
}
