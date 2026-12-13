CREATE TABLE IF NOT EXISTS request_logs (
    id bigserial PRIMARY KEY,
    service varchar(16) NOT NULL,
    ip varchar(64) NOT NULL DEFAULT '',
    user_id bigint,
    company_id varchar(64) NOT NULL DEFAULT '',
    method varchar(10) NOT NULL,
    endpoint varchar(255) NOT NULL,
    path text NOT NULL,
    query text NOT NULL DEFAULT '',
    request_body text NOT NULL DEFAULT '',
    status int NOT NULL,
    duration_ms bigint NOT NULL,
    response_size int NOT NULL DEFAULT 0,
    error_body text NOT NULL DEFAULT '',
    user_agent text NOT NULL DEFAULT '',
    referer text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS request_logs_created_at_idx ON request_logs (created_at);
CREATE INDEX IF NOT EXISTS request_logs_user_id_idx ON request_logs (user_id, created_at);
CREATE INDEX IF NOT EXISTS request_logs_errors_idx ON request_logs (created_at) WHERE status >= 400;
CREATE INDEX IF NOT EXISTS request_logs_slow_idx ON request_logs (created_at) WHERE duration_ms >= 1000;
