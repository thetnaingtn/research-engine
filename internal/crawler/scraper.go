package crawler

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// Scraper handles web page scraping
type Scraper struct {
	client   *http.Client
	maxChars int
}

// NewScraper creates a new Scraper instance
func NewScraper(maxChars int) *Scraper {
	return &Scraper{
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
		maxChars: maxChars,
	}
}

// Scrape fetches a URL and extracts text content
func (s *Scraper) Scrape(url string) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("creating request: %w", err)
	}

	// Set headers similar to Python version
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/96.0.4664.110 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Referer", "https://www.google.com/")
	req.Header.Set("DNT", "1")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("fetching URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", fmt.Errorf("parsing HTML: %w", err)
	}

	// Remove script and style elements
	doc.Find("script, style, nav, footer, header").Remove()

	// Extract text from body
	text := doc.Find("body").Text()

	// Clean up whitespace (similar to Python's get_text with separator)
	text = cleanText(text)

	// Truncate if too long
	if len(text) > s.maxChars {
		text = text[:s.maxChars]
	}

	return text, nil
}

// cleanText normalizes whitespace in text
func cleanText(text string) string {
	// Replace multiple whitespace with single space
	fields := strings.Fields(text)
	return strings.Join(fields, " ")
}
