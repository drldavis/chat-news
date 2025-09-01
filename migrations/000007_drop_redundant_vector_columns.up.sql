-- Drop redundant vector columns from articles table
-- These were replaced by analysis_vector and content_vector in migration 000005

-- Drop indexes first if they exist
DROP INDEX IF EXISTS idx_articles_llm_analysis_embedding;
DROP INDEX IF EXISTS idx_articles_article_embedding;

-- Drop the redundant columns
ALTER TABLE articles DROP COLUMN IF EXISTS llm_analysis_embedding;
ALTER TABLE articles DROP COLUMN IF EXISTS article_embedding;