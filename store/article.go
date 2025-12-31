package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/drldavis/chat-news/types"
	"github.com/jmoiron/sqlx"
)

type ArticleStore struct {
	db *sqlx.DB
}

func NewArticleStore(db *sqlx.DB) *ArticleStore {
	return &ArticleStore{db: db}
}

type articleStats struct {
	total    int
	p95Score float64
}

func (s *ArticleStore) getArticleStats() (articleStats, error) {
	var row struct {
		Total    int     `db:"total"`
		P95Score float64 `db:"p95_score"`
	}

	query := `
		SELECT total, p95_score
		FROM article_stats
		WHERE id = 1
	`

	if err := s.db.Get(&row, query); err != nil {
		if err == sql.ErrNoRows {
			return s.RefreshArticleStats()
		}
		return articleStats{}, fmt.Errorf("failed to load article stats: %w", err)
	}

	stats := articleStats{
		total:    row.Total,
		p95Score: row.P95Score,
	}

	return stats, nil
}

// RefreshArticleStats recomputes and persists feed ranking stats.
func (s *ArticleStore) RefreshArticleStats() (articleStats, error) {
	statsQuery := `
		SELECT
			COUNT(*) AS total,
			PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY score) AS p95_score
		FROM articles
	`

	var row struct {
		Total    int             `db:"total"`
		P95Score sql.NullFloat64 `db:"p95_score"`
	}

	if err := s.db.Get(&row, statsQuery); err != nil {
		return articleStats{}, fmt.Errorf("failed to compute article stats: %w", err)
	}

	stats := articleStats{
		total: row.Total,
	}
	if row.P95Score.Valid {
		stats.p95Score = row.P95Score.Float64
	}

	upsertQuery := `
		INSERT INTO article_stats (id, total, p95_score, updated_at)
		VALUES (1, $1, $2, NOW())
		ON CONFLICT (id) DO UPDATE
		SET total = EXCLUDED.total,
		    p95_score = EXCLUDED.p95_score,
		    updated_at = EXCLUDED.updated_at
	`

	if _, err := s.db.Exec(upsertQuery, stats.total, stats.p95Score); err != nil {
		return articleStats{}, fmt.Errorf("failed to persist article stats: %w", err)
	}

	return stats, nil
}

// GetByID gets an article by its internal ID
func (s *ArticleStore) GetByID(id string) (*types.Article, error) {
	var article types.Article
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author, 
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles 
		WHERE id = $1
	`

	err := s.db.Get(&article, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("article not found")
		}
		return nil, fmt.Errorf("failed to get article by id %s: %w", id, err)
	}

	return &article, nil
}

// GetByExternalID gets an article by its external ID (e.g., HackerNews ID)
func (s *ArticleStore) GetByExternalID(externalID string) (*types.Article, error) {
	var article types.Article
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author, 
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles 
		WHERE external_id = $1
	`

	err := s.db.Get(&article, query, externalID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Article not found
		}
		return nil, fmt.Errorf("failed to get article by external_id %s: %w", externalID, err)
	}

	return &article, nil
}

// Create inserts a new article
func (s *ArticleStore) Create(req types.CreateArticleRequest) (*types.Article, error) {
	query := `
		INSERT INTO articles (external_id, title, url, content, summary, analysis, score, author, 
		                     published_at, content_vector, analysis_vector, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`

	var article types.Article
	err := s.db.QueryRow(query,
		req.ExternalID,
		req.Title,
		req.URL,
		req.Content,
		req.Summary,
		req.Analysis,
		req.Score,
		req.Author,
		req.PublishedAt,
		req.ContentVector.String(),
		req.AnalysisVector.String(),
	).Scan(&article.ID, &article.CreatedAt, &article.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create article: %w", err)
	}

	// Copy the request data to the returned article
	article.ExternalID = req.ExternalID
	article.Title = req.Title
	article.URL = req.URL
	article.Content = req.Content
	article.Summary = req.Summary
	article.Analysis = req.Analysis
	article.Score = req.Score
	article.Author = req.Author
	article.PublishedAt = req.PublishedAt
	article.ContentVector = req.ContentVector
	article.AnalysisVector = req.AnalysisVector

	return &article, nil
}

// Update updates an existing article
func (s *ArticleStore) Update(id string, req types.CreateArticleRequest) (*types.Article, error) {
	query := `
		UPDATE articles 
		SET title = $2, url = $3, content = $4, summary = $5, analysis = $6, 
		    score = $7, author = $8, published_at = $9, content_vector = $10, 
		    analysis_vector = $11, updated_at = NOW()
		WHERE id = $1
		RETURNING id, external_id, title, url, content, summary, analysis, score, author, 
		          published_at, created_at, updated_at, content_vector, analysis_vector
	`

	var article types.Article
	err := s.db.Get(&article, query,
		id,
		req.Title,
		req.URL,
		req.Content,
		req.Summary,
		req.Analysis,
		req.Score,
		req.Author,
		req.PublishedAt,
		req.ContentVector.String(),
		req.AnalysisVector.String(),
	)

	if err != nil {
		return nil, fmt.Errorf("failed to update article %s: %w", id, err)
	}

	return &article, nil
}

