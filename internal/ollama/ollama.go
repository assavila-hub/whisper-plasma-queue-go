package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func ListModels(baseURL string) []string {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(strings.TrimRight(baseURL, "/") + "/api/tags")
	if err != nil {
		return nil
	}
	defer resp.Body.Close()

	var payload struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil
	}
	out := make([]string, 0, len(payload.Models))
	for _, m := range payload.Models {
		if m.Name != "" {
			out = append(out, m.Name)
		}
	}
	return out
}

func Summarize(baseURL, model, transcript string) (string, error) {
	text := strings.TrimSpace(transcript)
	if text == "" {
		return "", fmt.Errorf("transcript is empty")
	}
	if len(text) <= 12000 {
		return callGenerate(baseURL, model, "Produce a structured Markdown summary (Executive Summary, Key Topics, Action Items):\n\n"+text)
	}

	var parts []string
	for i := 0; i < len(text); i += 10000 {
		end := i + 10000
		if end > len(text) {
			end = len(text)
		}
		part, err := callGenerate(baseURL, model, "Summarize key points concisely:\n\n"+text[i:end])
		if err != nil {
			return "", err
		}
		parts = append(parts, part)
	}
	return callGenerate(baseURL, model, "Synthesize these summaries into one structured Markdown summary:\n\n"+strings.Join(parts, "\n\n"))
}

func callGenerate(baseURL, model, prompt string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model":  model,
		"prompt": prompt,
		"stream": false,
	})
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Post(strings.TrimRight(baseURL, "/")+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return strings.TrimSpace(result.Response), nil
}
