package incident 

import "sort"

type Hypothesis struct {
	Service    string
	Supporting []Evidence
	Score      int
	Confidence float64
}


func BuildHypotheses(evidence []Evidence) []Hypothesis {
	hypothesesByService := make(map[string][]Evidence)

	for _, ev := range evidence {
		hypothesesByService[ev.Event.Service] =
			append(hypothesesByService[ev.Event.Service], ev)
	}

	var result []Hypothesis
	for service, evs := range hypothesesByService {
		result = append(result, Hypothesis{
			Service:    service,
			Supporting: evs,
		})
	}

	return result
}
func ScoreHypothesis(h *Hypothesis) {
	score := 0

	for _, ev := range h.Supporting {
		switch ev.Strength {
		case Strong:
			score += 3
		case Medium:
			score += 2
		case Weak:
			score += 1
		}
	}

	h.Score = score
}
func RankHypotheses(hypotheses []Hypothesis) []Hypothesis {
	for i := range hypotheses {
		ScoreHypothesis(&hypotheses[i])
	}
	return hypotheses
}
func AddConfidence(hypotheses []Hypothesis) []Hypothesis {
	total := 0
	for _, h := range hypotheses {
		total += h.Score
	}

	for i := range hypotheses {
		if total > 0 {
			hypotheses[i].Confidence =
				float64(hypotheses[i].Score) / float64(total)
		}
	}

	return hypotheses
}
func SortHypotheses(hypotheses []Hypothesis) []Hypothesis {
	sort.Slice(hypotheses, func(i, j int) bool {
		return hypotheses[i].Score > hypotheses[j].Score
	})
	return hypotheses
}
