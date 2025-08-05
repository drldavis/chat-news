-- Drop vector similarity indexes
DROP INDEX IF EXISTS idx_topics_embedding;
DROP INDEX IF EXISTS idx_users_preferences_vector;
DROP INDEX IF EXISTS idx_articles_llm_analysis_embedding;
DROP INDEX IF EXISTS idx_articles_article_embedding;