// package incident

// import "fmt"

// type ExplanationInput struct {
// 	Service    string
// 	Evidence   []Evidence
// 	Confidence float64
// }


// func ExplainHypothesis(h Hypothesis) string {
// 	explanation := fmt.Sprintf(
// 		"Service %s is the most likely root cause (confidence %.2f). ",
// 		h.Service,
// 		h.Confidence,
// 	)

// 	explanation += "This conclusion is based on the following evidence: "

// 	for _, ev := range h.Supporting {
// 		explanation += fmt.Sprintf(
// 			"At %s, a %s event occurred (%s). ",
// 			ev.Event.Timestamp.Format("15:04"),
// 			ev.Event.Type,
// 			ev.Event.Message,
// 		)
// 	}

// 	explanation += "While this evidence is strong, alternative causes cannot be fully ruled out."

// 	return explanation
// }

package incident

// This is the ONLY public explainer
func ExplainHypothesis(h Hypothesis) string {
	return explainWithAI(h)
}
