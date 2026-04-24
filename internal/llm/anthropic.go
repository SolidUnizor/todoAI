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

type AnthropicConfig struct {
	APIKey  string
	Model   string
	Timeout time.Duration
}

type anthropicProvider struct {
	cfg    AnthropicConfig
	client *http.Client
}

func NewAnthropicProvider(cfg AnthropicConfig) LLMClient {
	return &anthropicProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func (p *anthropicProvider) callLLM(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	reqBody, _ := json.Marshal(map[string]interface{}{
		"model":      p.cfg.Model,
		"max_tokens": 1024,
		"system":     systemPrompt,
		"messages": []map[string]string{
			{"role": "user", "content": userPrompt},
		},
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", p.cfg.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("anthropic API error: %d", resp.StatusCode)
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
			Type string `json:"type"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(result.Content) == 0 {
		return "", fmt.Errorf("empty content from Anthropic")
	}

	content := strings.TrimSpace(result.Content[0].Text)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimSuffix(content, "```")
	return strings.TrimSpace(content), nil
}

func (p *anthropicProvider) Categorize(ctx context.Context, title, description string) (string, error) {
	system := "You are a precise task categorizer. Return ONLY valid JSON: {\"category\": \"string\"}. No explanations."
	prompt := fmt.Sprintf("Categorize this task:\nTitle: %s\nDescription: %s", title, description)

	raw, err := p.callLLM(ctx, system, prompt)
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

func (p *anthropicProvider) Decompose(ctx context.Context, title, description string) ([]SubTask, error) {
	system := "You break tasks into 2-4 actionable subtasks. Return ONLY JSON: {\"subtasks\": [{\"title\": \"...\", \"description\": \"...\"}]}."
	prompt := fmt.Sprintf("Decompose this task:\nMain: %s\nDetails: %s", title, description)

	raw, err := p.callLLM(ctx, system, prompt)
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

func (p *anthropicProvider) SuggestPriority(ctx context.Context, description string, dueDate *time.Time) (string, error) {
	system := "Suggest priority: low, medium, or high. Return ONLY JSON: {\"priority\": \"low|medium|high\"}."
	dueStr := "none"
	if dueDate != nil {
		dueStr = dueDate.Format("2006-01-02")
	}
	prompt := fmt.Sprintf("Task description: %s\nDue date: %s", description, dueStr)

	raw, err := p.callLLM(ctx, system, prompt)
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

func (p *anthropicProvider) Summarize(ctx context.Context, tasks []TaskSummary) (WorkloadSummary, error) {
	system := "Analyze tasks and return JSON: {\"overdue_count\": number, \"due_soon_count\": number, \"priority_breakdown\": \"string\", \"natural_language\": \"string\"}."
	b, _ := json.Marshal(tasks)
	prompt := fmt.Sprintf("Analyze these tasks:\n%s", string(b))

	raw, err := p.callLLM(ctx, system, prompt)
	if err != nil {
		return WorkloadSummary{NaturalLanguage: "Unable to generate summary."}, fmt.Errorf("summarize: %w", err)
	}
	var res WorkloadSummary
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return WorkloadSummary{NaturalLanguage: "Unable to parse summary."}, fmt.Errorf("parse summary: %w", err)
	}
	return res, nil
}
