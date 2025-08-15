-- Remove the columns and indexes added to align with structs
DROP INDEX IF EXISTS idx_articles_analysis_vector;
DROP INDEX IF EXISTS idx_articles_content_vector;
DROP INDEX IF EXISTS idx_articles_published_at;
DROP INDEX IF EXISTS idx_articles_score;

ALTER TABLE articles DROP COLUMN IF EXISTS analysis_vector;
ALTER TABLE articles DROP COLUMN IF EXISTS content_vector;
ALTER TABLE articles DROP COLUMN IF EXISTS published_at;
ALTER TABLE articles DROP COLUMN IF EXISTS score;
ALTER TABLE articles DROP COLUMN IF EXISTS analysis;