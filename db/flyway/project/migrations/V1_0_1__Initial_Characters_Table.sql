CREATE TYPE character_status AS ENUM ('inactive', 'active', 'pending_deletion', 'deleted');

CREATE TABLE characters (
                       character_id                     UUID NOT NULL,
                       account_id UUID NOT NULL,
                       display_name                TEXT        NOT NULL,
                       status                      character_status NOT NULL DEFAULT 'unverified',
                       locked_until                TIMESTAMPTZ,
                       deletion_scheduled_at       TIMESTAMPTZ,
                       deletion_reason             TEXT,
                       deleted_at                  TIMESTAMPTZ,
                       created_at                  TIMESTAMPTZ NOT NULL,
                       updated_at                  TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_characters_email               ON characters (email);
CREATE INDEX idx_characters_status              ON characters (status);
CREATE INDEX idx_characters_deletion_scheduled  ON characters (deletion_scheduled_at)
    WHERE deletion_scheduled_at IS NOT NULL;