CREATE TABLE IF NOT EXISTS article_stats (
    id integer PRIMARY KEY,
    total integer NOT NULL DEFAULT 0,
    p95_score double precision NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT NOW()
);

INSERT INTO article_stats (id, total, p95_score)
VALUES (1, 0, 0)
ON CONFLICT (id) DO NOTHING;
