package incident

import (
	"bytes"
	"encoding/json"
	"net/http"
	"fmt"
)

type ollamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

type ollamaResponse struct {
	Response string `json:"response"`
}

func explainWithAI(h Hypothesis) string {
	prompt := buildPrompt(h)

	reqBody := ollamaRequest{
		Model:  "llama3",
		Prompt: prompt,
		Stream: false,
	}

	data, _ := json.Marshal(reqBody)

	resp, err := http.Post(
		"http://localhost:11434/api/generate",
		"application/json",
		bytes.NewBuffer(data),
	)
	if err != nil {
		return explainDeterministic(h)
	}
	defer resp.Body.Close()

	var result ollamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return explainDeterministic(h)
	}

	return result.Response
}

func buildPrompt(h Hypothesis) string {
	prompt := "You are explaining an incident analysis.\n"
	prompt += "You MUST NOT invent facts.\n"
	prompt += "You MUST ONLY use the evidence provided.\n\n"

	prompt += "Service: " + h.Service + "\n"
	prompt += "Confidence: " + formatConfidence(h.Confidence) + "\n\n"

	prompt += "Evidence:\n"
	for _, ev := range h.Supporting {
		prompt += "- " +
			ev.Event.Timestamp.Format("15:04") + " " +
			string(ev.Event.Type) + ": " +
			ev.Event.Message + "\n"
	}

	prompt += "\nExplain why this service is the most likely root cause."
	return prompt
}

func formatConfidence(c float64) string {
	return fmt.Sprintf("%.2f", c)
}

func explainDeterministic(h Hypothesis) string {
	return "Service " + h.Service +
		" is the most likely root cause based on the observed evidence."
}
