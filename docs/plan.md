# Plan: KeyForge Chains

KeyForge Chains is a daily puzzle at `chains.keyforge.cards`. The game is like
Connections. A player sees 16 KeyForge cards and sorts them into 4 groups of
1. Each group shares one category, for example "House: Dis" or "Power 3".

## Goals

- Show one shared puzzle each day. A new day starts at 00:00 UTC.
- Show every past day, back to 2018-11-15 (the KeyForge release). That day is
  puzzle #1.
- Let a player make a random puzzle that has a shareable URL.
- Check each guess on the server. Do not send the answer to the browser
  before the player finishes.
- Keep the progress of the player on the device. There are no accounts.
- Show the totals of all players after a player finishes.
- Collect feedback through a Discord webhook.

## Stack

- Go, templ and Datastar, as in `keyforge-bingo` (project-standards: new
  services use this stack).
- Postgres schema `keyforge_chains` on the mklv Supabase project. Atlas
  applies `db/schema.hcl` in CI.
- Cloud Run through the `cloud-run-app` module, with the same layout as
  `keyforge-bingo`.
- The card data comes from the keyforge-data dataset in the public bucket.
  The loader reads `data/latest.json` and reads it again when it changes, as
  in `gallery.keyforge.cards`.
- The color roles come from the mklv-ui themes of `keyforge.cards`.

## Puzzles

- A puzzle has 16 cards and 4 groups. Each group has 4 cards and 1 answer
  category.
- Each puzzle has one group from each tier:

| Tier      | Color  | Families                                                         |
| --------- | ------ | ---------------------------------------------------------------- |
| Easy      | Yellow | House, card type, shared title word                              |
| Medium    | Green  | Trait, keyword, ability, power, armor, æmber bonus               |
| Hard      | Blue   | First set, rarity, anomaly, wordplay (see below)                 |
| Very hard | Purple | Artist, alliteration, robot name, idiom, pun                     |

- A puzzle has at most one group from each family.
- The hard wordplay families are: the title has a number, a color, an animal,
  a body part or a weapon.
- A shared title word is a word that 5 or more distinct titles have. Stop
  words do not count.
- The word lists (colors, animals, body parts, weapons, numbers, robot names,
  idioms, puns) are Go literals in `internal/category`.
- Mechanics categories come later. A new family is one more entry in the
  family table of `internal/category`.

## The validity rule

This rule is the core of the generator.

- A group of 4 cards is valid if some category in the whole catalog covers
  all 4 cards.
- A candidate puzzle is good only if there is exactly one way to split its 16
  cards into 4 valid groups.
- Each answer category can match at most 6 of the 16 cards: the 4 answers and
  up to 2 red herrings.
- The solver in `internal/solver` counts the splits. It lists every valid
  group of 4, then counts the exact covers with a search that always takes the
  lowest free card first. There are 2,627,625 ways to split 16 cards into 4
  groups of 4, so the tests also check the solver against a full enumeration.
- The generator picks red herrings on purpose. It gives a higher score to a
  candidate that has more near misses: categories that cover 3 cards of one
  group and some other cards.

## Card pool

- The pool has all cards that have an image.
- Reference cards (archon powers, prophecies, the tide) can be in about 1 in
  10 puzzles. They are never a category.
- A puzzle never has two cards with the same title. This removes the evil
  twin and the second house of one card.
- Each card has one fixed printing: the oldest printing that is not a
  maverick render. The image, the set, the rarity and the artist come from
  that printing.
- The puzzle row stores a copy of each card. A later change to the dataset
  does not change a stored puzzle.

## Group labels

The generator writes an exact label for each group, for example "Power 3",
"Artist: Gabriel Rubio", "Title has a color" or "___ Blaster".

## Storage

- Postgres stores every puzzle: the 16 cards, the 4 groups and the dataset
  version.
- The first request for a day makes the puzzle for that day. The insert does
  nothing on conflict, then the app reads the stored row. No cron job is
  necessary.
- A random puzzle gets a short ID when someone makes it. Random puzzles stay
  forever.
- A rate limit per IP address applies to random puzzles.
- The `stats` table keeps totals for each puzzle: plays, solves, mistakes,
  and for each group how often it was solved and in what order.

## Routes

| Route                | Purpose                                         |
| -------------------- | ----------------------------------------------- |
| `GET /`              | The puzzle of today                             |
| `GET /d/{date}`      | The puzzle of a day, from 2018-11-15 to today   |
| `GET /p/{id}`        | A random puzzle                                 |
| `POST /random`       | Make a random puzzle, then redirect to it       |
| `POST /guess`        | Check the guesses (Datastar SSE)                |
| `GET /calendar`      | One month of the day picker (Datastar SSE)      |
| `POST /api/feedback` | Send feedback to Discord                        |
| `GET /health`        | Liveness, no database                           |

## Play

- Tap a card to select it. Select up to 4 cards, then tap Submit.
- Shuffle changes the order of the cards. Deselect clears the selection.
- A player can make 4 mistakes. A guess with 3 correct cards shows "One
  away…".
- A solved group becomes a colored row with its label.
- After 4 mistakes, the page shows the groups that are not solved.
- Share copies an emoji grid with the puzzle number and the date.
- A long press (phone), a hover (desk) or the ⓘ button opens a zoom of the
  card. The zoom shows the large image, title, house, type, traits, power,
  armor, æmber, text, set, rarity and artist.
- After the puzzle ends, each card links to its page in the card gallery.
- Each card has its title as the image alt text and as a caption.
- At phone width (390px), the 16 cards are a 4x4 grid without a horizontal
  scroll.

## Progress

- The browser stores the guesses in `localStorage`, keyed by puzzle ID.
- The server checks every guess. The browser sends all of its guesses each
  time, and the server replays them. The server keeps no progress.
- The server records the totals of a puzzle one time, when a guess ends the
  game.

## Feedback

- The Feedback button posts to `DISCORD_WEBHOOK`, as in the card gallery and
  KeyFordle. The message has the puzzle date or ID.

## Decisions made overnight

The user was asleep. These decisions were made without a question.

1. **No Tailwind build.** `keyforge-bingo` uses plain CSS with no Tailwind
   build step. Chains does the same. The CSS uses the mklv-ui color roles
   (`--surface`, `--primary` and the others).
2. **The theme files are a copy.** `mage theme` builds
   `static/css/theme.css` and `static/js/theme.js` from `theme/themes.json`,
   a copy of the `keyforge.cards` themes. The cookie is on `keyforge.cards`,
   so the theme choice is shared with the other sites.
3. **Day URLs are `/d/YYYY-MM-DD`.** The puzzle number is the number of days
   since 2018-11-15, plus 1.
4. **The fixed printing is the oldest printing that is not a maverick
   render.** "First set" is the set of the oldest printing of the card.
5. **Rarity, artist and anomaly use the fixed printing.**
6. **Maverick is not a category.** Only 2 cards have a maverick printing.
   The "special" family has only "Anomaly".
7. **Robot names are in the number category too.** A robot name has digits.
   So a puzzle with a robot group and a number group fails the cap of 6, and
   the generator rejects it.
8. **Word matching uses folded words.** The title is split on every
   character that is not a letter or a digit. Æ becomes "ae". A word also
   matches its plural with "s" or "es".
9. **Reference cards are in the pool for 1 in 10 puzzles.** The generator
   does not force one into the puzzle.
10. **The browser sends card positions (0 to 15), not card IDs.**
11. **The totals count a play when the game ends.** A started game that the
    player leaves does not count.

## Later

- Mechanics categories from the vex mechanics data.
- Accounts and synced progress, through the login service.
