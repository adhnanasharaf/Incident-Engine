// package incident

// import "incident-engine/event"

// type Strength string

// const (
// 	Weak   Strength = "weak"
// 	Medium Strength = "medium"
// 	Strong Strength = "strong"
// )

// type Evidence struct {
// 	Event    event.Event
// 	Strength Strength
// }
// func ScoreEvent(e event.Event) Evidence {
// 	switch e.Type {
// 	case event.MetricEvent:
// 		return Evidence{Event: e, Strength: Strong}
// 	case event.DeployEvent:
// 		return Evidence{Event: e, Strength: Medium}
// 	case event.LogEvent:
// 		return Evidence{Event: e, Strength: Weak}
// 	default:
// 		return Evidence{Event: e, Strength: Weak}
// 	}
// }



package incident

import (
	"incident-engine/event"
)

type Evidence struct {
	Event    event.Event
	Strength Strength
}

func BuildEvidence(events []event.Event) []Evidence {
	var evidence []Evidence

	for _, e := range events {
		e = ClassifyEvent(e)   // 👈 THIS IS THE KEY LINE
		ev := ScoreEvent(e)
		evidence = append(evidence, ev)
	}

	return evidence
}
