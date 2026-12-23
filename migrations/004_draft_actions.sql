CREATE TABLE IF NOT EXISTS draft_actions (
    id TEXT PRIMARY KEY,
    series_id TEXT NOT NULL REFERENCES series(id),
    sequence_number TEXT NOT NULL,
    action_type TEXT NOT NULL,
    draftable_name TEXT NOT NULL,
    draftable_type TEXT NOT NULL,
    drafter_id TEXT NOT NULL,
    drafter_type TEXT NOT NULL
);