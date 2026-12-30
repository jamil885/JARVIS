-- Persistent fixed-window counters for API abuse controls.
CREATE TABLE api_rate_limits (
    bucket_key text PRIMARY KEY,
    window_started_at timestamptz NOT NULL,
    request_count integer NOT NULL CHECK (request_count > 0),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX api_rate_limits_updated_idx ON api_rate_limits (updated_at);
