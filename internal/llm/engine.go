package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"hello-llm/Go/ch04/internal/crawler"

	"github.com/tmc/langchaingo/llms"
)

// Engine orchestrates the research pipeline
type Engine struct {
	llm      llms.Model
	scraper  *crawler.Scraper
	searcher *crawler.Searcher
	config   Config
}

// NewEngine creates a new research Engine
func NewEngine(llm llms.Model, config Config) *Engine {
	return &Engine{
		llm:      llm,
		scraper:  crawler.NewScraper(config.MaxTextChars),
		searcher: crawler.NewSearcher(),
		config:   config,
	}
}

// Research performs a complete research on the given question
func (e *Engine) Research(ctx context.Context, question string) (string, error) {
	fmt.Println("Starting research for:", question)

	// Step 1: Select the appropriate assistant
	fmt.Println("\n[Step 1] Selecting research assistant...")
	assistant, err := e.selectAssistant(ctx, question)
	if err != nil {
		return "", fmt.Errorf("selecting assistant: %w", err)
	}
	fmt.Printf("Selected: %s\n", assistant.AssistantType)

	// Step 2: Generate search queries
	fmt.Println("\n[Step 2] Generating search queries...")
	queries, err := e.generateSearchQueries(ctx, assistant)
	if err != nil {
		return "", fmt.Errorf("generating search queries: %w", err)
	}
	fmt.Printf("Generated %d search queries\n", len(queries))

	// Step 3: Execute searches and collect URLs (parallel)
	fmt.Println("\n[Step 3] Executing web searches...")
	searchResults := e.executeSearches(ctx, queries)
	fmt.Printf("Found %d URLs to process\n", len(searchResults))

	// Step 4: Scrape and summarize content (parallel)
	fmt.Println("\n[Step 4] Scraping and summarizing content...")
	summaries := e.scrapeAndSummarize(ctx, searchResults)
	fmt.Printf("Generated %d summaries\n", len(summaries))

	// Step 5: Generate final report
	fmt.Println("\n[Step 5] Generating research report...")
	report, err := e.generateReport(ctx, summaries, question)
	if err != nil {
		return "", fmt.Errorf("generating report: %w", err)
	}

	return report, nil
}

// selectAssistant uses the LLM to select the appropriate research assistant
func (e *Engine) selectAssistant(ctx context.Context, question string) (*AssistantInfo, error) {
	prompt, err := FormatPrompt(AssistantSelectionTemplate, map[string]string{
		"UserQuestion": question,
	})
	if err != nil {
		return nil, err
	}

	response, err := GenerateText(ctx, e.llm, prompt)
	if err != nil {
		return nil, err
	}

	// Parse JSON response
	var assistant AssistantInfo
	if err := parseJSON(response, &assistant); err != nil {
		return nil, fmt.Errorf("parsing assistant response: %w", err)
	}

	// Ensure user question is set
	assistant.UserQuestion = question

	return &assistant, nil
}

// generateSearchQueries generates web search queries based on assistant instructions
func (e *Engine) generateSearchQueries(ctx context.Context, assistant *AssistantInfo) ([]SearchQuery, error) {
	prompt, err := FormatPrompt(WebSearchTemplate, map[string]interface{}{
		"AssistantInstructions": assistant.AssistantInstructions,
		"NumSearchQueries":      e.config.NumSearchQueries,
		"UserQuestion":          assistant.UserQuestion,
	})
	if err != nil {
		return nil, err
	}

	response, err := GenerateText(ctx, e.llm, prompt)
	if err != nil {
		return nil, err
	}

	// Parse JSON array response
	var queries []SearchQuery
	if err := parseJSON(response, &queries); err != nil {
		return nil, fmt.Errorf("parsing search queries: %w", err)
	}

	return queries, nil
}

