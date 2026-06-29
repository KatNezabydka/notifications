-- Seed data: 1,000,001 users and 10,300,000 notifications.
-- The bulk notifications are skewed across the 1,000,000 generated users so
-- per-user counts vary widely (low user ids own far more rows than high ones).
-- The fixed "kate" account gets an exact, even split across the three statuses.
--
-- Re-running TRUNCATEs and reloads, so the seed is idempotent.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

TRUNCATE notifications, users RESTART IDENTITY CASCADE;

-- 1,000,000 users; every seeded account has the password "password". The hash
-- is computed once and reused — bcrypt-hashing a million rows individually would
-- take hours.
INSERT INTO users (username, password)
SELECT 'user' || g, h.pw
FROM (SELECT crypt('password', gen_salt('bf')) AS pw) AS h
CROSS JOIN generate_series(1, 1000000) AS g;

-- 10,000,000 notifications. power(random(), 2) biases toward 0, so user_id
-- lands on lower ids much more often, giving a long-tailed distribution.
INSERT INTO notifications (text, status, user_id, timestamp)
SELECT
    'Notification #' || g,
    (ARRAY['unread', 'read', 'archived'])[1 + floor(random() * 3)::int],
    1 + floor(1000000 * power(random(), 2))::int,
    now() - (random() * interval '365 days')
FROM generate_series(1, 10000000) AS g;

-- Constant user "kate" (password "testpassword") with a fixed mix of
-- 100,000 unread + 100,000 read + 100,000 archived notifications. The
-- data-modifying CTE captures her generated id without a hardcoded value.
WITH kate AS (
    INSERT INTO users (username, password)
    VALUES ('kate', crypt('testpassword', gen_salt('bf')))
    RETURNING id
)
INSERT INTO notifications (text, status, user_id, timestamp)
SELECT
    'Kate ' || s || ' #' || g,
    s,
    kate.id,
    now() - (random() * interval '365 days')
FROM kate
CROSS JOIN unnest(ARRAY['unread', 'read', 'archived']) AS s
CROSS JOIN generate_series(1, 100000) AS g;
