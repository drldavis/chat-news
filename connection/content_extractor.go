package connection

import (
	"fmt"
	"log/slog"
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

	// Launch headless Chromium browser with anti-detection measures
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
		Args: []string{
			"--no-sandbox",
			"--disable-setuid-sandbox",
			"--disable-dev-shm-usage",
			"--disable-gpu",
			"--disable-blink-features=AutomationControlled",
			"--no-first-run",
			"--disable-web-security",
			"--disable-features=VizDisplayCompositor",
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
	slog.Info("Extracting content from URL", "url", url)

	// Create new page
	page, err := ce.browser.NewPage()
	if err != nil {
		return "", fmt.Errorf("failed to create page: %w", err)
	}
	defer page.Close()

	// Set realistic user agent and other headers to avoid detection
	page.SetExtraHTTPHeaders(map[string]string{
		"User-Agent":      "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Accept":          "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8",
		"Accept-Language": "en-US,en;q=0.9",
		"Accept-Encoding": "gzip, deflate, br",
		"DNT":             "1",
		"Connection":      "keep-alive",
		"Upgrade-Insecure-Requests": "1",
	})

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

	slog.Info("Got HTML content from URL", "url", url, "bytes", len(html))

	// Parse with Readability
	article, err := readability.FromReader(strings.NewReader(html), nil)
	if err != nil {
		return "", fmt.Errorf("failed to parse content with Readability: %w", err)
	}

	// Extract clean text content (strip HTML tags)
	content := extractTextFromHTML(article.Content)
	
	slog.Info("Extracted content from URL", "url", url, "characters", len(content))
	
	// Add debug-level logging for troubleshooting
	sentenceCount := countSentences(content)
	slog.Debug("Content extraction debug info", 
		"url", url,
		"readability_title", article.Title,
		"readability_excerpt", article.Excerpt,
		"raw_content_length", len(content),
		"sentence_count", sentenceCount,
		"meets_sentence_requirement", sentenceCount >= 5,
	)
	
	// Log content preview for debugging (first 200 chars)
	preview := content
	if len(content) > 200 {
		preview = content[:200] + "..."
	}
	slog.Debug("Extracted content preview", "url", url, "preview", preview)

	// Validate content quality (minimum 5 complete sentences and reasonable length)
	if !isValidContent(content) {
		// Determine the specific reason for validation failure
		reason := "insufficient sentences"
		if len(content) > 400000 { // ~100k tokens
			reason = "content too long for OpenAI processing"
		}
		slog.Warn("Content validation failed", "url", url, "reason", reason, "content_length", len(content))
		return "", nil
	}

	slog.Info("Content validation passed", "url", url)
	
	return content, nil
}


// Close shuts down the content extractor and cleans up resources
func (ce *ContentExtractor) Close() error {
	if ce.browser != nil {
		if err := ce.browser.Close(); err != nil {
			slog.Error("Error closing browser", "error", err)
		}
	}
	if ce.pw != nil {
		if err := ce.pw.Stop(); err != nil {
			slog.Error("Error stopping Playwright", "error", err)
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
	
	// Check if content is too long for OpenAI processing (~100k tokens max)
	// Rough estimate: 1 token ≈ 4 characters for English text
	maxChars := 100000 * 4 // ~400k characters
	if len(content) > maxChars {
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