package llm

import (
	"encoding/json"
	"fmt"
	"strings"
)

const CategoryPromptTemplate = `You are an intelligent task categorization assistant. Your task is to suggest a single, concise category (tag) for a task based on its title and description.
Requirements:
- Return ONLY a valid JSON object: {"category": "string"}
- Category must be 1-2 words, lowercase, in English or Russian.
- If context is insufficient, return {"category": "uncategorized"}.
- Do NOT include markdown, explanations, or extra text.

Examples:
Title: "Prepare Q3 report", Description: "Collect CRM metrics, format in Excel" -> {"category": "reporting"}
Title: "Fix login button", Description: "404 on /login, empty logs" -> {"category": "bugfix"}

Task:
Title: "%s"
Description: "%s"
Response:`

func BuildCategoryPrompt(title, description string) string {
	return fmt.Sprintf(CategoryPromptTemplate, title, description)
}

func ParseLLMResponse(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.ReplaceAll(raw, "```json", "")
	raw = strings.ReplaceAll(raw, "```", "")
	raw = strings.TrimSpace(raw)

	var result struct {
		Category string `json:"category"`
	}
	if err := json.Unmarshal([]byte(raw), &result); err != nil || result.Category == "" {
		return "uncategorized", nil
	}
	return strings.ToLower(result.Category), nil
}
