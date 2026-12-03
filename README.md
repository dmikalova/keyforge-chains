# keyforge-chains

KeyForge Chains at [chains.keyforge.cards](https://chains.keyforge.cards): a
daily puzzle like Connections. A player sees 16 KeyForge cards and sorts them
into 4 groups of 4.

The plan and the decisions are in [docs/plan.md](docs/plan.md).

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
site reads it again when it changes, so a new set needs no deploy.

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

Check the page in headless Chrome before you push a page change:

```sh
CHAINS_TEST_DATABASE_URL='postgres://postgres:chains@127.0.0.1:55433/chains?sslmode=disable' mage ui:check
```

It plays a won game and a lost game at a desk width and a phone width. The
screenshots go to `tmp/ui`. The `internal/store` tests use the same variable.

Run the generator on the real dataset and print sample puzzles:

```sh
CHAINS_DATASET=path/to/dataset.json CHAINS_SAMPLES=50 go test ./internal/puzzle -run Sample -v
```

## License

Apache-2.0, with Datastar under the MIT License. See [LICENSE](LICENSE) and
[NOTICE](NOTICE).
