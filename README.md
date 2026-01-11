# Incident Engine

A **deterministic, explainable incident analysis engine** that ingests real-time telemetry (logs), detects incidents using explicit triggers and windows, performs **rule-based root cause analysis**, and optionally uses **AI for human-readable explanations** — never for decision-making.

This project is intentionally designed to reflect **senior-level production thinking**: strong separation of concerns, deterministic core logic, testable behavior, and a strictly constrained role for AI.

---

## ✨ Why This Project Exists

Most incident tools today either:

* rely too heavily on opaque AI decisions, or
* hardcode brittle alert rules without context

This engine explores a **middle path**:

* Deterministic, auditable logic decides *what happened*
* AI is used only to explain *why the system believes that*
* Every decision is reproducible, testable, and debuggable

Think of this system as a **junior SRE that never panics**, plus a **senior SRE that calmly explains the conclusion**.

---

## 🧠 High-Level Architecture

```
OTLP Logs (HTTP)
        ↓
Ingest Layer
        ↓
Event Channel
        ↓
Processor (Stateful)
        ↓
Incident Window
        ↓
Evidence Builder
        ↓
Hypothesis Engine
        ↓
Ranking & Confidence
        ↓
Incident Report
        ↓
(Optional) AI Explanation
```

Key design choice:

> **AI is never allowed to influence scoring, ranking, or confidence.**

---

## 📦 Project Structure

```
incident-engine/
├── main.go                  # Entry point, HTTP server, orchestration
├── event/
│   └── event.go              # Canonical event model
├── ingest/
│   └── otlp_logs.go          # OTLP log ingestion (HTTP)
├── incident/
│   ├── processor.go          # Stateful incident processor
│   ├── window.go             # Incident window & trigger logic
│   ├── evidence.go           # Evidence scoring (weak/medium/strong)
│   ├── hypothesis.go         # Hypothesis generation & ranking
│   ├── report.go             # Human-readable report output
│   ├── explain.go            # Deterministic explanation fallback
│   └── ai_explainer.go       # Constrained AI explainer (Ollama)
```

---

## 🔁 Runtime Flow (End-to-End)

### 1. Log Ingestion

* Logs are received via an OTLP-compatible HTTP endpoint (`/v1/logs`)
* Payloads are decoded into structured `event.Event` objects
* Events are pushed into a buffered Go channel

This layer does **no analysis** — it only converts transport data into domain events.

---

### 2. Processor (Stateful Core)

The processor runs in its own goroutine and receives events sequentially.

Responsibilities:

* Feed events into the incident window
* Decide *when* analysis should run
* Ensure incidents are not continuously re-triggered

This guarantees **order, determinism, and debuggability**.

---

### 3. Incident Window

The incident window is a **state machine**.

Key concepts:

* **Strong Trigger**: a high-signal event (e.g. `db connection pool exhausted`)
* **Context Window**: rolling buffer of events before the trigger
* **Active Window**: collects all events related to the incident
* **Auto-Close**: closes after inactivity to prevent stale incidents

This ensures:

* Incidents are analyzed **only when something serious happens**
* Historical noise is not misattributed

---

### 4. Evidence Construction

Each event inside the incident window is converted into **Evidence**:

* Weak: contextual hints (retries, warnings)
* Medium: risky changes (deploys)
* Strong: direct failures or saturation signals

This step is purely rule-based and deterministic.

---

### 5. Hypothesis Engine (Core RCA Logic)

For every service involved in the incident:

* All its evidence is grouped
* A hypothesis is created
* Evidence strengths are converted into a numeric score

Example:

```
service-b
  deploy (medium) → +2
  retry (weak)    → +1
  pool exhausted  → +3

Total Score: 6
```

This mirrors how real engineers reason during postmortems.

---

### 6. Confidence Calculation

Confidence is **relative**, not absolute:

```
confidence = hypothesis_score / sum_of_all_scores
```

This prevents false certainty and communicates ambiguity honestly.

---

### 7. Reporting

The top-ranked hypothesis is selected and printed with:

* Service name
* Confidence
* Chronological supporting evidence

At this point, the incident decision is already complete.

---

### 8. AI Explanation (Optional, Constrained)

AI is used **only after** the decision is made.

Rules enforced in the prompt:

* AI must not invent facts
* AI must only reference provided evidence
* AI cannot change scores or confidence

If AI fails, a deterministic explanation is used instead.

This makes AI:

* replaceable
* safe
* non-authoritative

---

## 🧪 Testing Philosophy

Tests focus on **behavioral guarantees**, not output text.

Examples:

* Incident windows open only on strong triggers
* Weak events never start incidents
* State transitions are deterministic

This ensures regressions are caught early and logic remains trustworthy.

---

## 🚀 Running the Project

### Start the engine

```bash
go run .
```

### Send sample logs

```bash
curl -X POST http://localhost:4318/v1/logs \
  -H "Content-Type: application/json" \
  -d '{ ... }'
```

The engine will print:

* Incident timeline
* Root cause assessment
* AI-generated explanation

---
## Screenshot
<img width="1903" height="784" alt="Screenshot 2026-01-10 at 10 47 21 PM" src="https://github.com/user-attachments/assets/1210c432-b7c9-4b5a-9697-62ee8c64647d" />

---

## 🧩 Design Principles (What This Project Demonstrates)

* Deterministic over probabilistic for core logic
* Explicit state machines over implicit behavior
* AI as an explainer, not a decider
* Confidence as a first-class concept
* Systems that still work when AI is unavailable

---

## 🔮 Future Enhancements (Optional)

These were intentionally left out to keep the core system focused:

* Incident deduplication
* Multi-service causal graphs
* Incident replay / simulation
* Persistent storage
* Metrics and alerting integration

The current design already supports these without refactoring.

---

## 🧠 Final Note

This project is not a demo.

It is a **thinking exercise in building safe, explainable, production-grade incident systems**.

Every tradeoff here is intentional.

---

*Built with Go, discipline, and a strong dislike for magic.*
