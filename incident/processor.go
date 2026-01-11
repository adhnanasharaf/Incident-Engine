package incident

import (
	"log"

	"incident-engine/event"
)

type Processor struct {
	Window *IncidentWindow
}

func NewProcessor() *Processor {
	return &Processor{
		Window: NewIncidentWindow(),
	}
}

func (p *Processor) Ingest(evt event.Event) {
	shouldAnalyze := p.Window.Ingest(evt)

	if shouldAnalyze {
		p.Analyze()
	}
}

func (p *Processor) Analyze() {
	if p.Window == nil || !p.Window.Active {
		return
	}

	log.Println("\n=== INCIDENT ANALYSIS ===")

	PrintTimeline(p.Window.Events)

	evidence := BuildEvidence(p.Window.Events)
	hypotheses := BuildHypotheses(evidence)
	hypotheses = RankHypotheses(hypotheses)
	hypotheses = AddConfidence(hypotheses)
	hypotheses = SortHypotheses(hypotheses)

	PrintReport(hypotheses)

	// CLOSE INCIDENT
	p.Window.Active = false
}
