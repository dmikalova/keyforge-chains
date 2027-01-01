# keyforge-chains

Part of [keyforge.cards](https://github.com/dmikalova/keyforge.cards).

KeyForge Chains at [chains.keyforge.cards](https://chains.keyforge.cards): a
daily puzzle like Connections. A player sees 16 KeyForge cards and sorts them
into 4 groups of 4.

The vocabulary is in [CONTEXT.md](CONTEXT.md). The generator rules are in
[docs/generator.md](docs/generator.md). The open work is in Notion, on the
"Projects / KeyForge" page.

## How it works

1. A new day starts at local midnight. The first request for a day makes the
   day's puzzle and stores it in Postgres. Every day back to 2018-11-15
   (puzzle #1) has a puzzle.
2. The generator picks one category from each tier (easy, medium, hard, very
   hard) and 4 cards for each. It keeps a candidate only if the whole category
   catalog gives exactly one way to split the 16 cards into 4 groups.
3. "Random" opens a random day from 2018-11-15 to today. A day's puzzle is
   made on its first view, and a future day stays hidden.
4. The browser keeps the guesses in `localStorage`. The server checks each
   guess and never sends the answer before the game ends.
5. When a game ends, the server adds it to the totals of the puzzle and shows
   them.

The card data comes from the keyforge-data dataset in the public bucket. The
site reads it again when it changes, so a new set needs no deploy. The first
load of the card data runs before the server listens, with a limit of 90
seconds. Without card data, a new puzzle answers 503. The puzzle page keeps
up to 4,000 stored puzzles in memory. A stored puzzle never changes, so the
cache is never stale.

## Play

- Tap a card to select it. Select up to 4 cards, then tap Submit. Shuffle
  changes the order of the cards. Deselect clears the selection.
- A wrong guess keeps the selection, as in Connections. A right guess clears
  it.
- A guess with 3 correct cards shows "One away". A solved group becomes a
  colored row with its label.
- The browser sends card positions (0 to 15), not card IDs. It sends all of
  its guesses each time, up to 64 (`game.MaxGuesses`), and the server replays
  them. The server keeps no progress.
- The card views are the mklv-ui `peek`: a hover peek on a desk, and a
  dialog from the i button or a long press on a phone. The arrow keys and a
  swipe step through the cards in the dialog.
- Share copies an emoji grid with the puzzle number and the day URL
  (`/d/2026-11-30`), so an old share opens the same puzzle.
- After the puzzle ends, each card links to its page in the card gallery
  (`gallery.keyforge.cards/card/<id>`).

### Out of mistakes

- After the 4th mistake (`game.MaxMistakes`), the game is a loss. The board
  stays. The page says "Out of mistakes after 4 tries." and offers
  "Continue?" and "Show answers".
- After "Continue?", the player can guess until every group is found. The
  server still checks each guess. A late solve is not a win: the result says
  "Solved after N mistakes" and "It counts as a miss."
- "Show answers" shows the groups that are left.
- The page shows the result, the totals and the gallery links only when the
  board is fully shown: a win, a late solve or "Show answers".
- The browser stores the two choices with the guesses.

### Guess history

- Under the board, the page lists the guesses, oldest first. Each row has the
  4 cards as small images and a result: "One away", "Wrong", or "Solved" on
  the color of the group.
- A right guess shows its color but not its label. A wrong guess never shows
  the odd card.
- The server builds the history from the guesses that it replays, so the
  history comes back after a reload.
- The guess history shows "Out of mistakes. Kept going:" before the first
  guess after the loss. The share grid has a line at the same place.

### Totals

The server records the totals of a puzzle one time, when a guess ends the
game: plays, solves, mistakes, and for each group how often it was solved and
in what order. A game that the player leaves does not count. A reload of a
finished game does not count again. The guesses after a loss never count.

## Local day

The day changes at the player's local midnight. keyfordle and keyforge-bingo
use the same `tz` cookie contract (mklv-ui `tz.js` and `localday`).

- `tz.js` writes `tz`, the IANA time zone of the browser, on each page load
  when it changed. Domain `keyforge.cards`, Path `/`, SameSite Lax, Secure,
  Max-Age 1 year, not HttpOnly. On `localhost` the cookie has no domain and
  no Secure.
- The server checks the name with `time.LoadLocation`. A missing cookie, a
  name over 64 characters, `Local` or an unknown name gives UTC. The binary
  embeds `time/tzdata`.
- `/`, the calendar, the next-day arrow and Random use the local day. The
  puzzle content, the storage, the totals and the preview images do not
  change with the zone.
- A day is playable when it has started somewhere on Earth: it is not after
  the date at UTC+14 now.
- Without the cookie, `/` shows the UTC day. If the script sets a new zone
  and the local day is not the day of the page, it loads `/` again, one time a
  day. A page of a given day never reloads or redirects.
- The day pages and the calendar send `Vary: Cookie`. The day pages also send
  `Cache-Control: no-cache`.

## Link preview

- `/og/d/YYYY-MM-DD.jpg` and `/og/p/<id>.jpg` draw a 1200x630 JPEG: the 16
  cards of the board in a 4x4 grid in the order that a player sees, with
  "Chains", the puzzle number, the day, "Find the 4 groups" and the 4 group
  colors. The look is the Chains preview of keyforge-ui (`kfpreview`), drawn
  by the mklv-ui `preview` package. The image never shows a label.
- `/` points `og:image` at the dated path of today, so a cached image never
  goes stale.
- The server fetches the 16 card images from the public bucket at the same
  time, with a timeout of 10 seconds.
- The server keeps 32 images in memory (least recently used first out) and
  sends them with `Cache-Control: public, max-age=31536000, immutable`.
- If a card image does not load, the image has the text only, is not cached,
  and has `max-age=300`. If the puzzle does not load, the server sends the
  Chains preview of keyforge-ui with `max-age=300`. A preview never answers
  500.

## Routes

| Route                   | Purpose                                              |
| ----------------------- | ---------------------------------------------------- |
| `GET /`                 | Today's puzzle                                       |
| `GET /d/{day}`          | The puzzle of a day (YYYY-MM-DD)                     |
| `GET /p/{id}`           | A stored random puzzle (no new ones)                 |
| `GET`, `POST /random`   | Redirect to a random day up to today                 |
| `POST /guess`           | Check the guesses (Datastar SSE)                     |
| `GET /calendar`         | One month of the calendar as HTML (mklv-ui `layout`) |
| `GET /og/d/{day}.jpg`   | The link preview image of a day                      |
| `GET /og/p/{id}.jpg`    | The preview image of a stored random puzzle          |
| `GET /og/*/{id}.png`    | A 301 to the JPEG of an old preview link             |
| `POST /api/feedback`    | Send feedback to Discord                             |
| `GET /static/*`         | The site files, the mklv-ui files and the themes     |
| `GET /favicon.svg`      | The key icon of the default theme                    |
| `GET /sitemap.xml`      | The sitemap: `/` only                                |
| `GET /health`           | Liveness, no database                                |
| Every other `GET`       | The 404 page in the page frame                       |

## Developing

```sh
mage ci:fix && mage ci:check # must print ALL GREEN
mage templ                   # after editing a .templ file
```

Run it against a local Postgres with `db/schema.hcl` applied:

```sh
docker run -d --name kfchains-pg -e POSTGRES_PASSWORD=chains -e POSTGRES_DB=chains \
  -p 127.0.0.1:55433:5432 postgres:17-alpine
docker exec kfchains-pg psql -U postgres -d chains -c 'CREATE SCHEMA keyforge_chains'
atlas schema apply \
  --url 'postgres://postgres:chains@127.0.0.1:55433/chains?sslmode=disable&search_path=keyforge_chains' \
  --to file://db/schema.hcl --auto-approve

echo '{"DATABASE_URL_TRANSACTION": "postgres://postgres:chains@127.0.0.1:55433/chains?sslmode=disable"}' > tmp/config.json
go run ./cmd/keyforge-chains -secrets tmp/config.json
```

Then open <http://localhost:8080>. Add `DISCORD_WEBHOOK` to the config file to
turn on the feedback form. Set `DATASET_URL` to read another dataset pointer.

The `internal/store` tests and `mage ui:check` need no database setup. Each
run starts a throwaway Postgres in Docker with `db/schema.hcl` applied, and
removes it at the end (project-standards `testdb`). Docker must run. Without
Docker the store tests skip.

Check the page in headless Chrome before you push a page change:

```sh
mage ui:check
```

It plays a won game and a lost game at a desk width and a phone width. The
screenshots go to `tmp/ui`.

Run the generator on the real dataset and print sample puzzles:

```sh
CHAINS_DATASET=path/to/dataset.json CHAINS_SAMPLES=50 go test ./internal/puzzle -run Sample -v
```

## License

Apache-2.0, with Datastar under the MIT License. See [LICENSE](LICENSE) and
[NOTICE](NOTICE).
