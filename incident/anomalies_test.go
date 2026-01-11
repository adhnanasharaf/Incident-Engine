package incident

import (
	"testing"
	"time"

	"incident-engine/event"
)

func TestDetectLateEvents(t *testing.T) {
	e := event.Event{
		ID:         "1",
		Service:    "service-a",
		Type:       event.LogEvent,
		Timestamp:  time.Now(),
		ReceivedAt: time.Now().Add(5 * time.Minute),
	}

	anomalies := DetectLateEvents([]event.Event{e})

	if len(anomalies) != 1 {
		t.Fatalf("expected 1 anomaly, got %d", len(anomalies))
	}
}
