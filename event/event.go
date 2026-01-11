package event

import "time"

type EventType string

const (
	LogEvent    EventType = "log"
	MetricEvent EventType = "metric"
	TraceEvent  EventType = "trace"
	DeployEvent EventType = "deploy"
)

type Event struct {
	ID        string
	Timestamp time.Time
	Service   string
	Type      EventType
	Message   string
	TraceID   string


	ReceivedAt time.Time // when the system received this event
}
