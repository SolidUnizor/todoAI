package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"todoAI/internal/domain"
	"todoAI/internal/handler"
	"todoAI/internal/llm"
	postgresrepo "todoAI/internal/repository/postgres"
	"todoAI/internal/service"
)

func main() {
	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
			getEnv("DB_USER", "postgres"),
			getEnv("DB_PASS", "postgres"),
			getEnv("DB_HOST", "localhost"),
			getEnv("DB_PORT", "5432"),
			getEnv("DB_NAME", "todoai"))
	}

	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		log.Fatalf("parse db config: %v", err)
	}
	config.MaxConns = 20
	config.MinConns = 5
	config.MaxConnLifetime = 30 * time.Minute
	config.MaxConnIdleTime = 10 * time.Minute
	config.HealthCheckPeriod = 1 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatalf("connect to db: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	taskRepo := postgresrepo.NewTaskRepository(pool)

	llmProvider := getEnv("LLM_PROVIDER", "openai")
	llmClient, err := llm.NewLLMClient(llmProvider)
	if err != nil {
		log.Printf("⚠️  LLM init warning: %v (fallback mode enabled)", err)
	}

	taskSvc := service.NewTaskService(taskRepo, llmClient)

	taskHandler := handler.NewTaskHandler(taskSvc)
	api := e.Group("/api/v1/tasks")
	taskHandler.Register(api)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.HTTPErrorHandler = func(err error, c echo.Context) {
		code := http.StatusInternalServerError
		msg := "internal error"
		var appErr *domain.AppError
		if errors.As(err, &appErr) {
			if appErr.Code != 0 {
				code = appErr.Code
			}
			msg = appErr.Public
		}
		c.JSON(code, map[string]string{"error": msg})
	}

	port := getEnv("PORT", "8080")
	log.Printf("🚀 Server starting on :%s (LLM: %s)", port, llmProvider)
	if err := e.Start(":" + port); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
