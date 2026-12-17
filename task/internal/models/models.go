package models

import (
	"errors"

	"github.com/student/go-task-tracker/task/internal/validation"
)

var (
	ErrInvalidInput = validation.ErrInvalidInput
	ErrNotFound     = errors.New("not found")
)

const (
	StatusTodo  = "todo"
	StatusDone  = "done"
	RoleStudent = "student"
	RoleTeacher = "teacher"
)

type User struct {
	ID   string
	Name string
	Role string
}

type Task struct {
	ID      string
	UserID  string
	Title   string
	Status  string
	Version int64
}
