package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/student/go-task-tracker/stats/internal/models"
	"go.uber.org/zap"
)

func (c *Consumer[Event]) Consume(ctx context.Context) error {
	for ctx.Err() == nil {
		message, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("fetch %s: %w", c.label, err)
		}
		var event Event
		eventErr := json.Unmarshal(message.Value, &event)
		if eventErr == nil {
			eventErr = c.processor.Validate(string(message.Key), &event)
		}
		position := []zap.Field{
			zap.String("topic", message.Topic), zap.Int("partition", message.Partition),
			zap.Int64("offset", message.Offset),
		}
		if eventErr != nil {
			c.logger.Warn(c.label+"_invalid", append(position, zap.Error(eventErr))...)
		} else if !c.handle(ctx, event) {
			return nil
		}
		if err := c.reader.CommitMessages(ctx, message); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("commit %s: %w", c.label, err)
		}
		if eventErr == nil {
			c.logger.Info(c.label+"_processed", append(c.fields(event), position...)...)
		}
	}
	return nil
}

func (c *Consumer[Event]) handle(ctx context.Context, event Event) bool {
	for ctx.Err() == nil {
		err := c.processor.Handle(ctx, event)
		if err == nil {
			return true
		}
		if ctx.Err() != nil {
			return false
		}
		c.logger.Warn(c.label+"_retry", append(c.fields(event), zap.Error(err))...)
		select {
		case <-ctx.Done():
			return false
		case <-time.After(time.Second):
		}
	}
	return false
}

func taskEventFields(event models.TaskEvent) []zap.Field {
	return []zap.Field{
		zap.String("event_id", event.EventID), zap.String("event_type", event.Type),
		zap.String("task_id", event.TaskID), zap.String("user_id", event.UserID),
		zap.String("status", event.Status), zap.Int64("version", event.Version),
	}
}

func academicEventFields(event models.AcademicEvent) []zap.Field {
	return []zap.Field{
		zap.String("work_id", event.ID), zap.String("status", event.Status), zap.Int64("version", event.Version),
	}
}
