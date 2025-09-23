-- Create topic_metadata table to track topic version and sync status
CREATE TABLE IF NOT EXISTS topic_metadata (
    key VARCHAR(50) PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Insert initial version tracking (will be updated by application)
INSERT INTO topic_metadata (key, value) VALUES
    ('version', '0.0')
ON CONFLICT (key) DO NOTHING;