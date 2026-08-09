CREATE TYPE account_status AS ENUM ('unverified', 'active', 'pending_deletion', 'deleted');

CREATE TABLE accounts (
                       account_id                     UUID        PRIMARY KEY,
                       email                       TEXT        NOT NULL UNIQUE,
                       email_verified              BOOLEAN     NOT NULL DEFAULT FALSE,
                       password_hash               TEXT,
                       display_name                TEXT        NOT NULL,
                       status                      account_status NOT NULL DEFAULT 'unverified',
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

CREATE INDEX idx_accounts_email               ON accounts (email);
CREATE INDEX idx_accounts_status              ON accounts (status);
CREATE INDEX idx_accounts_deletion_scheduled  ON accounts (deletion_scheduled_at)
    WHERE deletion_scheduled_at IS NOT NULL;