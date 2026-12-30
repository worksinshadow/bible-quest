-- 0011_solves.sql
-- Records the first correct solve of every challenge per account so the
-- profile page can show points by game and by difficulty. The primary key
-- means solving the same challenge again never awards points twice.

CREATE TABLE IF NOT EXISTS solves (
    username TEXT NOT NULL,
    game TEXT NOT NULL,
    item_id TEXT NOT NULL,
    difficulty TEXT NOT NULL,
    points INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (username, game, item_id)
);

CREATE INDEX IF NOT EXISTS solves_username_idx ON solves (username);