package stats_service_api

import (
	"context"

	statspb "github.com/student/go-task-tracker/stats/internal/pb/stats_api"
	taskpb "github.com/student/go-task-tracker/stats/internal/pb/task_api"
)

func (s *StatsServiceAPI) GetUserStats(ctx context.Context, request *statspb.GetUserStatsRequest) (*statspb.UserStats, error) {
	result, err := s.service.GetUserStats(ctx, request.GetId())
	if err != nil {
		return nil, s.rpcError(err)
	}
	return &statspb.UserStats{
		User:  &taskpb.User{Id: result.User.ID, Name: result.User.Name, Role: result.User.Role},
		Total: result.Total, Done: result.Done, Percent: result.Percent,
	}, nil
}
