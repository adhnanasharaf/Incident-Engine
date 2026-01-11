// package main

// import (
// 	"fmt"
// 	"time"

// 	"log"
// 	"net/http"

// 	"incident-engine/data"
// 	"incident-engine/incident"
// )

// func main() {
// 	events := data.SampleEvents()

// 	start := time.Date(2026,1,1,12,28,0,0,time.UTC)
// 	end   := time.Date(2026,1,1,12,35,0,0,time.UTC)

// 	timeline := incident.BuildTimeline(events, start, end)

// 		fmt.Println("INCIDENT TIMELINE")
// 	for _, e := range timeline {
// 		fmt.Printf(
// 			"%s | %s | %s | %s\n",
// 			e.Timestamp.Format("15:04:05"),
// 			e.Service,
// 			e.Type,
// 			e.Message,
// 		)
// 	}
// 	fmt.Println("\nEVIDENCE")
// 	for _, e := range timeline {
// 		ev := incident.ScoreEvent(e)
// 		fmt.Printf(
// 			"%s | %s | %s | %s | %s\n",
// 			ev.Event.Timestamp.Format("15:04:05"),
// 			ev.Event.Service,
// 			ev.Event.Type,
// 			ev.Strength,
// 			ev.Event.Message,
// 		)
// 	}
// 	var evidence []incident.Evidence
// 	for _, e := range timeline {
// 		evidence = append(evidence, incident.ScoreEvent(e))
// 	}
	
// 	hypotheses := incident.BuildHypotheses(evidence)
	
// 	fmt.Println("\nHYPOTHESES")
// 	for _, h := range hypotheses {
// 		fmt.Printf(
// 			"Service: %s | Supporting Evidence: %d\n",
// 			h.Service,
// 			len(h.Supporting),
// 		)
// 	}
// 	hypotheses = incident.RankHypotheses(hypotheses)

// hypotheses = incident.RankHypotheses(hypotheses)
// hypotheses = incident.AddConfidence(hypotheses)
// hypotheses = incident.SortHypotheses(hypotheses)

// fmt.Println("\nINCIDENT ASSESSMENT")
// for _, h := range hypotheses {
// 	fmt.Printf(
// 		"Service: %s | Score: %d | Confidence: %.2f\n",
// 		h.Service,
// 		h.Score,
// 		h.Confidence,
// 	)
// }
// analysis := incident.Analyze(events, hypotheses)
// report := incident.GenerateReport(analysis)


// fmt.Println("\n" + report)
// }

//////////////////////////////////////////////////////////////////////////

package main

import (
	"log"
	"net/http"

	"incident-engine/event"
	"incident-engine/incident"
	"incident-engine/ingest"
)


func main() {
	events := make(chan event.Event, 100)


	processor := incident.NewProcessor()

go func() {
	log.Println("PROCESSOR goroutine started")
	for evt := range events {
		log.Println("PROCESSOR received event")
		processor.Ingest(evt)
		processor.Analyze()
	}
}()



	http.HandleFunc("/v1/logs", ingest.LogsHandler(events))

	log.Println("OTLP log ingest listening on :4318")
	log.Fatal(http.ListenAndServe(":4318", nil))
}
