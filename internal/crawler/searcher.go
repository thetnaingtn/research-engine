package crawler

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Searcher handles web searches using DuckDuckGo
type Searcher struct {
	client *http.Client
}

// NewSearcher creates a new Searcher instance
func NewSearcher() *Searcher {
	return &Searcher{
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

// Search performs a DuckDuckGo search and returns result URLs
func (s *Searcher) Search(query string, numResults int) ([]string, error) {
	// URL encode the query
	encodedQuery := url.QueryEscape(query)

	// Use DuckDuckGo HTML search
	searchURL := fmt.Sprintf("https://html.duckduckgo.com/html/?q=%s", encodedQuery)

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Set headers to mimic browser
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/96.0.4664.110 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching search results: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("parsing HTML: %w", err)
	}

	var urls []string

	// DuckDuckGo HTML results are in <a class="result__a"> elements
	doc.Find("a.result__a").Each(func(i int, sel *goquery.Selection) {
		if len(urls) >= numResults {
			return
		}

		href, exists := sel.Attr("href")
		if !exists {
			return
		}

		// DuckDuckGo wraps URLs - extract the actual URL
		actualURL := extractURL(href)
		if actualURL != "" && !strings.Contains(actualURL, "duckduckgo.com") {
			urls = append(urls, actualURL)
		}
	})

	if len(urls) == 0 {
		return nil, fmt.Errorf("no search results found for query: %s", query)
	}

	return urls, nil
}

// extractURL extracts the actual URL from DuckDuckGo's redirect URL
func extractURL(href string) string {
	// DuckDuckGo URLs may be in format: //duckduckgo.com/l/?uddg=<encoded_url>&...
	// or they may be direct URLs

	if strings.HasPrefix(href, "//duckduckgo.com/l/?") {
		// Parse the redirect URL
		parsed, err := url.Parse("https:" + href)
		if err != nil {
			return ""
		}
		uddg := parsed.Query().Get("uddg")
		if uddg != "" {
			decoded, err := url.QueryUnescape(uddg)
			if err != nil {
				return uddg
			}
			return decoded
		}
	}

	// Check if it's already a valid URL
	if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
		return href
	}

	return ""
}
