package audit

import "time"

type Entry struct {
	ID        int64
	ActorType string
	ActorID   *int64
	EventName string
	EntityType string
	EntityID  *int64
	RequestID string
	Payload   string
	CreatedAt time.Time
}