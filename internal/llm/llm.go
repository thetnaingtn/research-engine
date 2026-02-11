package llm

import (
	"context"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

// NewLLM creates a new OpenAI LLM client
func NewLLM(model string) (llms.Model, error) {
	return openai.New(
		openai.WithModel(model),
	)
}

// GenerateText calls the LLM with a prompt and returns the response text
func GenerateText(ctx context.Context, llm llms.Model, prompt string) (string, error) {
	return llms.GenerateFromSinglePrompt(ctx, llm, prompt)
}
