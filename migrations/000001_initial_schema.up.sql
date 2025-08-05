-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Enable uuid extension for UUID generation
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Create articles table
CREATE TABLE articles (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    title VARCHAR(500) NOT NULL,
    url TEXT NOT NULL UNIQUE,
    content TEXT,
    hn_item_id INT UNIQUE,
    author VARCHAR(255),
    rank INT,
    posted_date TIMESTAMP,
    updated_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT NOW(),
    num_comments INT,
    points INT,
    llm_analysis_embedding VECTOR(1536),
    article_embedding VECTOR(1536)
);

-- Create users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    firebase_user_id VARCHAR(255) UNIQUE,
    email VARCHAR(255),
    daily_token_usage INT DEFAULT 0,
    preferences_vector VECTOR(1536),
    created_at TIMESTAMP DEFAULT NOW(),
    last_active TIMESTAMP,
    onboarding_completed BOOLEAN DEFAULT FALSE
);

-- Create user_article_summaries table
CREATE TABLE user_article_summaries (
    user_id UUID REFERENCES users(id),
    article_id UUID REFERENCES articles(id),
    summary TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (user_id, article_id)
);

-- Create chat_messages table
CREATE TABLE chat_messages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID REFERENCES users(id),
    article_id UUID REFERENCES articles(id),
    role VARCHAR(20) NOT NULL CHECK (role IN ('user', 'assistant')),
    content TEXT,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Create topics table
CREATE TABLE topics (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(100),
    description TEXT,
    embedding VECTOR(1536)
);

-- Create indexes for better performance
CREATE INDEX idx_articles_hn_item_id ON articles(hn_item_id);
CREATE INDEX idx_articles_posted_date ON articles(posted_date);
CREATE INDEX idx_articles_created_at ON articles(created_at);

CREATE INDEX idx_users_firebase_user_id ON users(firebase_user_id);
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_last_active ON users(last_active);

CREATE INDEX idx_user_article_summaries_user_id ON user_article_summaries(user_id);
CREATE INDEX idx_user_article_summaries_article_id ON user_article_summaries(article_id);

CREATE INDEX idx_chat_messages_user_id ON chat_messages(user_id);
CREATE INDEX idx_chat_messages_article_id ON chat_messages(article_id);
CREATE INDEX idx_chat_messages_created_at ON chat_messages(created_at);

CREATE INDEX idx_topics_name ON topics(name);