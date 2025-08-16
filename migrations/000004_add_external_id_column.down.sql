-- Remove external_id column and its constraints/indexes
DROP INDEX IF EXISTS idx_articles_external_id;
ALTER TABLE articles DROP CONSTRAINT IF EXISTS articles_external_id_unique;
ALTER TABLE articles DROP COLUMN IF EXISTS external_id;