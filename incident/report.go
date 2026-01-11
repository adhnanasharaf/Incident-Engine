// package incident

// import (
// 	"fmt"
// 	"strings"
// )

// func GenerateReport(analysis Analysis) string {
// 	if len(analysis.Hypotheses) == 0 {
// 		return "No hypotheses available"
// 	}

// 	top := analysis.Hypotheses[0]

// 	var b strings.Builder

// 	b.WriteString("INCIDENT REPORT\n\n")

// 	b.WriteString("Probable Root Cause\n")
// 	b.WriteString(fmt.Sprintf(
// 		"Service: %s\nConfidence: %.2f\n\n",
// 		top.Service,
// 		top.Confidence,
// 	))

// 	b.WriteString("Key Evidence:\n")
// 	for _, ev := range top.Supporting {
// 		b.WriteString(fmt.Sprintf(
// 			"- %s %s: %s (%s)\n",
// 			ev.Event.Timestamp.Format("15:04"),
// 			ev.Event.Type,
// 			ev.Event.Message,
// 			ev.Strength,
// 		))
// 	}

// 	if len(analysis.Anomalies) > 0 {
// 		b.WriteString("\nKnown Uncertainties:\n")
// 		for _, a := range analysis.Anomalies {
// 			b.WriteString(fmt.Sprintf("- %s\n", a.Reason))
// 		}
// 	}

// 	return b.String()
// }



package incident

import "fmt"

func PrintReport(hypotheses []Hypothesis) {
	if len(hypotheses) == 0 {
		fmt.Println("No incident detected")
		return
	}

	top := hypotheses[0]

	fmt.Println("INCIDENT REPORT")
	fmt.Println()

	fmt.Println("Probable Root Cause")
	fmt.Printf("Service: %s\n", top.Service)
	fmt.Printf("Confidence: %.2f\n\n", top.Confidence)

	fmt.Println("Key Evidence:")
	for _, e := range top.Supporting {
		fmt.Printf(
			"- %s %s: %s (%s)\n",
			e.Event.Timestamp.Format("15:04"),
			e.Event.Type,
			e.Event.Message,
			e.Strength,
		)
	}

	fmt.Println("\nExplanation")
	fmt.Println(ExplainHypothesis(top))
}
