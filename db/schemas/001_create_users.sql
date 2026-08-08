-- +migrate Up

CREATE TYPE user_status AS ENUM ('unverified', 'active', 'pending_deletion', 'deleted');

CREATE TABLE users (
                       user_id                     UUID        PRIMARY KEY,
                       email                       TEXT        NOT NULL UNIQUE,
                       email_verified              BOOLEAN     NOT NULL DEFAULT FALSE,
                       password_hash               TEXT,
                       display_name                TEXT        NOT NULL,
                       status                      user_status NOT NULL DEFAULT 'unverified',
                       failed_login_attempts       INTEGER     NOT NULL DEFAULT 0,
                       locked_until                TIMESTAMPTZ,
                       agreed_to_terms_at          TIMESTAMPTZ NOT NULL,
                       agreed_to_privacy_policy_at TIMESTAMPTZ NOT NULL,
                       deletion_scheduled_at       TIMESTAMPTZ,
                       deletion_reason             TEXT,
                       deleted_at                  TIMESTAMPTZ,
                       created_at                  TIMESTAMPTZ NOT NULL,
                       updated_at                  TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_users_email               ON users (email);
CREATE INDEX idx_users_status              ON users (status);
CREATE INDEX idx_users_deletion_scheduled  ON users (deletion_scheduled_at)
    WHERE deletion_scheduled_at IS NOT NULL;

-- +migrate Down

DROP TABLE IF EXISTS users;
DROP TYPE  IF EXISTS user_status;