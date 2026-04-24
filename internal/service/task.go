package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"todoAI/internal/domain"
	"todoAI/internal/llm"
	"todoAI/internal/repository"
)

type TaskService struct {
	repo repository.TaskRepository
	llm  llm.LLMClient
}

func NewTaskService(repo repository.TaskRepository, llmClient llm.LLMClient) *TaskService {
	return &TaskService{repo: repo, llm: llmClient}
}

func (s *TaskService) CreateTask(ctx context.Context, t *domain.Task) (*domain.Task, error) {
	if err := t.Validate(); err != nil {
		return nil, domain.NewAppError("CreateTask", domain.ErrValidation.Error(), err)
	}
	now := time.Now()
	t.CreatedAt = now
	t.UpdatedAt = now
	return s.repo.Create(ctx, t)
}

func (s *TaskService) GetTask(ctx context.Context, id string) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, domain.NewAppError("GetTask", "task not found", err)
		}
		return nil, domain.NewAppError("GetTask", domain.ErrInternal.Error(), err)
	}
	return task, nil
}

func (s *TaskService) ListTasks(ctx context.Context, filter domain.TaskFilter) ([]*domain.Task, error) {
	tasks, err := s.repo.List(ctx, filter)
	if err != nil {
		return nil, domain.NewAppError("ListTasks", domain.ErrInternal.Error(), err)
	}
	return tasks, nil
}

func (s *TaskService) UpdateTask(ctx context.Context, id string, updates *domain.TaskUpdate) (*domain.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, domain.NewAppError("UpdateTask", "task not found", err)
	}
	if updates.Title != nil {
		task.Title = *updates.Title
	}
	if updates.Description != nil {
		task.Description = *updates.Description
	}
	if updates.Priority != nil {
		task.Priority = *updates.Priority
	}
	if updates.Status != nil {
		task.Status = *updates.Status
	}
	if updates.DueDate != nil {
		task.DueDate = updates.DueDate
	}
	task.UpdatedAt = time.Now()
	updated, err := s.repo.Update(ctx, task)
	if err != nil {
		return nil, domain.NewAppError("UpdateTask", domain.ErrInternal.Error(), err)
	}
	return updated, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return domain.NewAppError("DeleteTask", domain.ErrInternal.Error(), err)
	}
	return nil
}

// US-3: LLM Smart Categorization
func (s *TaskService) CategorizeTask(ctx context.Context, id string) (string, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("get task: %w", err)
	}
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	category, err := s.llm.Categorize(ctxWithTimeout, task.Title, task.Description)
	if err != nil {
		return s.heuristicCategory(task.Title, task.Description), nil
	}
	return category, nil
}

// US-4: LLM Task Decomposition
func (s *TaskService) DecomposeTask(ctx context.Context, id string) ([]llm.SubTask, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get task: %w", err)
	}
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	subtasks, err := s.llm.Decompose(ctxWithTimeout, task.Title, task.Description)
	if err != nil {
		return nil, fmt.Errorf("llm decompose failed: %w", err)
	}
	return subtasks, nil
}

// US-5: LLM Priority Suggestion
func (s *TaskService) SuggestPriority(ctx context.Context, id string) (string, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("get task: %w", err)
	}
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	priority, err := s.llm.SuggestPriority(ctxWithTimeout, task.Description, task.DueDate)
	if err != nil {
		return s.heuristicPriority(task.Description, task.DueDate), nil
	}
	return priority, nil
}

// US-6: LLM Workload Summary
func (s *TaskService) GenerateWorkloadSummary(ctx context.Context) (llm.WorkloadSummary, error) {
	tasks, err := s.repo.List(ctx, domain.TaskFilter{})
	if err != nil {
		return llm.WorkloadSummary{}, fmt.Errorf("list tasks: %w", err)
	}
	summaries := make([]llm.TaskSummary, 0, len(tasks))
	for _, t := range tasks {
		summaries = append(summaries, llm.TaskSummary{
			Title:       t.Title,
			Description: t.Description,
			Priority:    string(t.Priority),
			Status:      string(t.Status),
			DueDate:     t.DueDate,
		})
	}
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	summary, err := s.llm.Summarize(ctxWithTimeout, summaries)
	if err != nil {
		return s.fallbackSummary(tasks), nil
	}
	return summary, nil
}

func (s *TaskService) heuristicCategory(title, desc string) string {
	text := strings.ToLower(title + " " + desc)
	switch {
	case strings.Contains(text, "bug") || strings.Contains(text, "fix"):
		return "Bug"
	case strings.Contains(text, "feature") || strings.Contains(text, "new"):
		return "Feature"
	case strings.Contains(text, "meeting") || strings.Contains(text, "call"):
		return "Meeting"
	case strings.Contains(text, "doc") || strings.Contains(text, "write"):
		return "Documentation"
	default:
		return "General"
	}
}

func (s *TaskService) heuristicPriority(desc string, dueDate *time.Time) string {
	if dueDate != nil && dueDate.Before(time.Now()) {
		return "high"
	}
	text := strings.ToLower(desc)
	if strings.Contains(text, "urgent") || strings.Contains(text, "asap") || strings.Contains(text, "critical") {
		return "high"
	}
	if strings.Contains(text, "nice to have") || strings.Contains(text, "later") {
		return "low"
	}
	return "medium"
}

func (s *TaskService) fallbackSummary(tasks []*domain.Task) llm.WorkloadSummary {
	overdue, dueSoon := 0, 0
	now, tomorrow := time.Now(), time.Now().Add(24*time.Hour)
	for _, t := range tasks {
		if t.DueDate != nil && t.Status != domain.StatusDone {
			if t.DueDate.Before(now) {
				overdue++
			} else if t.DueDate.Before(tomorrow) {
				dueSoon++
			}
		}
	}
	return llm.WorkloadSummary{
		OverdueCount:      overdue,
		DueSoonCount:      dueSoon,
		PriorityBreakdown: "fallback",
		NaturalLanguage:   fmt.Sprintf("You have %d overdue and %d due-soon tasks.", overdue, dueSoon),
	}
}
