package incident

import (
	"time"

	"incident-engine/event"
)

type IncidentWindow struct {
	Start     time.Time
	Events    []event.Event
	Active    bool
	LastEvent time.Time

	// rolling buffer for pre-trigger context
	buffer []event.Event
}

const (
	ContextWindow = 5 * time.Minute
	CloseAfter    = 2 * time.Minute
)

func NewIncidentWindow() *IncidentWindow {
	return &IncidentWindow{
		Events: make([]event.Event, 0),
		buffer: make([]event.Event, 0),
	}
}

func IsStrongTrigger(evt event.Event) bool {
	return evt.Message == "db connection pool exhausted"
}


func (w *IncidentWindow) Ingest(evt event.Event) bool {
	now := evt.Timestamp

	// 1️⃣ Always maintain rolling buffer
	w.buffer = append(w.buffer, evt)
	cutoff := now.Add(-ContextWindow)

	var trimmed []event.Event
	for _, e := range w.buffer {
		if e.Timestamp.After(cutoff) {
			trimmed = append(trimmed, e)
		}
	}
	w.buffer = trimmed

	// 2️⃣ If window not active, check trigger
	if !w.Active {
		if IsStrongTrigger(evt) {
			w.Active = true
			w.Start = evt.Timestamp
			w.Events = append([]event.Event{}, w.buffer...)
			w.LastEvent = evt.Timestamp
			return true // analyze now
		}
		return false
	}

	// 3️⃣ Window active → collect events
	w.Events = append(w.Events, evt)
	w.LastEvent = evt.Timestamp

	// 4️⃣ Auto-close after inactivity
	if now.Sub(w.LastEvent) > CloseAfter {
		w.Active = false
		w.Events = nil
		w.buffer = nil
	}

	return false
}
