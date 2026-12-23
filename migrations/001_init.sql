CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
    email TEXT NOT NULL COLLATE NOCASE UNIQUE,
    password_hash TEXT NOT NULL,
    created_at_ms INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('income', 'expense')),
    amount_paisa INTEGER NOT NULL CHECK (amount_paisa > 0),
    currency TEXT NOT NULL DEFAULT 'BDT' CHECK (currency = 'BDT'),
    category TEXT NOT NULL CHECK (length(category) BETWEEN 1 AND 40),
    note TEXT NOT NULL DEFAULT '' CHECK (length(note) <= 255),
    occurred_at_ms INTEGER NOT NULL,
    created_at_ms INTEGER NOT NULL,
    updated_at_ms INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_transactions_user_occurred
    ON transactions(user_id, occurred_at_ms DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_transactions_user_kind_occurred
    ON transactions(user_id, kind, occurred_at_ms);
