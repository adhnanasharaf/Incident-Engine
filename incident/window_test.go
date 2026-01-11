package incident

import (
	"testing"
	"time"

	"incident-engine/event"
)

func TestIncidentWindowOpensOnStrongTrigger(t *testing.T) {
	window := NewIncidentWindow()

	evt := event.Event{
		Service:   "service-b",
		Type:      event.MetricEvent,
		Message:   "db connection pool exhausted",
		Timestamp: time.Now(),
	}

	opened := window.Ingest(evt)

	if !opened {
		t.Fatal("expected incident window to open on strong trigger")
	}

	if !window.Active {
		t.Fatal("window should be active")
	}
}
