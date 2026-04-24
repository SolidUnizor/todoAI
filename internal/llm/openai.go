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

type OpenAIConfig struct {
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

type openAIProvider struct {
	cfg    OpenAIConfig
	client *http.Client
}

func NewOpenAIProvider(cfg OpenAIConfig) LLMClient {
	return &openAIProvider{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func (p *openAIProvider) callLLM(ctx context.Context, prompt string) (string, error) {
	reqBody, _ := json.Marshal(map[string]interface{}{
		"model": p.cfg.Model,
		"messages": []map[string]string{
			{"role": "system", "content": "You are a precise task management assistant. ALWAYS return ONLY valid JSON matching the requested schema. Do not include markdown formatting, explanations, or extra text."},
			{"role": "user", "content": prompt},
		},
		"temperature": 0.1,
	})

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.cfg.BaseURL+"/chat/completions", bytes.NewBuffer(reqBody))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.cfg.APIKey))

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("empty choices from LLM")
	}

	content := strings.TrimSpace(result.Choices[0].Message.Content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimSuffix(content, "```")
	return strings.TrimSpace(content), nil
}

func (p *openAIProvider) Categorize(ctx context.Context, title, description string) (string, error) {
	prompt := fmt.Sprintf(`Suggest exactly ONE category for this task. Return JSON: {"category": "string"}
Title: %s
Description: %s`, title, description)

	raw, err := p.callLLM(ctx, prompt)
	if err != nil {
		return "General", fmt.Errorf("categorize llm: %w", err)
	}
	var res struct {
		Category string `json:"category"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return "General", fmt.Errorf("parse categorization: %w", err)
	}
	return res.Category, nil
}

func (p *openAIProvider) Decompose(ctx context.Context, title, description string) ([]SubTask, error) {
	prompt := fmt.Sprintf(`Break this complex task into 2-4 actionable subtasks. Return JSON: {"subtasks": [{"title": "...", "description": "..."}]}
Main Task: %s
Details: %s`, title, description)

	raw, err := p.callLLM(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("decompose llm: %w", err)
	}
	var res struct {
		Subtasks []SubTask `json:"subtasks"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return nil, fmt.Errorf("parse decomposition: %w", err)
	}
	return res.Subtasks, nil
}

func (p *openAIProvider) SuggestPriority(ctx context.Context, description string, dueDate *time.Time) (string, error) {
	dueStr := "none"
	if dueDate != nil {
		dueStr = dueDate.Format("2006-01-02")
	}
	prompt := fmt.Sprintf(`Suggest priority: low, medium, or high based on context and deadline. Return JSON: {"priority": "low|medium|high"}
Description: %s
Due Date: %s`, description, dueStr)

	raw, err := p.callLLM(ctx, prompt)
	if err != nil {
		return "medium", fmt.Errorf("priority llm: %w", err)
	}
	var res struct {
		Priority string `json:"priority"`
	}
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return "medium", fmt.Errorf("parse priority: %w", err)
	}
	return strings.ToLower(res.Priority), nil
}

func (p *openAIProvider) Summarize(ctx context.Context, tasks []TaskSummary) (WorkloadSummary, error) {
	b, _ := json.Marshal(tasks)
	prompt := fmt.Sprintf(`Analyze these tasks and return a workload summary. Return JSON: {"overdue_count": number, "due_soon_count": number, "priority_breakdown": "string", "natural_language": "string"}
Tasks: %s`, string(b))

	raw, err := p.callLLM(ctx, prompt)
	if err != nil {
		return WorkloadSummary{NaturalLanguage: "Unable to generate summary."}, fmt.Errorf("summarize llm: %w", err)
	}
	var res WorkloadSummary
	if err := json.Unmarshal([]byte(raw), &res); err != nil {
		return WorkloadSummary{NaturalLanguage: "Unable to parse summary."}, fmt.Errorf("parse summary: %w", err)
	}
	return res, nil
}
