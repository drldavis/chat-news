-- Add external_id column to articles table
ALTER TABLE articles ADD COLUMN external_id VARCHAR(255);

-- Copy existing hn_item_id values to external_id
UPDATE articles SET external_id = hn_item_id::text WHERE hn_item_id IS NOT NULL;

-- Add unique constraint on external_id
ALTER TABLE articles ADD CONSTRAINT articles_external_id_unique UNIQUE (external_id);

-- Create index for better performance
CREATE INDEX idx_articles_external_id ON articles(external_id);