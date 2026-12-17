package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"github.com/student/go-task-tracker/stats/internal/models"
	"github.com/student/go-task-tracker/stats/internal/services/processors"
	"go.uber.org/zap"
)

func TestConsumeSkipsInvalidEventsAndRetriesStorage(t *testing.T) {
	work := models.AcademicEvent{
		ID: uuid.NewString(), CourseID: uuid.NewString(),
		LabID: uuid.NewString(), StudentID: uuid.NewString(),
		Status: models.StatusSubmitted, Version: 2,
	}
	invalid := work
	invalid.Status = models.StatusGraded
	encode := func(event models.AcademicEvent) []byte {
		t.Helper()
		value, err := json.Marshal(event)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	reader := &testReader{cancel: cancel, messages: []kafka.Message{
		{Key: []byte(work.ID), Value: []byte("{"), Offset: 1},
		{Key: []byte(work.ID), Value: encode(invalid), Offset: 2},
		{Key: []byte(work.ID), Value: encode(work), Offset: 3},
	}}
	service := &testAcademicService{reader: reader, want: work, t: t}
	consumer := Consumer[models.AcademicEvent]{
		reader: reader, processor: processors.NewAcademicEventsProcessor(service),
		fields: academicEventFields, logger: zap.NewNop(), label: "lab_work",
	}
	if err := consumer.Consume(ctx); err != nil {
		t.Fatal(err)
	}
	if service.calls != 2 || !reflect.DeepEqual(reader.committed, []int64{1, 2, 3}) {
		t.Fatalf("storage calls = %d, committed offsets = %v", service.calls, reader.committed)
	}
}

type testReader struct {
	cancel    context.CancelFunc
	messages  []kafka.Message
	committed []int64
}

func (r *testReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	if len(r.messages) == 0 {
		r.cancel()
		return kafka.Message{}, ctx.Err()
	}
	message := r.messages[0]
	r.messages = r.messages[1:]
	return message, nil
}

func (r *testReader) CommitMessages(_ context.Context, messages ...kafka.Message) error {
	for _, message := range messages {
		r.committed = append(r.committed, message.Offset)
	}
	return nil
}

func (r *testReader) Close() error { return nil }

type testAcademicService struct {
	reader *testReader
	want   models.AcademicEvent
	t      *testing.T
	calls  int
}

func (s *testAcademicService) HandleAcademicEvent(_ context.Context, event models.AcademicEvent) error {
	s.t.Helper()
	if !reflect.DeepEqual(event, s.want) {
		s.t.Fatalf("unexpected event reached storage: %+v", event)
	}
	if !reflect.DeepEqual(s.reader.committed, []int64{1, 2}) {
		s.t.Fatalf("valid event was committed before storage succeeded: %v", s.reader.committed)
	}
	s.calls++
	if s.calls == 1 {
		return errors.New("temporary database error")
	}
	return nil
}
