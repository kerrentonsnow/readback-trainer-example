CREATE TABLE scenarios (
    id        text PRIMARY KEY,
    sort      int  NOT NULL,
    title     text NOT NULL,
    callsign  text NOT NULL,
    clearance text NOT NULL,
    elements  jsonb NOT NULL
);

CREATE TABLE attempts (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    scenario_id text NOT NULL REFERENCES scenarios (id),
    transcript  text NOT NULL,
    passed      boolean NOT NULL,
    score       int NOT NULL CHECK (score BETWEEN 0 AND 100),
    results     jsonb NOT NULL,
    feedback    text NOT NULL,
    source      text NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX attempts_recent ON attempts (created_at DESC);
