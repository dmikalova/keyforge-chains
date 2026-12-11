# keyforge-chains

Conventions for this repository. The vocabulary is in `CONTEXT.md`. The
generator rules are in `docs/generator.md`, and the play rules are in the
README. The open work is in Notion, on the "Projects / KeyForge" page. Record
new open work there, not in a file in this repository.

## Validation

Each commit must build and pass `go build ./... && go test ./...` on its own,
and must pass the commit lint, before you push. Run `mage ci:check` after
you commit: it lints the commits that are not pushed yet. A body line must
not start with a word and a colon, because the commit lint reads it as a
footer.

Run `mage ci:fix && mage ci:check` before calling work done. It must print
`ALL GREEN`. The build step also fails when a `.templ` file changed without
`mage templ`.

Run `mage ui:check` before you push a change to a page, the CSS or
`chains.js`. It needs Chrome and `CHAINS_TEST_DATABASE_URL` (README.md). Look
at the screenshots in `tmp/ui`.

A local `mage ui:check` sends no request to a live site. Chrome sends each
request to a keyforge.cards host to the guard in `uicheck/liveguard.go`. The
guard answers a stub URL, such as `/api/view` of login, and blocks every
other live request. A blocked request fails the check. A signed-out page
sends no request to `/api/me` of login, and the check fails if it does. Add a
stub in `accountStubs` for a new live URL of a page.

## Package layout

| Path                  | Role                                                      |
| --------------------- | --------------------------------------------------------- |
| `cmd/keyforge-chains` | The Cloud Run entrypoint: load, connect, serve            |
| `internal/category`   | The families, the word lists and the category catalog     |
| `internal/solver`     | Counts the ways to split 16 cards into 4 valid groups     |
| `internal/puzzle`     | The puzzle model, the generator and the group labels      |
| `internal/game`       | Replays the guesses of a player                           |
| `internal/catalog`    | The dataset loader (`data/latest.json` pointer)           |
| `internal/store`      | The Postgres queries                                      |
| `internal/server`     | The routes                                                |
| `internal/web`        | templ pages, view models and the embedded static files    |
| `internal/og`         | The link preview image of a puzzle                        |
| `internal/config`     | Reading `/secrets/config.json` and validating it          |
| `uicheck`             | The browser checks of `mage ui:check` (its own Go module) |
| `db/schema.hcl`       | The Atlas schema that CI applies to Supabase              |

## Rules

- **A stored puzzle never changes.** The store keeps a copy of every card. Do
  not derive a puzzle from a seed or from the current dataset.
- **The database decides the day's puzzle.** A day is claimed with an insert
  that does nothing on conflict, then read back.
- **The answer never reaches the browser before the game ends.** The page
  sends card positions; the server replays the guesses. Do not put group data
  in the page, in a signal or in a data attribute of a playing game.
- **Every category counts for uniqueness.** A new family goes in
  `category.Families` and `facts`. The solver then checks it on every new
  puzzle.
- **Commit the generated templ code.** Run `mage templ` after editing a
  `.templ` file.
- **The frame and the themes come from keyforge-ui and mklv-ui.** Do not
  add a header, a footer, a dialog, a date control or a theme file here.
  `web.Site` gets them from `kfui.NewSite`. The date controls are
  `layout.DateNavBar` in the header middle. Change the house themes in
  keyforge-ui, and the components in mklv-ui.
- **Use theme roles for colors.** The tier colors are the only fixed colors.
  Check the page in dark and in light mode.
- **Keep the page script small and deferred.** `chains.js` holds the game
  helpers. The card views are mklv-ui `peek`: one `peek.Template` for each
  card, and the hover peek and the dialog of `peek.js`. They hold card facts
  only, never group data. `ui.js` of mklv-ui does the menu, the
  dialogs and the keys. `chains.js` sets `mklvCalendar.status`, so it comes
  before `calendar.js` in `Site.Scripts`.
- **A future day stays hidden.** A day is playable when it has started
  somewhere on Earth: the day is not after the date at UTC+14 now.
  `/d/<day>`, `/og/d/<day>.jpg` and `POST /guess` refuse a later day.
- **The day is local.** `/`, the calendar, the arrows and Random use the
  date in the zone of the `tz` cookie (UTC without it). `tz.js` and
  `localday` of mklv-ui write and read the cookie. They are shared with the
  other keyforge.cards sites: do not change the contract alone.
- **The preview images are JPEGs.** `/og/d/<day>.jpg` and `/og/p/<id>.jpg`
  have `og:image:type` `image/jpeg`. An old `.png` link gets a 301 to the
  JPEG. The `og:image` URL uses `web.SiteURL`, never the request host.
- **A page has one canonical URL.** The canonical link is `web.SiteURL` and
  the routed path. Do not use the request host. No query parameter selects
  the content, so the canonical URL has no query. `/` is `/`, `/d/<day>` and
  `/p/<id>` are their own canonical URL. The og:url uses the same value. An
  error page has no canonical link.
- **The crawler files come from mklv-ui.** `robots.txt` is the
  `mklv-ui/robots` policy with a `Sitemap:` line. `/sitemap.xml` lists only
  `/`. It has no `lastmod`, because no page has a real date of change.
- **`/health` never touches the database.**
- **The Discord webhook URL is a credential.** It never appears in a log or an
  error.

## Talking to Supabase

The connection string is the transaction pooler on port 6543. That pooler
hands a different backend to each statement, so prepared statements do not
survive. `internal/store` sets `pgx.QueryExecModeSimpleProtocol` and zeroes
both caches. Do not remove those lines.

Migrations run in CI, not at boot. CI finds `db/schema.hcl`, reads
`DATABASE_URL_SESSION` from the `keyforge-chains-config` secret and runs
`atlas schema apply` against the `keyforge_chains` schema. It refuses to drop.
