-- Add conversation_id column to chat_messages table for OpenAI conversation containers
ALTER TABLE chat_messages ADD COLUMN conversation_id VARCHAR(255);

-- Create index for efficient conversation lookups by user and article
CREATE INDEX idx_chat_messages_user_article ON chat_messages(user_id, article_id);