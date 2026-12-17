package models

type TaskEvent struct {
	EventID string `json:"event_id"`
	Type    string `json:"type"`
	TaskID  string `json:"task_id"`
	UserID  string `json:"user_id"`
	Status  string `json:"status"`
	Version int64  `json:"version"`
}

type OutboxMessage struct {
	ID      string
	Key     string
	Type    string
	Payload string
}
