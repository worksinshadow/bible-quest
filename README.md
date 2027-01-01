# Bible Quest

Bible Quest is a small Go web app for a pixel-style Bible adventure site.
It includes a landing page and seven games with difficulty levels:

- **Bible Quiz** — answer a multiple-choice question.
- **One Word** — identify the Bible character or book behind a single word.
- **Guess the Mistake** — find the changed words in a Bible passage.
- **Cap or Scripture** — match a passage to its Bible reference, or flag it as a non-biblical cap.
- **Who Said This Line?** — name the speaker of a Bible line, or spot a line that isn't in Scripture.
- **Crossword** — fill a Bible-themed grid from across and down clues.
- **Word Hunt** — find Bible names and words hidden in a grid of letters.

It is built on [Constellation](https://github.com/RyannKim327/constellation), a Go framework for web applications.
Pages are rendered on the server with Constellation's HTML component helper, styles are embedded into the binary at build time, and the browser game uses vanilla JavaScript.
Tailwind CSS is loaded from a CDN at runtime by the page template.

Game data (questions, passages, puzzles, and the character guide) and user accounts live in a PostgreSQL database.
SQL migrations in `migrations/` create the schema and seed the data; the app applies any pending migrations automatically when it starts, so contributors only need to pull the folder and run the app.

## Features

- PostgreSQL database for accounts and all game data, with committed SQL migrations that run on startup
- User accounts with salted PBKDF2-HMAC-SHA256 password hashes, session cookies, and a change-password flow that verifies the current password
- Pixel-style pages for signing in (`/login`), registering (`/register`), and managing the account (`/account`)
- Profile points: signed-in players earn points for the first solve of every challenge (easy 10, medium 20, hard 30), shown on the account page by game and by difficulty; repeat solves never pay twice
- Admin tools page (`/admin`) with forms to add new game data for every category (for example another crossword) and to edit or fix any existing entry without touching code
- Staff roles: moderators get the game-data side of `/admin`, while only admins also get the user list with search and role changes (promote or demote between `user` and `moderator`)
- Server-rendered landing page with links to all seven games
- Three difficulty levels shared by every game: easy, medium, and hard
- A randomized Bible character guide in every game whose side notes point back to the verse
- Bible Quiz with four randomly ordered choices, answer review, and the Bible reference after each question
- One Word clues that ask for a character or a book, with case-insensitive answers and aliases
- Guess the Mistake with translations that change by difficulty:
  - Easy — NIV
  - Medium — NLT
  - Hard — KJV
- Who Said This Line? with famous quotes, confusing lookalikes, and a "No one in the Bible said this" choice
- Six crossword puzzles, two per difficulty, sized 9x9, 11x11, and 15x15, with across and down clues, keyboard navigation, per-square checking, and a reveal option
- Multi-word crossword answers use `_` to mark the space between words
- Word Hunt grids sized by difficulty (8x8, 10x10, and 12x12) with hidden Bible names and words, clue lengths, drag-to-select checking, a found-words counter, and a reveal option
- Word Hunt words can run across, down, or diagonally, and can be hidden forward or backward; selections are accepted in either direction and progress shows as `found / total` (for example, `2 / 10 found`)
- Scripture text sourced from BibleGateway: [NIV](https://www.biblegateway.com/passage/?search=John+3%3A16%3BGenesis+1%3A1%3BPsalm+23%3A1%3BProverbs+3%3A5%3BLuke+6%3A31%3BPhilippians+4%3A13%3BRomans+8%3A28%3BJoshua+1%3A8%3B1+John+4%3A8&version=NIV), [NLT](https://www.biblegateway.com/passage/?search=John+3%3A16%3BGenesis+1%3A1%3BPsalm+23%3A1%3BProverbs+3%3A5%3BLuke+6%3A31%3BPhilippians+4%3A13%3BRomans+8%3A28%3BJoshua+1%3A8%3B1+John+4%3A8&version=NLT), [KJV](https://www.biblegateway.com/passage/?search=John+3%3A16%3BGenesis+1%3A1%3BPsalm+23%3A1%3BProverbs+3%3A5%3BLuke+6%3A31%3BPhilippians+4%3A13%3BRomans+8%3A28%3BJoshua+1%3A8%3B1+John+1%3A1%3B1+John+4%3A8%3BJohn+11%3A35%3B1+Corinthians+13%3A4%3BProverbs+27%3A17%3BPsalm+119%3A105&version=KJV)
- Randomized rounds that avoid repeating the same round back-to-back
- Multi-word mistake detection and phrase corrections
- Immediate feedback and scoring in the browser
- Custom 404 and 403 pages
- Built-in development server with hot reload

## Requirements

- Go 1.27.0 or newer
- A PostgreSQL database (for example a free [Aiven](https://aiven.io) instance)
- A modern browser with JavaScript enabled

Database drivers are provided by the Constellation `db` package (pgx for PostgreSQL), so there are no database dependencies to install by hand.

## Getting started

Create a `.env` file with the database URL:

```bash
PGS_URL=postgres://user:password@host:port/dbname?sslmode=require
```

`.env` is gitignored; real environment variables take precedence over the file.

Run the app:

```bash
go run .
```

On start the app applies every migration in `migrations/` that has not run yet (tracked in the `migrations` table) and then seeds the admin account `worksinshadow` along with all game data. If the database is unreachable the app still serves pages, but games and accounts report that they are offline.

Then open <http://localhost:8000>.

To use a different port:

```bash
PORT=3000 go run .
```

Build a binary:

```bash
go build -o bible-quest .
./bible-quest
```

## Development

The repository includes a small hot-reload wrapper:

```bash
go run ./lib/dev
```

It watches `.go`, `.css`, and `.md` files, rebuilds the app, and reloads connected browser tabs. It serves the reloaded app at `http://localhost:$PORT` (default `8000`) while running the actual server on an internal free port.

## Tests and checks

```bash
go test ./...
go vet ./...
```

## Routes

| Method | Path | Description |
| --- | --- | --- |
| `GET` | `/` | Landing page |
| `GET` | `/quiz` | Bible Quiz page |
| `GET` | `/one-word` | One Word page |
| `GET` | `/guess-the-mistake` | Guess the Mistake page |
| `GET` | `/cap-or-scripture` | Cap or Scripture page |
| `GET` | `/who-said` | Who Said This Line? page |
| `GET` | `/crossword` | Crossword page |
| `GET` | `/word-hunt` | Word Hunt page |
| `GET` | `/login` | Sign-in page |
| `GET` | `/register` | Create-account page |
| `GET` | `/account` | Account page: user info, points, change password, sign out |
| `GET` | `/admin` | Game-data tools: add or edit entries for every game (admins only) |
| `GET` | `/api/quiz?difficulty=easy` | Get a quiz question |
| `POST` | `/api/quiz` | Check a quiz answer |
| `GET` | `/api/one-word?difficulty=easy` | Get a One Word clue |
| `POST` | `/api/one-word` | Check a One Word answer |
| `GET` | `/api/guess-the-mistake?difficulty=easy` | Get a passage round |
| `POST` | `/api/guess-the-mistake` | Check a submitted answer |
| `GET` | `/api/cap-or-scripture?difficulty=easy` | Get a Cap or Scripture round |
| `POST` | `/api/cap-or-scripture` | Check a Cap or Scripture answer |
| `GET` | `/api/who-said?difficulty=easy` | Get a Who Said This Line? round |
| `POST` | `/api/who-said` | Check a Who Said This Line? answer |
| `GET` | `/api/crossword?difficulty=easy` | Get a crossword grid and clues |
| `POST` | `/api/crossword` | Check a crossword grid or reveal its solution |
| `GET` | `/api/word-hunt?difficulty=easy` | Get a word-hunt grid and clues |
| `POST` | `/api/word-hunt` | Check found words or reveal the answers |
| `POST` | `/api/auth/register` | Create an account with the default role and sign in |
| `POST` | `/api/auth/login` | Sign in and receive the session cookie |
| `POST` | `/api/auth/logout` | Sign out and clear the session cookie |
| `GET` | `/api/auth/me` | The signed-in account |
| `POST` | `/api/account/change-password` | Change the password after verifying the current one |
| `GET` | `/api/account/scores` | The signed-in player's points by game and by difficulty |
| `GET` | `/api/admin/games/<category>` | List every stored entry (staff) |
| `POST` | `/api/admin/games/<category>` | Add an entry (staff) |
| `PUT` | `/api/admin/games/<category>` | Update an entry by id (staff) |
| `GET` | `/api/admin/users?search=<term>` | List accounts, optionally filtered (admin) |
| `PUT` | `/api/admin/users/role` | Set a role: `{"username": "...", "role": "user"\|"moderator"}` (admin) |

`<category>` is one of `quiz`, `one-word`, `guess-the-mistake`, `cap-or-scripture`, `who-said`, `crossword`, or `word-hunt`.
Staff means a signed-in moderator or admin; the user endpoints are admin-only.

Every GET endpoint accepts `difficulty` values `easy`, `medium`, or `hard` and returns an opaque round `id`. POST endpoints use that ID so the difficulty cannot be forged by the client.

Each GET response also includes a `character` with a `key`, `name`, `role`, and `verse`. The games use it to show a randomized guide on the side and to deliver the answer note as if the character were speaking.

Quiz choices are shuffled on the server for every question. POST body:

```json
{
  "id": "easy/ark-builder",
  "answer": "Noah"
}
```

`answer` is the text of the selected choice, compared case-insensitively. The response reports whether the answer was correct, the right answer text, and the Bible reference.

One Word POST body:

```json
{
  "id": "easy/ark-noah",
  "answer": "Noah"
}
```

Answers are case-insensitive. The response reports correctness, the expected answer, its kind, and the Bible reference.

Crossword POST body:

```json
{
  "id": "easy/in-the-beginning",
  "grid": [["", "", "", "", "B", "R", "E", "A", "D"]]
}
```

`grid` is a two-dimensional array the same size as the puzzle, with one string per cell. The server ignores blocked and space cells, so the client can send empty strings for them. The response reports whether the whole grid is correct, the list of wrong `[row, column]` cells, and the puzzle reference when solved. Send `{"id": "...", "reveal": true}` to receive the solution without scoring the puzzle.

In crossword data, an empty string is a blocked square, `_` marks a space inside a multi-word answer, and a single letter is an editable answer square. The player types letters only; the `_` dividers are shown but not editable.

Word Hunt POST body:

```json
{
  "id": "easy/faithful-names",
  "answers": ["PETER", "NOAH"]
}
```

`answers` is the list of words found so far and may be partial. The server checks each answer against the hidden words in either direction (forward or reverse) and returns `correct`, `found`, `total`, and details for the matched words. The GET response includes the letter grid and clues, plus each clue's answer length, but never the hidden answers. Send `{"id": "...", "reveal": true}` to receive every answer and its highlighted cells without scoring the round.

Cap or Scripture POST body:

```json
{
  "id": "easy/easy-john-3-16",
  "answer": "John 3:16"
}
```

`answer` is one of the displayed choices. Choose `Non-scripture` when the passage is a cap. The response reports whether the answer was correct, the expected choice, and the true reference for Scripture rounds. Cap rounds also include an `explanation` telling why the passage is not Scripture.

Guess the Mistake POST body:

```json
{
  "id": "easy/john-3-16",
  "words": [4]
}
```

`words` contains zero-based indexes into the `words` array from the GET response. The response reports whether the answer was correct, the mistake indexes, and the expected corrections. A legacy `word` integer field is also accepted for single-word guesses.

## Project structure

```text
main.go                     Registers routes, loads .env, embeds assets, runs migrations
migrations/                 SQL schema and seed migrations (auto-applied on startup)
src/api/                    Game APIs, round building, difficulty helpers, accounts, admin tools
src/auth/                   Salted password hashing and session cookies
src/lib/passage.go          Difficulty type, translation versions, and passage type
src/lib/characters.go       Bible character type used by the guide
src/lib/quiz.go             Quiz question type
src/lib/one_word.go         One Word clue type and kinds
src/lib/cap_or_scripture.go Cap or Scripture item type
src/lib/who_said.go         Who Said question type
src/lib/crossword.go        Crossword types and default grid sizes
src/lib/word_hunt.go        Word Hunt types and default grid sizes
src/store/                  Database access: loaders, inserts, users, and the migration runner
src/web/                    Page endpoints
src/web/components/         Server-rendered UI components and browser game scripts
src/web/components/character.go  Shared character guide markup and sprite templates
src/web/components/crossword.go  Crossword page and browser script
src/web/components/word_hunt.go  Word Hunt page and browser script
src/web/components/cap_or_scripture.go  Cap or Scripture page and browser script
static/                     Embedded CSS, logo, and favicon
```

## Accounts and game data

The seeded admin account is `worksinshadow`. Anyone can register with `POST /api/auth/register`; new accounts use the default `user` role.

| Role | Can do |
| --- | --- |
| `user` | Play every game, keep a profile with points, change their password |
| `moderator` | Everything a player can, plus add and edit game data on `/admin` |
| `admin` | Everything a moderator can, plus the user list with search and role changes |

Admins hand out the `moderator` role from the Users panel on `/admin` (or `PUT /api/admin/users/role`); nobody can change their own role, and the admin role itself is only set in the seed migrations.

Register, sign in, then change the password (the current password is always verified, and other sessions are retired):

```bash
curl -c cookies.txt -X POST http://localhost:8000/api/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"new-player","password":"a-long-password"}'

curl -c cookies.txt -X POST http://localhost:8000/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"worksinshadow","password":"12348765"}'

curl -b cookies.txt -X POST http://localhost:8000/api/account/change-password \
  -H 'Content-Type: application/json' \
  -d '{"current_password":"12348765","new_password":"a-new-long-password"}'
```

### Adding and editing game data

Staff (moderators and admins) manage game data from the `/admin` page: pick a category, see every stored entry, use the form to add a new one, or press **Edit** on an entry to fix it — updates go live immediately, with no restart. Admins additionally see a **Users** panel there to search accounts and promote or demote moderators. The page is built on the admin API, whose payloads mirror the seeded data (look at `migrations/0009_seed_crossword.sql`, for example, to see the reference shape of a crossword).

| Method | Path | Action |
| --- | --- | --- |
| `GET` | `/api/admin/games/<category>` | List every entry |
| `POST` | `/api/admin/games/<category>` | Add an entry |
| `PUT` | `/api/admin/games/<category>` | Update the entry with that id |

`<category>` is one of `quiz`, `one-word`, `guess-the-mistake`, `cap-or-scripture`, `who-said`, `crossword`, or `word-hunt`. Adding and updating share the same validation, so a fix can never sneak past the checks that guard new data.

Add another crossword:

```bash
curl -b cookies.txt -X POST http://localhost:8000/api/admin/games/crossword \
  -H 'Content-Type: application/json' \
  -d '{
    "id": "the-new-ark",
    "difficulty": "easy",
    "title": "The New Ark",
    "reference": "Genesis 6:14",
    "size": 3,
    "grid": [["A", "R", "K"], ["", "", ""], ["", "", ""]],
    "clues": [
      {"answer": "ARK", "clue": "The great boat Noah built.", "reference": "Genesis 6:14"}
    ]
  }'
```

The grid uses the same cell rules as the seeded puzzles: `""` is a blocked square, `"_"` is a space divider inside a multi-word answer, and a single letter is an answer square. Grids must be square, and every two-letter-or-longer run needs a clue. The `size` field is optional and defaults to the standard grid for the difficulty (9, 11, or 15). The server rejects ids that already exist, grids whose clues do not match, and out-of-range answers with a `400` or `409` and an explanatory message.

On the `/admin` page you never type this grid by hand: crossword and word hunt forms render an interactive grid editor. Click a cell and type letters (the cursor advances for you), an empty cell is a blocked square for crosswords or a filler square for word hunts, and the toolbar tools — Letter, Block or Blank, and the `_` divider — paint cells with a click or a drag. The grid follows the size and difficulty fields (resizing keeps placed letters), and editing an entry loads its stored grid into the editor. The JSON API above still accepts the raw `grid[][]` shape for scripts and tools.

The other categories accept the same style of payload:

| Endpoint | Payload fields |
| --- | --- |
| `/api/admin/games/quiz` | `id`, `difficulty`, `prompt`, `choices[]`, `answer` (index), `reference` |
| `/api/admin/games/one-word` | `id`, `difficulty`, `word`, `kind` (`character`/`book`), `answer`, `aliases[]`, `reference` |
| `/api/admin/games/guess-the-mistake` | `id`, `reference`, `texts{easy,medium,hard}`, `mistakes{difficulty:{correctPhrase:wrongPhrase}}` |
| `/api/admin/games/cap-or-scripture` | `id`, `difficulty`, `reference`, `text`, `scripture` (bool), `choices[]`, `explanation` (caps only) |
| `/api/admin/games/who-said` | `id`, `difficulty`, `line`, `choices[]`, `answer` (index), `reference` |
| `/api/admin/games/crossword` | `id`, `difficulty`, `title`, `reference`, `size` (optional), `grid[][]`, `clues[{answer,clue,reference}]` |
| `/api/admin/games/word-hunt` | `id`, `difficulty`, `title`, `size` (optional), `grid[][]`, `words[{answer,clue,reference}]` |

In a passage's `mistakes`, each key is the CORRECT phrase (the one found in the passage text) and each value is the WRONG phrase players see; the server rejects pairs whose correct phrase is not in that difficulty's text.

### Points

Every game's check endpoint awards points to signed-in players when a round is solved: 10 for easy, 20 for medium, and 30 for hard. Only the first solve of a challenge counts — the `solves` table keys rows by account, game, and item, so replaying a round can never farm points. Guests can play everything; points simply belong to accounts. The `/account` page reads the totals from `GET /api/account/scores` and shows them by game and by difficulty.

### Migrations

Schema and seed data live in `migrations/` as plain SQL files, numbered in the order they run. The app applies pending files on startup and records them in the `migrations` table, so every contributor syncs the schema by pulling the repository. Keep migration files idempotent (`CREATE TABLE IF NOT EXISTS`, `INSERT ... WHERE NOT EXISTS`) so re-running them is safe. To add data through code instead, write a new numbered file, or use the admin endpoints above.

The full schema — every table, column, and relationship drawn as Mermaid diagrams — is documented in [schema.md](schema.md).

## Changelog

Recent updates are summarized in [CHANGELOG.md](CHANGELOG.md), following the
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format.

## License

This project is licensed under the Creative Commons Attribution-NonCommercial-ShareAlike 4.0 International License (CC BY-NC-SA 4.0).

You may share and adapt the material for noncommercial purposes, with attribution, and under the same license. See [LICENSE.md](LICENSE.md) for the full legal text.
