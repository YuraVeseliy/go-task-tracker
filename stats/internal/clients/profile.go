package clients

import (
	"context"
	"time"

	"github.com/student/go-task-tracker/stats/internal/models"
	taskpb "github.com/student/go-task-tracker/stats/internal/pb/task_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TaskClient struct {
	conn   *grpc.ClientConn
	client taskpb.TaskServiceClient
}

func NewTaskClient(conn *grpc.ClientConn) *TaskClient {
	return &TaskClient{conn: conn, client: taskpb.NewTaskServiceClient(conn)}
}

func (c *TaskClient) Close() error {
	return c.conn.Close()
}

func (c *TaskClient) GetProfile(ctx context.Context, id string) (models.Profile, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	user, err := c.client.GetUser(ctx, &taskpb.GetUserRequest{Id: id})
	if status.Code(err) == codes.DeadlineExceeded {
		return models.Profile{}, status.Error(codes.Unavailable, "profile service timed out")
	}
	if err != nil {
		return models.Profile{}, err
	}
	return models.Profile{ID: user.GetId(), Name: user.GetName(), Role: user.GetRole()}, nil
}
