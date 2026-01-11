package incident

import "incident-engine/event"

type Strength int

const (
	Weak Strength = iota
	Medium
	Strong
)

func (s Strength) String() string {
	switch s {
	case Strong:
		return "strong"
	case Medium:
		return "medium"
	default:
		return "weak"
	}
}
func ScoreEvent(e event.Event) Evidence {
	switch e.Type {
	case event.MetricEvent:
		return Evidence{Event: e, Strength: Strong}

	case event.DeployEvent:
		return Evidence{Event: e, Strength: Medium}

	default:
		return Evidence{Event: e, Strength: Weak}
	}
}
