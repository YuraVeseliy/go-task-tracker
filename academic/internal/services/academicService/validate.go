package academicService

import (
	"context"
	"fmt"

	"github.com/student/go-task-tracker/academic/internal/models"
	"github.com/student/go-task-tracker/academic/internal/validation"
)

func (s *AcademicService) requireRole(ctx context.Context, profileID, required string) error {
	role, err := s.profiles.GetUserRole(ctx, profileID)
	if err != nil {
		return err
	}
	if role != required {
		return fmt.Errorf("%w: profile must have role %s", models.ErrForbidden, required)
	}
	return nil
}

func validateGrade(grade int32) error {
	if grade < 2 || grade > 5 {
		return fmt.Errorf("%w: grade must be between 2 and 5", validation.ErrInvalidInput)
	}
	return nil
}
