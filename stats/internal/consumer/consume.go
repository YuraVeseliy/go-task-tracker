package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/student/go-task-tracker/internal/models"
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
		if err := json.Unmarshal(message.Value, &event); err != nil {
			return fmt.Errorf("decode %s at partition %d offset %d: %w", c.label, message.Partition, message.Offset, err)
		}
		if err := c.processor.Validate(string(message.Key), &event); err != nil {
			return fmt.Errorf("validate %s at partition %d offset %d: %w", c.label, message.Partition, message.Offset, err)
		}
		fields := c.fields(event)
		for {
			if err := c.processor.Handle(ctx, event); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				c.logger.Warn(c.label+"_retry", append(fields, zap.Error(err))...)
				select {
				case <-ctx.Done():
					return nil
				case <-time.After(time.Second):
					continue
				}
			}
			break
		}
		if err := c.reader.CommitMessages(ctx, message); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("commit %s: %w", c.label, err)
		}
		c.logger.Info(c.label+"_processed", append(fields,
			zap.Int("partition", message.Partition), zap.Int64("offset", message.Offset))...)
	}
	return nil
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
