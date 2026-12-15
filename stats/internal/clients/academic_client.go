package clients

import (
	"context"
	"google.golang.org/grpc"
	"time"

	academicpb "github.com/student/go-task-tracker/stats/internal/pb/academic_api"
)

type AcademicClient struct {
	conn   *grpc.ClientConn
	client academicpb.AcademicServiceClient
}

func NewAcademicClient(conn *grpc.ClientConn) *AcademicClient {
	return &AcademicClient{conn: conn, client: academicpb.NewAcademicServiceClient(conn)}
}

func (c *AcademicClient) GetCourseID(ctx context.Context, id string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	course, err := c.client.GetCourse(ctx, &academicpb.GetCourseRequest{Id: id})
	return course.GetId(), err
}

func (c *AcademicClient) GetLabID(ctx context.Context, id string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	lab, err := c.client.GetLab(ctx, &academicpb.GetLabRequest{Id: id})
	return lab.GetId(), err
}

func (c *AcademicClient) Close() error {
	return c.conn.Close()
}
