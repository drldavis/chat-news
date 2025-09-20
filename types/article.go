package types

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Vector represents a PostgreSQL vector that can be scanned from the database
type Vector []float64

// Scan implements the sql.Scanner interface for Vector
func (v *Vector) Scan(value interface{}) error {
	if value == nil {
		*v = nil
		return nil
	}

	switch s := value.(type) {
	case string:
		// Parse string format like "[1.0,2.0,3.0]"
		return v.parseVectorString(s)
	case []byte:
		// Parse byte array format
		return v.parseVectorString(string(s))
	default:
		return fmt.Errorf("cannot scan %T into Vector", value)
	}
}

// String returns the pgvector string representation of the vector
func (v Vector) String() string {
	if v == nil {
		return "[]"
	}

	strs := make([]string, len(v))
	for i, val := range v {
		strs[i] = strconv.FormatFloat(val, 'f', -1, 64)
	}
	return "[" + strings.Join(strs, ",") + "]"
}

// Value implements the driver.Valuer interface for Vector
func (v Vector) Value() (driver.Value, error) {
	return v.String(), nil
}

// parseVectorString parses a string like "[1.0,2.0,3.0]" into a Vector
func (v *Vector) parseVectorString(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		*v = nil
		return nil
	}

	// Remove brackets
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		s = s[1 : len(s)-1]
	}

	if s == "" {
		*v = []float64{}
		return nil
	}

	parts := strings.Split(s, ",")
	result := make([]float64, len(parts))

	for i, part := range parts {
		val, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return fmt.Errorf("invalid float value in vector: %s", part)
		}
		result[i] = val
	}

	*v = result
	return nil
}

// Article represents a news article in the system
type Article struct {
	ID                string    `json:"id" db:"id"`
	ExternalID        string    `json:"external_id" db:"external_id"`
	Title             string    `json:"title" db:"title"`
	URL               string    `json:"url" db:"url"`
	Content           string    `json:"content" db:"content"`
	Summary           string    `json:"summary" db:"summary"`
	Analysis          string    `json:"analysis" db:"analysis"`
	Score             int       `json:"score" db:"score"`
	Author            string    `json:"author" db:"author"`
	PublishedAt       time.Time `json:"published_at" db:"published_at"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
	UpdatedAt         time.Time `json:"updated_at" db:"updated_at"`
	ContentVector     Vector    `json:"-" db:"content_vector"`
	AnalysisVector    Vector    `json:"-" db:"analysis_vector"`
	PersonalizedScore float64   `json:"personalized_score,omitempty" db:"personalized_score"`
}

// CreateArticleRequest represents a request to create or update an article
type CreateArticleRequest struct {
	ExternalID     string    `json:"external_id"`
	Title          string    `json:"title"`
	URL            string    `json:"url"`
	Content        string    `json:"content"`
	Summary        string    `json:"summary"`
	Analysis       string    `json:"analysis"`
	Score          int       `json:"score"`
	Author         string    `json:"author"`
	PublishedAt    time.Time `json:"published_at"`
	ContentVector  Vector    `json:"content_vector"`
	AnalysisVector Vector    `json:"analysis_vector"`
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
	NewArticles       int      `json:"new_articles"`
	UpdatedArticles   int      `json:"updated_articles"`
	SkippedArticles   int      `json:"skipped_articles"`
	Errors            []string `json:"errors,omitempty"`
}
