package incident

import (
	"testing"
	"time"

	"incident-engine/event"
)

func TestScoreHypothesis(t *testing.T) {
	h := Hypothesis{
		Service: "service-b",
		Supporting: []Evidence{
			{
				Event: event.Event{
					Type: event.MetricEvent,
					Timestamp: time.Now(),
				},
				Strength: Strong,
			},
			{
				Event: event.Event{
					Type: event.DeployEvent,
					Timestamp: time.Now(),
				},
				Strength: Medium,
			},
		},
	}

	ScoreHypothesis(&h)

	if h.Score != 5 {
		t.Fatalf("expected score 5, got %d", h.Score)
	}
}
func TestAddConfidence(t *testing.T) {
	hypotheses := []Hypothesis{
		{Service: "a", Score: 3},
		{Service: "b", Score: 1},
	}

	hypotheses = AddConfidence(hypotheses)

	if hypotheses[0].Confidence != 0.75 {
		t.Fatalf("expected 0.75, got %.2f", hypotheses[0].Confidence)
	}

	if hypotheses[1].Confidence != 0.25 {
		t.Fatalf("expected 0.25, got %.2f", hypotheses[1].Confidence)
	}
}
