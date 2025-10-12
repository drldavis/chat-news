DROP TABLE IF EXISTS user_daily_usage;

DROP INDEX IF EXISTS idx_users_stripe_customer_id;
DROP INDEX IF EXISTS idx_users_stripe_subscription_id;

ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_plan_status;
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_plan_tier;

ALTER TABLE users
    DROP COLUMN IF EXISTS plan_tier,
    DROP COLUMN IF EXISTS plan_status,
    DROP COLUMN IF EXISTS stripe_customer_id,
    DROP COLUMN IF EXISTS stripe_subscription_id,
    DROP COLUMN IF EXISTS plan_renews_at,
    DROP COLUMN IF EXISTS current_period_start,
    DROP COLUMN IF EXISTS current_period_end;
