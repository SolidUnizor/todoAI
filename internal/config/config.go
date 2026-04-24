package config

import "os"

type Config struct {
	ServerPort    string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPass        string
	DBName        string
	LLMProvider   string
	LLMAPIKey     string
	LLMBaseURL    string
	LLMModel      string
	LLMAPIVersion string
}

func Load() (*Config, error) {
	return &Config{
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPass:        getEnv("DB_PASS", "postgres"),
		DBName:        getEnv("DB_NAME", "taskmanager"),
		LLMProvider:   getEnv("LLM_PROVIDER", "openai"),
		LLMAPIKey:     os.Getenv("LLM_API_KEY"),
		LLMBaseURL:    getEnv("LLM_BASE_URL", ""),
		LLMModel:      getEnv("LLM_MODEL", ""),
		LLMAPIVersion: getEnv("LLM_API_VERSION", ""),
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
