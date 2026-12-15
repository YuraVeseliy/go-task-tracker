package statsService

import (
	"context"
	"sync"

	events "github.com/student/go-task-tracker/internal/models"
	"github.com/student/go-task-tracker/stats/internal/models"
	"go.uber.org/zap"
)

type StatsStorage interface {
	Counts(context.Context, string) (models.Counts, error)
	ApplyTaskEvent(context.Context, events.TaskEvent) error
	ApplyAcademicEvent(context.Context, events.AcademicEvent) error
	ListLabWorks(context.Context, models.LabFilter) ([]events.AcademicEvent, error)
}

type StatsCache interface {
	GetCounts(context.Context, string) (models.Counts, bool, error)
	SetCounts(context.Context, string, models.Counts) error
	DeleteCounts(context.Context, string) error
}

type ProfileLookup func(context.Context, string) (models.Profile, error)

type AcademicClient interface {
	GetCourseID(context.Context, string) (string, error)
	GetLabID(context.Context, string) (string, error)
}

type StatsService struct {
	storage  StatsStorage
	cache    StatsCache
	lookup   ProfileLookup
	academic AcademicClient
	log      *zap.Logger
	cacheMu  sync.RWMutex
}

func NewStatsService(storage StatsStorage, cache StatsCache, lookup ProfileLookup, academic AcademicClient, log *zap.Logger) *StatsService {
	return &StatsService{storage: storage, cache: cache, lookup: lookup, academic: academic, log: log}
}
