CREATE TABLE IF NOT EXISTS client_events (
    id bigserial PRIMARY KEY,
    session_id varchar(64) NOT NULL,
    user_id bigint,
    company_id varchar(64) NOT NULL DEFAULT '',
    ip varchar(64) NOT NULL DEFAULT '',
    user_agent text NOT NULL DEFAULT '',
    screen varchar(32) NOT NULL DEFAULT '',
    type varchar(32) NOT NULL,
    page text NOT NULL DEFAULT '',
    target text NOT NULL DEFAULT '',
    value text NOT NULL DEFAULT '',
    data jsonb NOT NULL DEFAULT '{}',
    at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS client_events_session_idx ON client_events (session_id, at);
CREATE INDEX IF NOT EXISTS client_events_user_idx ON client_events (user_id, at);
CREATE INDEX IF NOT EXISTS client_events_at_idx ON client_events (at);

ALTER TABLE request_logs ADD COLUMN IF NOT EXISTS session_id varchar(64) NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS request_logs_session_idx ON request_logs (session_id, created_at) WHERE session_id <> '';
