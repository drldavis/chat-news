-- Add summary field to articles table
ALTER TABLE articles ADD COLUMN summary TEXT;

-- Drop user_article_summaries table and its indexes
DROP INDEX IF EXISTS idx_user_article_summaries_user_id;
DROP INDEX IF EXISTS idx_user_article_summaries_article_id;
DROP TABLE IF EXISTS user_article_summaries;