// GetSimilarArticles finds articles similar to the given vector
func (s *ArticleStore) GetSimilarArticles(userVector types.Vector, limit, offset int) ([]types.Article, int, error) {
	stats, err := s.getArticleStats()
	if err != nil {
		return nil, 0, err
	}

	// Get similar articles using normalized composite ranking dampened by freshness
	query := `
		WITH article_scores AS (
			SELECT
				a.id,
				a.external_id,
				a.title,
				a.url,
				a.content,
				a.summary,
				a.analysis,
				a.score,
				a.author,
				a.published_at,
				a.created_at,
				a.updated_at,
				a.content_vector,
				a.analysis_vector,
				LEAST((2.0 - (a.content_vector <=> $1::vector)) / 2.0, 1.0) AS content_sim,
				LEAST((2.0 - (a.analysis_vector <=> $1::vector)) / 2.0, 1.0) AS analysis_sim,
				COALESCE(a.score / NULLIF($2, 0), 0) AS quality_raw,
				EXP(-EXTRACT(EPOCH FROM (NOW() - a.published_at)) / 3600 / 48) AS freshness_raw
			FROM articles a
		)
		SELECT
			id, external_id, title, url, content, summary, analysis, score, author,
			published_at, created_at, updated_at, content_vector, analysis_vector,
			(
				(0.45 * content_sim) +
				(0.35 * analysis_sim) +
				(0.20 * LEAST(quality_raw, 1.0))
			) * freshness_raw AS personalized_score
		FROM article_scores
		ORDER BY personalized_score DESC
		LIMIT $3 OFFSET $4
	`

	var articles []types.Article
	err = s.db.Select(&articles, query, userVector.String(), stats.p95Score, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get similar articles: %w", err)
	}

	return articles, stats.total, nil
}

// GetRecentArticles gets the most recently published articles
func (s *ArticleStore) GetRecentArticles(limit, offset int) ([]types.Article, int, error) {
	// First get the total count
	countQuery := `SELECT COUNT(*) FROM articles`
	var total int
	if err := s.db.Get(&total, countQuery); err != nil {
		return nil, 0, fmt.Errorf("failed to count articles: %w", err)
	}

	// Get recent articles
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author, 
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles 
		ORDER BY published_at DESC, score DESC
		LIMIT $1 OFFSET $2
	`

	var articles []types.Article
	err := s.db.Select(&articles, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get recent articles: %w", err)
	}

	return articles, total, nil
}

// GetTopDailyArticles gets articles from the last 24 hours ordered by score
func (s *ArticleStore) GetTopDailyArticles(limit, offset int) ([]types.Article, int, error) {
	// 24 hours ago
	dayAgo := time.Now().Add(-24 * time.Hour)

	// First get the total count of articles from last 24h
	countQuery := `SELECT COUNT(*) FROM articles WHERE published_at >= $1`
	var total int
	if err := s.db.Get(&total, countQuery, dayAgo); err != nil {
		return nil, 0, fmt.Errorf("failed to count daily articles: %w", err)
	}

	// If no articles from last 24h, fall back to recent articles
	if total == 0 {
		return s.GetRecentArticles(limit, offset)
	}

	// Get top articles from last 24h
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author, 
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles 
		WHERE published_at >= $1
		ORDER BY score DESC, published_at DESC
		LIMIT $2 OFFSET $3
	`

	var articles []types.Article
	err := s.db.Select(&articles, query, dayAgo, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get top daily articles: %w", err)
	}

	return articles, total, nil
}

// GetTopStoriesWithTimeDecay gets articles ranked by HN score with time decay
// Uses formula: score × e^(-age_in_hours / 24)
func (s *ArticleStore) GetTopStoriesWithTimeDecay(limit, offset int) ([]types.Article, int, error) {
	// First get the total count
	countQuery := `SELECT COUNT(*) FROM articles`
	var total int
	if err := s.db.Get(&total, countQuery); err != nil {
		return nil, 0, fmt.Errorf("failed to count articles: %w", err)
	}

	// Get articles with time decay ranking
	// PostgreSQL: EXTRACT(EPOCH FROM (NOW() - published_at)) / 3600 gets age in hours
	// EXP(-age_in_hours / 24) applies exponential decay with 24-hour half-life
	query := `
		SELECT id, external_id, title, url, content, summary, analysis, score, author,
		       published_at, created_at, updated_at, content_vector, analysis_vector
		FROM articles
		ORDER BY (
			score * EXP(
				-EXTRACT(EPOCH FROM (NOW() - published_at)) / 3600 / 48
			)
		) DESC,
		published_at DESC
		LIMIT $1 OFFSET $2
	`

	var articles []types.Article
	err := s.db.Select(&articles, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get top stories with time decay: %w", err)
	}

	return articles, total, nil
}

// DeleteOldArticles removes articles older than the specified duration
func (s *ArticleStore) DeleteOldArticles(olderThan time.Duration) (int, error) {
	cutoff := time.Now().Add(-olderThan)

	query := `DELETE FROM articles WHERE published_at < $1`
	result, err := s.db.Exec(query, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed to delete old articles: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}

	return int(rowsAffected), nil
}
