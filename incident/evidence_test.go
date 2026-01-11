package incident

import (
	"testing"
	"time"

	"incident-engine/event"
)

func TestScoreEvent(t *testing.T) {
	e := event.Event{
		ID:        "1",
		Timestamp: time.Now(),
		Service:   "service-a",
		Type:      event.MetricEvent,
		Message:   "cpu spike",
	}

	ev := ScoreEvent(e)

	if ev.Strength != Strong {
		t.Fatalf("expected Strong evidence, got %s", ev.Strength)
	}
}
