package types

import (
	"time"
)

// Article represents a news article in the system
type Article struct {
	ID               string    `json:"id" db:"id"`
	ExternalID       string    `json:"external_id" db:"external_id"`
	Title            string    `json:"title" db:"title"`
	URL              string    `json:"url" db:"url"`
	Content          string    `json:"content" db:"content"`
	Summary          string    `json:"summary" db:"summary"`
	Analysis         string    `json:"analysis" db:"analysis"`
	Score            int       `json:"score" db:"score"`
	Author           string    `json:"author" db:"author"`
	PublishedAt      time.Time `json:"published_at" db:"published_at"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
	ContentVector    []float64 `json:"-" db:"content_vector"`
	AnalysisVector   []float64 `json:"-" db:"analysis_vector"`
}

// CreateArticleRequest represents a request to create or update an article
type CreateArticleRequest struct {
	ExternalID      string    `json:"external_id"`
	Title           string    `json:"title"`
	URL             string    `json:"url"`
	Content         string    `json:"content"`
	Summary         string    `json:"summary"`
	Analysis        string    `json:"analysis"`
	Score           int       `json:"score"`
	Author          string    `json:"author"`
	PublishedAt     time.Time `json:"published_at"`
	ContentVector   []float64 `json:"content_vector"`
	AnalysisVector  []float64 `json:"analysis_vector"`
}

// FeedResponse represents the response for the user feed
type FeedResponse struct {
	Articles []Article `json:"articles"`
	Total    int       `json:"total"`
	Offset   int       `json:"offset"`
	Limit    int       `json:"limit"`
	HasMore  bool      `json:"has_more"`
}

// IngestResponse represents the response from the ingest endpoint
type IngestResponse struct {
	ProcessedArticles int      `json:"processed_articles"`
	NewArticles      int      `json:"new_articles"`
	UpdatedArticles  int      `json:"updated_articles"`
	SkippedArticles  int      `json:"skipped_articles"`
	Errors           []string `json:"errors,omitempty"`
}