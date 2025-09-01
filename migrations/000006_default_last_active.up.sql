-- set default last_active to now()
UPDATE users SET last_active = NOW() WHERE last_active IS NULL;

-- set last_active to default now()
ALTER TABLE users ALTER COLUMN last_active SET DEFAULT NOW();
