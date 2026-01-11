// package incident

// import (
// 	"sort"
// 	"time"

// 	"incident-engine/event"
// )

// func BuildTimeline(events []event.Event, start, end time.Time) []event.Event {
// 	var filtered []event.Event

// 	for _, e := range events {
// 		if !e.Timestamp.Before(start) && !e.Timestamp.After(end) {
// 			filtered = append(filtered, e)
// 		}
// 	}

// 	sort.Slice(filtered, func(i, j int) bool {
// 		return filtered[i].Timestamp.Before(filtered[j].Timestamp)
// 	})

// 	return filtered
// }


package incident

import (
	"fmt"
	"sort"

	"incident-engine/event"
)

func PrintTimeline(events []event.Event) {
	sort.Slice(events, func(i, j int) bool {
		return events[i].Timestamp.Before(events[j].Timestamp)
	})

	fmt.Println("INCIDENT TIMELINE")
	for _, e := range events {
		fmt.Printf(
			"%s | %s | %s | %s\n",
			e.Timestamp.Format("15:04:05"),
			e.Service,
			e.Type,
			e.Message,
		)
	}
	fmt.Println()
}
