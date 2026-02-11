package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"hello-llm/Go/ch04/internal/llm"
)

const defaultModel = "gpt-4o"

func main() {
	// Check for question argument
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run ./cmd \"<your research question>\"")
		fmt.Println("Example: go run ./cmd \"What can I see and do in the Spanish town of Astorga?\"")
		os.Exit(1)
	}

	question := strings.Join(os.Args[1:], " ")

	// Check for API key
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		fmt.Println("Error: OPENAI_API_KEY environment variable not set")
		os.Exit(1)
	}

	// Get model name from environment or use default
	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = defaultModel
	}

	// Create LLM client
	llmClient, err := llm.NewLLM(model)
	if err != nil {
		fmt.Printf("Error creating LLM client: %v\n", err)
		os.Exit(1)
	}

	// Create and run research engine
	config := llm.DefaultConfig()
	engine := llm.NewEngine(llmClient, config)

	ctx := context.Background()
	report, err := engine.Research(ctx, question)
	if err != nil {
		fmt.Printf("Error during research: %v\n", err)
		os.Exit(1)
	}

	// Print the final report
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("RESEARCH REPORT")
	fmt.Println(strings.Repeat("=", 80) + "\n")
	fmt.Println(report)
}
