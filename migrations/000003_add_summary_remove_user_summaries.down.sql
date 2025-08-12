-- Recreate user_article_summaries table
CREATE TABLE user_article_summaries (
    user_id UUID REFERENCES users(id),
    article_id UUID REFERENCES articles(id),
    summary TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (user_id, article_id)
);

-- Recreate indexes for user_article_summaries
CREATE INDEX idx_user_article_summaries_user_id ON user_article_summaries(user_id);
CREATE INDEX idx_user_article_summaries_article_id ON user_article_summaries(article_id);

-- Remove summary field from articles table
ALTER TABLE articles DROP COLUMN IF EXISTS summary;