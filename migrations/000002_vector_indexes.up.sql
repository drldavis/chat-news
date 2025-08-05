-- Create vector similarity indexes for efficient nearest neighbor search
-- These use the ivfflat algorithm with cosine distance for 1536-dimensional vectors

CREATE INDEX idx_articles_article_embedding ON articles 
USING ivfflat (article_embedding vector_cosine_ops) 
WITH (lists = 100);

CREATE INDEX idx_articles_llm_analysis_embedding ON articles 
USING ivfflat (llm_analysis_embedding vector_cosine_ops) 
WITH (lists = 100);

CREATE INDEX idx_users_preferences_vector ON users 
USING ivfflat (preferences_vector vector_cosine_ops) 
WITH (lists = 100);

CREATE INDEX idx_topics_embedding ON topics 
USING ivfflat (embedding vector_cosine_ops) 
WITH (lists = 100);