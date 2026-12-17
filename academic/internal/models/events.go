package models

type OutboxMessage struct {
	ID      string
	Key     string
	Type    string
	Payload string
}
