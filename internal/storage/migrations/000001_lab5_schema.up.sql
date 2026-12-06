CREATE TABLE snapshot (
    id            SERIAL PRIMARY KEY,
    taken_at      TIMESTAMPTZ      NOT NULL DEFAULT now(),
    author        TEXT             NOT NULL,
    source        TEXT             NOT NULL CHECK (source IN ('proc', 'manual')),
    cpu_percent   DOUBLE PRECISION NOT NULL CHECK (cpu_percent BETWEEN 0 AND 100),
    io_latency_ms DOUBLE PRECISION NOT NULL CHECK (io_latency_ms >= 0),
    iops          DOUBLE PRECISION NOT NULL CHECK (iops >= 0)
);
CREATE INDEX snapshot_taken_at_idx ON snapshot (taken_at DESC);

CREATE TABLE rejection (
    id      SERIAL PRIMARY KEY,
    at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    author  TEXT        NOT NULL,
    attempt TEXT        NOT NULL,
    reason  TEXT        NOT NULL
);

CREATE TABLE notification (
    id          SERIAL PRIMARY KEY,
    at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    snapshot_id INTEGER     NOT NULL REFERENCES snapshot (id),
    message     TEXT        NOT NULL,
    status      TEXT        NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'read'))
);
CREATE INDEX notification_at_idx ON notification (at DESC);
