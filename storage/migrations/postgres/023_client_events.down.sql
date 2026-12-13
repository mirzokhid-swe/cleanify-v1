DROP INDEX IF EXISTS request_logs_session_idx;
ALTER TABLE request_logs DROP COLUMN IF EXISTS session_id;
DROP TABLE IF EXISTS client_events;
