CREATE TABLE IF NOT EXISTS links (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    short_code TEXT NOT NULL UNIQUE,
    original_url TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT (datetime('now', 'localtime')),
    visits INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS short_code_idx ON links(short_code);