-- Remove index and conversation_id column from chat_messages table
DROP INDEX IF EXISTS idx_chat_messages_user_article;
ALTER TABLE chat_messages DROP COLUMN conversation_id;