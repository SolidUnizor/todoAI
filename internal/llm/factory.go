package llm

import (
	"fmt"
	"os"
	"time"
)

func NewLLMClient(provider string) (LLMClient, error) {
	timeout := 20 * time.Second

	switch provider {
	case "openai":
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("OPENAI_API_KEY environment variable is required")
		}
		baseURL := getEnvDefault("OPENAI_BASE_URL", "https://api.openai.com/v1")
		model := getEnvDefault("OPENAI_MODEL", "gpt-3.5-turbo")
		return NewOpenAIProvider(OpenAIConfig{
			BaseURL: baseURL,
			APIKey:  apiKey,
			Model:   model,
			Timeout: timeout,
		}), nil

	case "anthropic":
		apiKey := os.Getenv("ANTHROPIC_API_KEY")
		if apiKey == "" {
			return nil, fmt.Errorf("ANTHROPIC_API_KEY environment variable is required")
		}
		model := getEnvDefault("ANTHROPIC_MODEL", "claude-3-haiku-20240307")
		return NewAnthropicProvider(AnthropicConfig{
			APIKey:  apiKey,
			Model:   model,
			Timeout: timeout,
		}), nil

	case "ollama":
		baseURL := getEnvDefault("OLLAMA_BASE_URL", "http://localhost:11434/api")
		model := getEnvDefault("OLLAMA_MODEL", "llama3")
		return NewOllamaProvider(OllamaConfig{
			BaseURL: baseURL,
			Model:   model,
			Timeout: timeout,
		}), nil

	default:
		return nil, fmt.Errorf("unsupported LLM provider: %s (supported: openai, anthropic, ollama)", provider)
	}
}

func getEnvDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
