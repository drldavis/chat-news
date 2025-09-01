-- Recreate the redundant vector columns for rollback
-- This allows rolling back the migration if needed

-- Add back the original columns
ALTER TABLE articles ADD COLUMN llm_analysis_embedding VECTOR(1536);
ALTER TABLE articles ADD COLUMN article_embedding VECTOR(1536);

-- Copy data from current columns back to original columns
UPDATE articles SET llm_analysis_embedding = analysis_vector WHERE analysis_vector IS NOT NULL;
UPDATE articles SET article_embedding = content_vector WHERE content_vector IS NOT NULL;