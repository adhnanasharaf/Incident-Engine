package incident

import "incident-engine/event"

type Analysis struct {
	Hypotheses []Hypothesis
	Anomalies  []Anomaly
}

func Analyze(events []event.Event, hypotheses []Hypothesis) Analysis {
	var anomalies []Anomaly

	anomalies = append(anomalies, DetectLateEvents(events)...)
	anomalies = append(anomalies, DetectMissingMetrics(events)...)
	anomalies = append(anomalies, DetectPartialTraces(events)...)

	return Analysis{
		Hypotheses: hypotheses,
		Anomalies:  anomalies,
	}
}
