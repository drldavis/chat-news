package connection

import (
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/go-shiori/go-readability"
	"github.com/playwright-community/playwright-go"
)

// ContentExtractor handles web content extraction using Playwright + Readability
type ContentExtractor struct {
	pw      *playwright.Playwright
	browser playwright.Browser
}

// NewContentExtractor creates a new content extractor with Playwright browser
func NewContentExtractor() (*ContentExtractor, error) {
	// Initialize Playwright
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to start Playwright: %w", err)
	}

	// Launch headless Chromium browser
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
		Args: []string{
			"--no-sandbox",
			"--disable-setuid-sandbox",
			"--disable-dev-shm-usage",
			"--disable-gpu",
		},
	})
	if err != nil {
		pw.Stop()
		return nil, fmt.Errorf("failed to launch browser: %w", err)
	}

	return &ContentExtractor{
		pw:      pw,
		browser: browser,
	}, nil
}

// ExtractArticleContent extracts clean article content from a URL
func (ce *ContentExtractor) ExtractArticleContent(url string) (string, error) {
	log.Printf("Extracting content from URL: %s", url)

	// Create new page
	page, err := ce.browser.NewPage()
	if err != nil {
		return "", fmt.Errorf("failed to create page: %w", err)
	}
	defer page.Close()

	// Set timeout for navigation
	page.SetDefaultTimeout(30000) // 30 seconds

	// Navigate to URL
	_, err = page.Goto(url, playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
		Timeout:   playwright.Float(30000),
	})
	if err != nil {
		return "", fmt.Errorf("failed to navigate to %s: %w", url, err)
	}

	// Get rendered HTML content
	html, err := page.Content()
	if err != nil {
		return "", fmt.Errorf("failed to get page content: %w", err)
	}

	log.Printf("Got HTML content (%d bytes) from %s", len(html), url)

	// Parse with Readability
	article, err := readability.FromReader(strings.NewReader(html), nil)
	if err != nil {
		return "", fmt.Errorf("failed to parse content with Readability: %w", err)
	}

	// Extract clean text content (strip HTML tags)
	content := extractTextFromHTML(article.Content)
	
	log.Printf("Extracted content (%d characters) from %s", len(content), url)

	// Validate content quality (minimum 5 complete sentences)
	if !isValidContent(content) {
		log.Printf("Content validation failed for %s: insufficient content quality, storing empty content", url)
		return "", nil
	}

	log.Printf("Content validation passed for %s", url)
	
	return content, nil
}

// Close shuts down the content extractor and cleans up resources
func (ce *ContentExtractor) Close() error {
	if ce.browser != nil {
		if err := ce.browser.Close(); err != nil {
			log.Printf("Error closing browser: %v", err)
		}
	}
	if ce.pw != nil {
		if err := ce.pw.Stop(); err != nil {
			log.Printf("Error stopping Playwright: %v", err)
		}
	}
	return nil
}

// extractTextFromHTML strips HTML tags and extracts clean text
func extractTextFromHTML(htmlContent string) string {
	// Remove HTML tags
	re := regexp.MustCompile(`<[^>]*>`)
	text := re.ReplaceAllString(htmlContent, " ")
	
	// Clean up whitespace
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)
	
	return text
}

// isValidContent validates that content meets quality requirements
func isValidContent(content string) bool {
	if len(content) == 0 {
		return false
	}
	
	// Count sentences ending with ., !, or ?
	sentenceCount := countSentences(content)
	
	// Require at least 5 complete sentences
	return sentenceCount >= 5
}

// countSentences counts sentences ending with ., !, or ?
func countSentences(text string) int {
	count := 0
	for _, char := range text {
		if char == '.' || char == '!' || char == '?' {
			count++
		}
	}
	return count
}