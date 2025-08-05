-- Drop tables in reverse order to respect foreign key constraints
DROP TABLE IF EXISTS chat_messages;
DROP TABLE IF EXISTS user_article_summaries;
DROP TABLE IF EXISTS topics;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS articles;

-- Drop extensions (optional, as they might be used by other databases)
-- DROP EXTENSION IF EXISTS vector;
-- DROP EXTENSION IF EXISTS "uuid-ossp";