package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"todoAI/internal/domain"
	"todoAI/internal/llm"
	"todoAI/internal/service"

	"github.com/labstack/echo/v4"
)

type TaskHandler struct {
	svc *service.TaskService
}

func NewTaskHandler(svc *service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

func (h *TaskHandler) Register(g *echo.Group) {
	g.POST("", h.createTask)
	g.GET("", h.listTasks)
	g.GET("/:id", h.getTask)
	g.PUT("/:id", h.updateTask)
	g.DELETE("/:id", h.deleteTask)
	g.POST("/:id/categorize", h.categorizeTask)
	g.POST("/:id/decompose", h.decomposeTask)
	g.POST("/:id/priority", h.suggestPriority)
	g.GET("/summary", h.workloadSummary)
}

func (h *TaskHandler) createTask(c echo.Context) error {
	var input struct {
		Title       string  `json:"title"`
		Description string  `json:"description"`
		Priority    string  `json:"priority"`
		Status      string  `json:"status"`
		DueDate     *string `json:"due_date"`
	}
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	var dueDate *time.Time
	if input.DueDate != nil && *input.DueDate != "" {
		parsed, err := time.Parse("2006-01-02", *input.DueDate)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid date format"})
		}
		dueDate = &parsed
	}
	task := &domain.Task{
		Title:       input.Title,
		Description: input.Description,
		Priority:    domain.Priority(input.Priority),
		Status:      domain.Status(input.Status),
		DueDate:     dueDate,
	}
	result, err := h.svc.CreateTask(c.Request().Context(), task)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, result)
}

func (h *TaskHandler) listTasks(c echo.Context) error {
	filter := domain.TaskFilter{
		Search: c.QueryParam("search"),
		Limit:  20,
		Offset: 0,
	}
	if s := c.QueryParam("status"); s != "" {
		val := domain.Status(s)
		filter.Status = &val
	}
	if p := c.QueryParam("priority"); p != "" {
		val := domain.Priority(p)
		filter.Priority = &val
	}
	if l := c.QueryParam("limit"); l != "" {
		if n, err := strconv.Atoi(l); err == nil && n > 0 {
			filter.Limit = n
		}
	}
	if o := c.QueryParam("offset"); o != "" {
		if n, err := strconv.Atoi(o); err == nil && n >= 0 {
			filter.Offset = n
		}
	}
	tasks, err := h.svc.ListTasks(c.Request().Context(), filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, tasks)
}

func (h *TaskHandler) getTask(c echo.Context) error {
	id := c.Param("id")
	task, err := h.svc.GetTask(c.Request().Context(), id)
	if err != nil {
		code := http.StatusInternalServerError
		if strings.Contains(err.Error(), "not found") {
			code = http.StatusNotFound
		}
		return c.JSON(code, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, task)
}

func (h *TaskHandler) updateTask(c echo.Context) error {
	id := c.Param("id")
	var updates domain.TaskUpdate
	if err := c.Bind(&updates); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request body"})
	}
	updates.UpdatedAt = time.Now()
	result, err := h.svc.UpdateTask(c.Request().Context(), id, &updates)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

func (h *TaskHandler) deleteTask(c echo.Context) error {
	id := c.Param("id")
	if err := h.svc.DeleteTask(c.Request().Context(), id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *TaskHandler) categorizeTask(c echo.Context) error {
	id := c.Param("id")
	category, err := h.svc.CategorizeTask(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"category": category})
}

func (h *TaskHandler) decomposeTask(c echo.Context) error {
	id := c.Param("id")
	subtasks, err := h.svc.DecomposeTask(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string][]llm.SubTask{"subtasks": subtasks})
}

func (h *TaskHandler) suggestPriority(c echo.Context) error {
	id := c.Param("id")
	priority, err := h.svc.SuggestPriority(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"priority": priority})
}

func (h *TaskHandler) workloadSummary(c echo.Context) error {
	summary, err := h.svc.GenerateWorkloadSummary(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, summary)
}
