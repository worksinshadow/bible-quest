# Changelog

All notable changes to Bible Quest are documented in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); section dates
match the project's commit history. Earlier game features (the landing page and the seven
games themselves) predate this file — see `git log` for that history.

## [Unreleased]

### Added

- `schema.md` documents the database schema: Mermaid entity-relationship diagrams for
  the account and game-data tables, a migration-by-migration reference, and a short
  guide for changing the schema.
- Interactive grid editor for crossword and word hunt puzzles on the `/admin` page. Click
  a cell and type letters (the cursor advances for you); an empty cell is a blocked
  square for crosswords or a filler square for word hunts; the Letter, Block, Blank, and
  `_` tools paint cells with a click or a drag. The grid follows the size and difficulty
  fields (defaults 9/11/15 and 8/10/12, capped at 21) and keeps placed letters while
  resizing. Pressing Edit loads a stored puzzle's grid, clues, and size into the editor,
  and Enter inside the grid never submits the form. The JSON API still accepts the raw
  `grid[][]` shape for scripts and tools.

### Fixed

- Switching categories on `/admin` briefly showed the previous category's entries, which
  could be edited by accident; the entries list now shows a loading state immediately.

## [2026-12-31]

### Added

- Game-data tools page at `/admin` for staff: pick one of the seven game categories,
  browse every stored entry, add a new entry with a per-category form, or press **Edit**
  to fix an existing one. Changes go live immediately, with no restart.
- List and update admin endpoints: `GET /api/admin/games/<category>` lists every entry
  and `PUT /api/admin/games/<category>` updates one by id. Adding and updating share the
  same validation, so a fix can never bypass the checks that guard new data.
- User management for admins: the Users panel on `/admin` lists accounts with a
  case-insensitive search and promotes or demotes players between the `user` and
  `moderator` roles (`GET /api/admin/users`, `PUT /api/admin/users/role`). Password
  material never leaves the server, nobody can change their own role, and the admin role
  itself is only set in the seed migrations.
- Moderator role between `user` and `admin`: moderators get the game-data side of
  `/admin` and its endpoints, but never the user or role-management side. The account
  page shows a Moderator badge and the tools link for both staff roles.

### Fixed

- Guess the Mistake admin payloads validated mistakes in the wrong direction: the server
  checked the wrong phrase against the passage text instead of the correct one, so valid
  data was rejected and broken data was accepted.

### Changed

- Migration `0012` renamed the misleading `passage_mistakes` columns `wrong` and
  `correction` to `correct_phrase` and `wrong_phrase`, matching the data they hold.
- The `/admin` page and the game-data endpoints now accept moderators, and the page uses
  the framework's Authorized permission so non-staff visitors get the 403 page.

## [2026-12-30]

### Added

- PostgreSQL database configured through `PGS_URL` in `.env`, with SQL migrations in
  `migrations/` that the app applies automatically on startup. Migration files are
  idempotent and portable, so contributors sync the schema by pulling the repository.
- All game data moved out of `src/lib` into the database: passages, the character guide
  and its difficulty pools, quiz questions, One Word clues, Cap or Scripture rounds,
  Who Said lines, crossword puzzles and clues, and Word Hunt puzzles and hidden words.
  They are seeded from `migrations/0002`–`0010`; `src/lib` keeps only shared types and
  settings.
- User accounts: a `users` table with username, salted PBKDF2-HMAC-SHA256 password hash,
  and role; sign-up (`/register`), sign-in (`/login`), sign-out, and `/account` pages;
  HMAC-signed session cookies. The seeded admin account is `worksinshadow`.
- Change password (`POST /api/account/change-password`): verifies the current password,
  requires at least eight characters, re-issues the current session, and retires every
  other session.
- Admin API for game data: `POST /api/admin/games/<category>` adds an entry for any of
  the seven categories, validating ids, choices, references, grids, and clue matches
  before storing anything.
- Profile points: the first correct solve of a challenge awards 10 points (easy), 20
  (medium), or 30 (hard) to signed-in players, recorded once per challenge in the
  `solves` table so repeats can never farm points. The account page shows total points,
  total solved, and breakdowns by game and by difficulty
  (`GET /api/account/scores`).

### Changed

- Game rounds are now random picks from the database that avoid serving the same round
  back-to-back, replacing the in-memory shuffled decks; new data added by admins is
  served without a restart.
- The word hunt "Faithful Names" grid gained one diagonal word (LEAH) so every puzzle
  uses vertical and diagonal placements.