package incident

import "incident-engine/event"
import "time"

type Anomaly struct {
	Event event.Event
	Reason string
}

func DetectLateEvents(events []event.Event) []Anomaly {
	var anomalies []Anomaly

	for _, e := range events {
		if e.ReceivedAt.After(e.Timestamp.Add(2 * time.Minute)) {
			anomalies = append(anomalies, Anomaly{
				Event: e,
				Reason: "event arrived late",
			})
		}
	}

	return anomalies
}

func DetectMissingMetrics(events []event.Event) []Anomaly {
	seenMetrics := make(map[string]bool)
	seenServices := make(map[string]bool)

	for _, e := range events {
		seenServices[e.Service] = true
		if e.Type == event.MetricEvent {
			seenMetrics[e.Service] = true
		}
	}

	var anomalies []Anomaly
	for service := range seenServices {
		if !seenMetrics[service] {
			anomalies = append(anomalies, Anomaly{
				Reason: "no metrics observed for service: " + service,
			})
		}
	}

	return anomalies
}

func DetectPartialTraces(events []event.Event) []Anomaly {
	traceCounts := make(map[string]int)

	for _, e := range events {
		if e.TraceID != "" {
			traceCounts[e.TraceID]++
		}
	}

	var anomalies []Anomaly
	for traceID, count := range traceCounts {
		if count < 3 {
			anomalies = append(anomalies, Anomaly{
				Reason: "partial trace detected: " + traceID,
			})
		}
	}

	return anomalies
}
