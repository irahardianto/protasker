CREATE TABLE lists (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    title TEXT NOT NULL,
    color TEXT DEFAULT 'indigo',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
