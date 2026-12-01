CREATE TABLE quest_progress (
    user_id UUID PRIMARY KEY,
    completed TEXT[] NOT NULL DEFAULT '{}',
    CHECK (completed <@ ARRAY['power', 'signal', 'router', 'memory', 'core']::TEXT[]),
    CHECK (cardinality(completed) <= 5)
);
