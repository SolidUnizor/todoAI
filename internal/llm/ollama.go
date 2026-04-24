package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type OllamaConfig struct {
	BaseURL string
	Model   string
	Timeout time.Duration
}

type ollamaProvider struct {
	cfg    OllamaConfig
	client *http.Client
}

func NewOllamaProvider(cfg OllamaConfig) LLMClient {
	return &ollamaProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func (p *ollamaProvider) callLLM(ctx context.Context, prompt string) (string, error) {
	reqBody, _ := json.Marshal(map[string]interface{}{
		"model":  p.cfg.Model,
		"prompt": prompt,
		"stream": false,
		"format": "json",
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.cfg.BaseURL+"/generate", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama API error: %d", resp.StatusCode)
	}

	var result struct {
		Response string `json:"response"`
		Done     bool   `json:"done"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	content := strings.TrimSpace(result.Response)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimSuffix(content, "```")
	return strings.TrimSpace(content), nil
}

func (p *ollamaProvider) Categorize(ctx context.Context, title, description string) (string, error) {
	prompt := fmt.Sprintf(`You are a task categorizer. Return ONLY valid JSON: {"category": "string"}.
Categorize this task:
Title: %s
Description: %s`, title, description)

	raw, err := p.callLLM(ctx, prompt)
	if err != nil {
		return "General", fmt.Errorf("categorize: %w", err)
	}
	var res struct {
		Category string `json:"category"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return "General", fmt.Errorf("parse category: %w", err)
	}
	return res.Category, nil
}

func (p *ollamaProvider) Decompose(ctx context.Context, title, description string) ([]SubTask, error) {
	prompt := fmt.Sprintf(`Break this task into 2-4 subtasks. Return ONLY JSON: {"subtasks": [{"title": "...", "description": "..."}]}.
Main task: %s
Details: %s`, title, description)

	raw, err := p.callLLM(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("decompose: %w", err)
	}
	var res struct {
		Subtasks []SubTask `json:"subtasks"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return nil, fmt.Errorf("parse subtasks: %w", err)
	}
	return res.Subtasks, nil
}

func (p *ollamaProvider) SuggestPriority(ctx context.Context, description string, dueDate *time.Time) (string, error) {
	dueStr := "none"
	if dueDate != nil {
		dueStr = dueDate.Format("2006-01-02")
	}
	prompt := fmt.Sprintf(`Suggest priority: low, medium, or high. Return ONLY JSON: {"priority": "low|medium|high"}.
Description: %s
Due date: %s`, description, dueStr)

	raw, err := p.callLLM(ctx, prompt)
	if err != nil {
		return "medium", fmt.Errorf("priority: %w", err)
	}
	var res struct {
		Priority string `json:"priority"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return "medium", fmt.Errorf("parse priority: %w", err)
	}
	return strings.ToLower(res.Priority), nil
}

func (p *ollamaProvider) Summarize(ctx context.Context, tasks []TaskSummary) (WorkloadSummary, error) {
	b, _ := json.Marshal(tasks)
	prompt := fmt.Sprintf(`Analyze tasks and return JSON: {"overdue_count": number, "due_soon_count": number, "priority_breakdown": "string", "natural_language": "string"}.
Tasks: %s`, string(b))

	raw, err := p.callLLM(ctx, prompt)
	if err != nil {
		return WorkloadSummary{NaturalLanguage: "Unable to generate summary."}, fmt.Errorf("summarize: %w", err)
	}
	var res WorkloadSummary
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return WorkloadSummary{NaturalLanguage: "Unable to parse summary."}, fmt.Errorf("parse summary: %w", err)
	}
	return res, nil
}
