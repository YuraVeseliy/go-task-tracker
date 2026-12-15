package clients

import (
	"context"
	"google.golang.org/grpc"
	"time"

	taskpb "github.com/student/go-task-tracker/academic/internal/pb/task_api"
)

type TaskClient struct {
	conn   *grpc.ClientConn
	client taskpb.TaskServiceClient
}

func NewTaskClient(conn *grpc.ClientConn) *TaskClient {
	return &TaskClient{conn: conn, client: taskpb.NewTaskServiceClient(conn)}
}

func (c *TaskClient) GetUserRole(ctx context.Context, id string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	user, err := c.client.GetUser(ctx, &taskpb.GetUserRequest{Id: id})
	return user.GetRole(), err
}

func (c *TaskClient) Close() error {
	return c.conn.Close()
}
