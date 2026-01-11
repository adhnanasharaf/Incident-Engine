package incident

import (
	"strings"

	"incident-engine/event"
)

func ClassifyEvent(e event.Event) event.Event {
	msg := strings.ToLower(e.Message)

	switch {
	case strings.Contains(msg, "deployed"):
		e.Type = event.DeployEvent

	case strings.Contains(msg, "connection pool"):
		e.Type = event.MetricEvent

	default:
		e.Type = event.LogEvent
	}

	return e
}
