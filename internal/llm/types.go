package llm

// Config holds configuration for the research engine
type Config struct {
	NumSearchQueries   int
	NumResultsPerQuery int
	MaxTextChars       int
}

// DefaultConfig returns the default configuration
func DefaultConfig() Config {
	return Config{
		NumSearchQueries:   2,
		NumResultsPerQuery: 3,
		MaxTextChars:       10000,
	}
}

// AssistantInfo represents the selected research assistant
type AssistantInfo struct {
	AssistantType         string `json:"assistant_type"`
	AssistantInstructions string `json:"assistant_instructions"`
	UserQuestion          string `json:"user_question"`
}

// SearchQuery represents a web search query with context
type SearchQuery struct {
	SearchQuery  string `json:"search_query"`
	UserQuestion string `json:"user_question"`
}

// SearchResult represents a URL retrieved from search
type SearchResult struct {
	ResultURL    string
	SearchQuery  string
	UserQuestion string
}

// Summary represents summarized content from a URL
type Summary struct {
	Summary      string
	SourceURL    string
	UserQuestion string
}
