package domain

import (
	"errors"
	"time"
)

type Priority string
type Status string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID          string     `json:"id" db:"id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description,omitempty" db:"description"`
	Priority    Priority   `json:"priority" db:"priority"`
	Status      Status     `json:"status" db:"status"`
	DueDate     *time.Time `json:"due_date,omitempty" db:"due_date"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
}

func (t *Task) Validate() error {
	if t.Title == "" {
		return errors.New("title is required")
	}
	if t.Priority != PriorityLow && t.Priority != PriorityMedium && t.Priority != PriorityHigh {
		return errors.New("invalid priority")
	}
	if t.Status != StatusPending && t.Status != StatusInProgress && t.Status != StatusDone {
		return errors.New("invalid status")
	}
	return nil
}

type TaskFilter struct {
	Status   *Status   `json:"status,omitempty"`
	Priority *Priority `json:"priority,omitempty"`
	Search   string    `json:"search,omitempty"`
	Limit    int       `json:"limit,omitempty"`
	Offset   int       `json:"offset,omitempty"`
}

type TaskUpdate struct {
	Title       *string    `json:"title,omitempty"`
	Description *string    `json:"description,omitempty"`
	Priority    *Priority  `json:"priority,omitempty"`
	Status      *Status    `json:"status,omitempty"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	UpdatedAt   time.Time  `json:"-"`
}

type AppError struct {
	Op     string
	Err    error
	Code   int
	Public string
}

func (e *AppError) Error() string {
	if e.Public != "" {
		return e.Public
	}
	return e.Err.Error()
}

func (e *AppError) Unwrap() error { return e.Err }

func NewAppError(op string, public string, err error) *AppError {
	return &AppError{Op: op, Err: err, Public: public, Code: 500}
}

var (
	ErrNotFound   = errors.New("not found")
	ErrInvalidID  = errors.New("invalid ID")
	ErrInternal   = errors.New("internal error")
	ErrValidation = errors.New("validation failed")
)