// executeSearches runs web searches for all queries in parallel
func (e *Engine) executeSearches(ctx context.Context, queries []SearchQuery) []SearchResult {
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		results []SearchResult
	)

	for _, query := range queries {
		wg.Add(1)
		go func(q SearchQuery) {
			defer wg.Done()

			urls, err := e.searcher.Search(q.SearchQuery, e.config.NumResultsPerQuery)
			if err != nil {
				fmt.Printf("Search error for '%s': %v\n", q.SearchQuery, err)
				return
			}

			mu.Lock()
			for _, url := range urls {
				results = append(results, SearchResult{
					ResultURL:    url,
					SearchQuery:  q.SearchQuery,
					UserQuestion: q.UserQuestion,
				})
			}
			mu.Unlock()
		}(query)
	}

	wg.Wait()
	return results
}

// scrapeAndSummarize scrapes URLs and generates summaries in parallel
func (e *Engine) scrapeAndSummarize(ctx context.Context, results []SearchResult) []Summary {
	var (
		mu        sync.Mutex
		wg        sync.WaitGroup
		summaries []Summary
	)

	for _, result := range results {
		wg.Add(1)
		go func(r SearchResult) {
			defer wg.Done()

			// Scrape the URL
			content, err := e.scraper.Scrape(r.ResultURL)
			if err != nil {
				fmt.Printf("Scrape error for '%s': %v\n", r.ResultURL, err)
				return
			}

			if content == "" {
				return
			}

			// Generate summary
			summary, err := e.summarizeContent(ctx, content, r.SearchQuery)
			if err != nil {
				fmt.Printf("Summary error for '%s': %v\n", r.ResultURL, err)
				return
			}

			mu.Lock()
			summaries = append(summaries, Summary{
				Summary:      summary,
				SourceURL:    r.ResultURL,
				UserQuestion: r.UserQuestion,
			})
			mu.Unlock()
		}(result)
	}

	wg.Wait()
	return summaries
}

// summarizeContent generates a summary of the scraped content
func (e *Engine) summarizeContent(ctx context.Context, content, searchQuery string) (string, error) {
	prompt, err := FormatPrompt(SummaryTemplate, map[string]string{
		"SearchResultText": content,
		"SearchQuery":      searchQuery,
	})
	if err != nil {
		return "", err
	}

	return GenerateText(ctx, e.llm, prompt)
}

// generateReport creates the final research report
func (e *Engine) generateReport(ctx context.Context, summaries []Summary, question string) (string, error) {
	// Combine all summaries with source URLs
	var parts []string
	for _, s := range summaries {
		parts = append(parts, fmt.Sprintf("%s\n(Source: %s)", s.Summary, s.SourceURL))
	}
	researchSummary := strings.Join(parts, "\n\n")

	prompt, err := FormatPrompt(ResearchReportTemplate, map[string]string{
		"ResearchSummary": researchSummary,
		"UserQuestion":    question,
	})
	if err != nil {
		return "", err
	}

	return GenerateText(ctx, e.llm, prompt)
}

// parseJSON extracts and parses JSON from LLM response
func parseJSON(response string, v interface{}) error {
	// Try to find JSON in the response
	response = strings.TrimSpace(response)

	// Check if response starts with [ or {
	start := -1
	end := -1

	for i, c := range response {
		if c == '[' || c == '{' {
			start = i
			break
		}
	}

	if start == -1 {
		return fmt.Errorf("no JSON found in response")
	}

	// Find matching end bracket
	depth := 0
	openChar := response[start]
	closeChar := byte('}')
	if openChar == '[' {
		closeChar = ']'
	}

	for i := start; i < len(response); i++ {
		if response[i] == openChar {
			depth++
		} else if response[i] == closeChar {
			depth--
			if depth == 0 {
				end = i + 1
				break
			}
		}
	}

	if end == -1 {
		end = len(response)
	}

	jsonStr := response[start:end]
	return json.Unmarshal([]byte(jsonStr), v)
}
