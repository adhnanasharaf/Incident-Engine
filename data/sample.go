package data

import (
	"time"
	"incident-engine/event"
)

func SampleEvents() []event.Event {
	return []event.Event{
		{
			ID: "1",
			Timestamp: time.Date(2026,1,1,12,29,0,0,time.UTC),
			Service: "service-b",
			Type: event.DeployEvent,
			Message: "deployed version v1.2.3",
		},
		{
			ID: "2",
			Timestamp: time.Date(2026,1,1,12,31,0,0,time.UTC),
			Service: "service-b",
			Type: event.MetricEvent,
			Message: "db connection pool exhausted",
		},
{
	ID: "3",
	Timestamp: time.Date(2026,1,1,12,30,0,0,time.UTC),
	ReceivedAt: time.Date(2026,1,1,12,35,0,0,time.UTC),
	Service: "service-b",
	Type: event.LogEvent,
	Message: "retrying db connection",
},

	}
}
