-- Add subscription metadata columns to users
ALTER TABLE users
    ADD COLUMN plan_tier TEXT NOT NULL DEFAULT 'free',
    ADD COLUMN plan_status TEXT NOT NULL DEFAULT 'active',
    ADD COLUMN stripe_customer_id TEXT,
    ADD COLUMN stripe_subscription_id TEXT,
    ADD COLUMN plan_renews_at TIMESTAMP,
    ADD COLUMN current_period_start TIMESTAMP,
    ADD COLUMN current_period_end TIMESTAMP;

ALTER TABLE users
    ADD CONSTRAINT chk_users_plan_status
    CHECK (plan_status IN ('free', 'trialing', 'active', 'past_due', 'canceled'));

ALTER TABLE users
    ADD CONSTRAINT chk_users_plan_tier
    CHECK (plan_tier IN ('free', 'pro', 'team'));

CREATE INDEX idx_users_stripe_customer_id ON users(stripe_customer_id);
CREATE INDEX idx_users_stripe_subscription_id ON users(stripe_subscription_id);

-- Track per-user daily usage
CREATE TABLE user_daily_usage (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    usage_date DATE NOT NULL,
    chat_requests INT NOT NULL DEFAULT 0,
    articles_started INT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, usage_date)
);

-- Backfill legacy records
UPDATE users
SET
    plan_tier = 'free',
    plan_status = 'active',
    stripe_customer_id = NULL,
    stripe_subscription_id = NULL,
    plan_renews_at = NULL,
    current_period_start = NULL,
    current_period_end = NULL;

INSERT INTO user_daily_usage (user_id, usage_date, chat_requests, articles_started)
SELECT id, (timezone('UTC', now()))::date, 0, 0
FROM users
ON CONFLICT (user_id, usage_date) DO NOTHING;
