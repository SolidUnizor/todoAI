package llm

import (
	"context"
	"time"
)

type SubTask struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

type WorkloadSummary struct {
	OverdueCount      int    `json:"overdue_count"`
	DueSoonCount      int    `json:"due_soon_count"`
	PriorityBreakdown string `json:"priority_breakdown"`
	NaturalLanguage   string `json:"natural_language"`
}

type TaskSummary struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Priority    string     `json:"priority"`
	Status      string     `json:"status"`
	DueDate     *time.Time `json:"due_date,omitempty"`
}

type LLMClient interface {
	Categorize(ctx context.Context, title, description string) (string, error)
	Decompose(ctx context.Context, title, description string) ([]SubTask, error)
	SuggestPriority(ctx context.Context, description string, dueDate *time.Time) (string, error)
	Summarize(ctx context.Context, tasks []TaskSummary) (WorkloadSummary, error)
}
