-- 0001_schema.sql
-- Creates every table Bible Quest needs. The statements are intentionally
-- portable (they run on PostgreSQL and SQLite) and idempotent (IF NOT EXISTS),
-- so re-running a migration is harmless.
--
-- Accounts -------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS users (
    username TEXT PRIMARY KEY,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT 'user',
    token_version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);

-- Migration bookkeeping (same table the constellation migrate command uses) --

CREATE TABLE IF NOT EXISTS migrations (
    name TEXT PRIMARY KEY,
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Character guide ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS characters (
    key TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    role TEXT NOT NULL,
    verse TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS character_pools (
    difficulty TEXT NOT NULL,
    character_key TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (difficulty, character_key)
);

CREATE INDEX IF NOT EXISTS character_pools_difficulty_idx ON character_pools (difficulty);

-- Guess the Mistake ----------------------------------------------------------

CREATE TABLE IF NOT EXISTS passages (
    id TEXT PRIMARY KEY,
    reference TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS passage_texts (
    passage_id TEXT NOT NULL,
    difficulty TEXT NOT NULL,
    text TEXT NOT NULL,
    PRIMARY KEY (passage_id, difficulty)
);

CREATE TABLE IF NOT EXISTS passage_mistakes (
    passage_id TEXT NOT NULL,
    difficulty TEXT NOT NULL,
    wrong TEXT NOT NULL,
    correction TEXT NOT NULL,
    PRIMARY KEY (passage_id, difficulty, wrong)
);

CREATE INDEX IF NOT EXISTS passage_mistakes_difficulty_idx ON passage_mistakes (difficulty);

-- Bible Quiz -----------------------------------------------------------------

CREATE TABLE IF NOT EXISTS quiz_questions (
    id TEXT PRIMARY KEY,
    difficulty TEXT NOT NULL,
    prompt TEXT NOT NULL,
    choices TEXT NOT NULL,
    answer INTEGER NOT NULL,
    reference TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS quiz_questions_difficulty_idx ON quiz_questions (difficulty);

-- One Word -------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS one_word_clues (
    id TEXT PRIMARY KEY,
    difficulty TEXT NOT NULL,
    word TEXT NOT NULL,
    kind TEXT NOT NULL,
    answer TEXT NOT NULL,
    aliases TEXT NOT NULL DEFAULT '[]',
    reference TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS one_word_clues_difficulty_idx ON one_word_clues (difficulty);

-- Cap or Scripture -----------------------------------------------------------

CREATE TABLE IF NOT EXISTS cap_or_scripture_items (
    id TEXT PRIMARY KEY,
    difficulty TEXT NOT NULL,
    reference TEXT NOT NULL DEFAULT '',
    text TEXT NOT NULL,
    scripture INTEGER NOT NULL DEFAULT 0,
    choices TEXT NOT NULL,
    explanation TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS cap_or_scripture_items_difficulty_idx ON cap_or_scripture_items (difficulty);

-- Who Said This Line? ----------------------------------------------------------

CREATE TABLE IF NOT EXISTS who_said_questions (
    id TEXT PRIMARY KEY,
    difficulty TEXT NOT NULL,
    line TEXT NOT NULL,
    choices TEXT NOT NULL,
    answer INTEGER NOT NULL,
    reference TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS who_said_questions_difficulty_idx ON who_said_questions (difficulty);

-- Crossword --------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS crossword_puzzles (
    id TEXT PRIMARY KEY,
    difficulty TEXT NOT NULL,
    size INTEGER NOT NULL DEFAULT 0,
    title TEXT NOT NULL,
    reference TEXT NOT NULL,
    grid TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS crossword_puzzles_difficulty_idx ON crossword_puzzles (difficulty);

CREATE TABLE IF NOT EXISTS crossword_clues (
    puzzle_id TEXT NOT NULL,
    answer TEXT NOT NULL,
    clue TEXT NOT NULL,
    reference TEXT NOT NULL,
    PRIMARY KEY (puzzle_id, answer)
);

-- Word Hunt --------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS word_hunt_puzzles (
    id TEXT PRIMARY KEY,
    difficulty TEXT NOT NULL,
    size INTEGER NOT NULL DEFAULT 0,
    title TEXT NOT NULL,
    grid TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS word_hunt_puzzles_difficulty_idx ON word_hunt_puzzles (difficulty);

CREATE TABLE IF NOT EXISTS word_hunt_words (
    puzzle_id TEXT NOT NULL,
    answer TEXT NOT NULL,
    clue TEXT NOT NULL,
    reference TEXT NOT NULL,
    PRIMARY KEY (puzzle_id, answer)
);