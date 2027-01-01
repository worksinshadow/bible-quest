# Database schema

Bible Quest keeps accounts, points, and all game data in a PostgreSQL database
(`PGS_URL` in `.env`). The schema is defined entirely by the SQL migrations in
[`migrations/`](migrations): the app applies every pending file automatically on
startup and records applied files in the `migrations` table. The same SQL also runs
on SQLite, which is what the offline checks use, so migrations must stay portable
and idempotent.

Notes for reading the diagrams:

- Relationships are **logical**: the application enforces them, the tables carry no
  foreign-key constraints.
- `difficulty` is always `easy`, `medium`, or `hard`.
- Columns named `choices`, `aliases`, and `grid` hold JSON text.
- `solves.game` is a category key (`quiz`, `one-word`, `guess-the-mistake`,
  `cap-or-scripture`, `who-said`, `crossword`, `word-hunt`), not a table reference.

## Accounts and app data

```mermaid
erDiagram
    users {
        TEXT username PK
        TEXT password_hash "salted PBKDF2-HMAC-SHA256"
        TEXT role "user, moderator, or admin (default user)"
        INTEGER token_version "bumped on password change; retires old sessions"
        TIMESTAMP created_at
    }

    solves {
        TEXT username PK
        TEXT game PK "one per category key"
        TEXT item_id PK "the solved question or puzzle id"
        TEXT difficulty
        INTEGER points "10 easy, 20 medium, 30 hard"
        TIMESTAMP created_at
    }

    app_settings {
        TEXT key PK "holds the session signing secret"
        TEXT value
    }

    migrations {
        TEXT name PK "migration file name"
        TIMESTAMP executed_at
    }

    users ||--o{ solves : "earns points for"
```

The primary key of `solves` is what makes points first-solve-only: replaying a
challenge can never insert a second row.

## Game data

```mermaid
erDiagram
    characters {
        TEXT key PK
        TEXT name
        TEXT role "guide title shown in game"
        TEXT verse
        INTEGER position "roster order"
    }

    character_pools {
        TEXT difficulty PK
        TEXT character_key PK
        INTEGER position "pick order inside the pool"
    }

    passages {
        TEXT id PK
        TEXT reference
    }

    passage_texts {
        TEXT passage_id PK
        TEXT difficulty PK
        TEXT text "correct text for this translation"
    }

    passage_mistakes {
        TEXT passage_id PK
        TEXT difficulty PK
        TEXT correct_phrase PK "found in the passage text"
        TEXT wrong_phrase "the replacement players see"
    }

    quiz_questions {
        TEXT id PK
        TEXT difficulty
        TEXT prompt
        TEXT choices "JSON array"
        INTEGER answer "index into choices"
        TEXT reference
    }

    one_word_clues {
        TEXT id PK
        TEXT difficulty
        TEXT word
        TEXT kind "character or book"
        TEXT answer
        TEXT aliases "JSON array of accepted answers"
        TEXT reference
    }

    cap_or_scripture_items {
        TEXT id PK
        TEXT difficulty
        TEXT reference "empty for caps"
        TEXT text
        INTEGER scripture "1 real passage, 0 cap"
        TEXT choices "JSON array"
        TEXT explanation "required for caps"
    }

    who_said_questions {
        TEXT id PK
        TEXT difficulty
        TEXT line
        TEXT choices "JSON array"
        INTEGER answer "index into choices"
        TEXT reference
    }

    crossword_puzzles {
        TEXT id PK
        TEXT difficulty
        INTEGER size "0 uses the difficulty default (9, 11, 15)"
        TEXT title
        TEXT reference
        TEXT grid "JSON 2D array: empty = blocked, _ = space divider, letter = answer square"
    }

    crossword_clues {
        TEXT puzzle_id PK
        TEXT answer PK
        TEXT clue
        TEXT reference
    }

    word_hunt_puzzles {
        TEXT id PK
        TEXT difficulty
        INTEGER size "0 uses the difficulty default (8, 10, 12)"
        TEXT title
        TEXT grid "JSON 2D array of letters; empty cells are random filler"
    }

    word_hunt_words {
        TEXT puzzle_id PK
        TEXT answer PK
        TEXT clue
        TEXT reference
    }

    characters ||--o{ character_pools : "appears in"
    passages ||--o{ passage_texts : "has text for"
    passages ||--o{ passage_mistakes : "has phrases changed"
    crossword_puzzles ||--o{ crossword_clues : "has clues for"
    word_hunt_puzzles ||--o{ word_hunt_words : "hides"
```

## Migrations

| File | Purpose |
| --- | --- |
| `0001_schema.sql` | Creates every table and index |
| `0002_seed_users.sql` | Seeds the `worksinshadow` admin account |
| `0003_seed_characters.sql` | Seeds the character guide roster and difficulty pools |
| `0004_seed_passages.sql` | Seeds the Guess the Mistake passages, texts, and mistakes |
| `0005_seed_quiz.sql` | Seeds the Bible Quiz questions |
| `0006_seed_one_word.sql` | Seeds the One Word clues |
| `0007_seed_cap_or_scripture.sql` | Seeds the Cap or Scripture rounds |
| `0008_seed_who_said.sql` | Seeds the Who Said This Line? questions |
| `0009_seed_crossword.sql` | Seeds the crossword puzzles and clues |
| `0010_seed_word_hunt.sql` | Seeds the Word Hunt puzzles and hidden words |
| `0011_solves.sql` | Adds the `solves` table behind profile points |
| `0012_passage_mistake_columns.sql` | Renames `passage_mistakes.wrong`/`correction` to `correct_phrase`/`wrong_phrase` |

## Changing the schema

1. Add a new numbered file in `migrations/` (for example `0013_your_change.sql`).
   Keep it idempotent — `CREATE TABLE IF NOT EXISTS`, `CREATE INDEX IF NOT
   EXISTS`, and `INSERT ... SELECT ... WHERE NOT EXISTS` — and portable between
   PostgreSQL and SQLite.
2. Update the models and queries in `src/store/` to match.
3. Run the app; pending migrations apply on startup and are recorded in the
   `migrations` table.
4. Update this file and the README so the diagrams stay in sync.