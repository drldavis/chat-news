-- Add missing columns that the struct expects
ALTER TABLE articles ADD COLUMN analysis TEXT;
ALTER TABLE articles ADD COLUMN score INT;
ALTER TABLE articles ADD COLUMN published_at TIMESTAMP;
ALTER TABLE articles ADD COLUMN content_vector VECTOR(1536);
ALTER TABLE articles ADD COLUMN analysis_vector VECTOR(1536);

-- Copy existing data to new columns
UPDATE articles SET score = points WHERE points IS NOT NULL;
UPDATE articles SET published_at = posted_date WHERE posted_date IS NOT NULL;
UPDATE articles SET content_vector = article_embedding WHERE article_embedding IS NOT NULL;
UPDATE articles SET analysis_vector = llm_analysis_embedding WHERE llm_analysis_embedding IS NOT NULL;

-- Add indexes for the new columns
CREATE INDEX idx_articles_score ON articles(score);
CREATE INDEX idx_articles_published_at ON articles(published_at);
CREATE INDEX idx_articles_content_vector ON articles USING ivfflat (content_vector vector_cosine_ops) WITH (lists = 100);
CREATE INDEX idx_articles_analysis_vector ON articles USING ivfflat (analysis_vector vector_cosine_ops) WITH (lists = 100);