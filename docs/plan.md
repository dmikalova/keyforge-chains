# Plan: KeyForge Chains

KeyForge Chains is a daily puzzle at `chains.keyforge.cards`. The game is like
Connections. A player sees 16 KeyForge cards and sorts them into 4 groups of
1. Each group shares one category, for example "House: Dis" or "Power 3".

## Goals

- Show one shared puzzle each day. A new day starts at local midnight.
- Show every past day, back to 2018-11-15 (the KeyForge release). That day is
  puzzle #1.
- Let a player jump to a random day. (Until 2026-12-01, Random made a new
  puzzle at `/p/<id>`; those puzzles still open.)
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
  in `keyforge-gallery`.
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
- A puzzle has at most 1 red herring: over all 4 answer categories, at most
  1 card matches an answer outside its own group. So an answer category
  matches 4 or 5 of the 16 cards (`MaxMatch`, `MaxHerrings`).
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
- The first request for a day makes the puzzle for that day (see "Generate
  ahead and random days"). The insert does nothing on conflict, then the app reads the stored
  row.
- The random puzzles that `/p/<id>` stored before 2026-12-01 stay forever.
  No new ones are made.
- The `stats` table keeps totals for each puzzle: plays, solves, mistakes,
  and for each group how often it was solved and in what order.

## Routes

| Route                 | Purpose                                       |
| --------------------- | --------------------------------------------- |
| `GET /`               | The puzzle of today                           |
| `GET /d/{date}`       | The puzzle of a day, from 2018-11-15 to today |
| `GET /p/{id}`         | A stored random puzzle (no new ones)          |
| `GET`, `POST /random` | Redirect to a random day up to today          |
| `POST /guess`         | Check the guesses (Datastar SSE)              |
| `GET /calendar`       | One month of the calendar as HTML             |
| `GET /og/d/{day}.jpg` | The link preview image of a day               |
| `GET /og/p/{id}.jpg`  | The preview image of a stored random puzzle   |
| `POST /api/feedback`  | Send feedback to Discord                      |
| `GET /health`         | Liveness, no database                         |

## Play

- Tap a card to select it. Select up to 4 cards, then tap Submit.
- Shuffle changes the order of the cards. Deselect clears the selection.
- A player can make 4 mistakes. A guess with 3 correct cards shows "One
  away…".
- A solved group becomes a colored row with its label.
- After 4 mistakes, the player can keep guessing or show the answers (see
  "Keep going after the loss").
- Share copies an emoji grid with the puzzle number and the date.
- A long press (phone), a hover (desk) or the ⓘ button opens a zoom of the
  card. The zoom shows the large image, title, house, type, traits, power,
  armor, æmber, text, set, rarity and artist.
- After the puzzle ends, each card links to its page in the card gallery.
- Each card has its title as the image alt text. The image shows the name, so
  a tile has no caption.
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
   So a puzzle with a robot group and a number group fails the herring limit, and
   the generator rejects it.
8. **Word matching uses folded words.** The title is split on every
   character that is not a letter or a digit. Æ becomes "ae". A word also
   matches its plural with "s" or "es".
9. **Reference cards are in the pool for 1 in 10 puzzles.** The generator
   does not force one into the puzzle.
10. **The browser sends card positions (0 to 15), not card IDs.**
11. **The totals count a play when the game ends.** A started game that the
    player leaves does not count. A reload of a finished game does not count
    again.
12. **The rarities "Anomaly" and "Token Creature" are not rarity
    categories.** The anomaly family and the card type cover them.
13. **A category with more than 400 cards is broad.** Examples are "Type:
    Creature" and "Ability: Play". A broad category still counts for
    uniqueness. It does not count as a near miss, and it does not lower the
    score of a group that it also covers.
14. **The score.** A card that matches one half of a compound answer adds 4,
    up to 2 cards. Each other near miss adds 1, up to 8. Red herrings add
    nothing: a puzzle has at most 1 (see "Revisions").
    A group that a category of an easier tier also covers loses 6, because
    the group is then easier than its color. A robot group is always a number
    group, so that cover does not count.
15. **One family mix for each search.** A generate call picks one family of
    each tier first. It searches for 12 good candidates in that mix and keeps
    the best. If the mix gives no candidate in 4,000 attempts, the call picks
    a new mix. Without this rule, the best score favored the families that
    make red herrings easily, and anomaly, weapons and card types filled most
    puzzles.
16. **Weights.** Anomaly (21 cards) and robot names (15 cards) have half the
    weight of the other families, so their few cards do not repeat often.
17. **The limits of one generate call.** 60,000 attempts or 4 seconds. On
    the real dataset a call takes about 1,400 attempts and 10 ms.
18. **Title word labels.** The label is "___ Blaster" when the word ends all 4
    titles, "Dark ___" when it starts all 4, and `Title has "Imp"` otherwise.
19. **Number words.** The number family uses any digit and these words: one
    to thirteen, twenty to fifty, hundred, thousand, million, zero, first,
    third, fourth and fifth. "Second" has a second sense, so it is not in the
    list. "The Chosen One" counts.
20. **Word lists leave out words with a second common sense.** Examples are
    "seal" and "fly" for animals, "horn" for body parts and "staff" for
    weapons.
21. **The puzzle page caches each stored puzzle in memory**, up to 4,000
    puzzles. A stored puzzle never changes, so the cache is never stale.
22. **The first load of the card data runs before the server listens**, with
    a limit of 90 seconds. Without card data, a new puzzle answers 503.
23. **The share text uses the day URL** (`/d/2026-11-30`), not `/`, so an old
    share still opens the same puzzle.
24. **Each puzzle has its own link preview image.** See "Link preview".
    It replaced the keyforge.cards image on 2026-11-30.
25. **The header shows the key logo as the link to keyforge.cards**, then the
    site name. The footer has the theme picker, as on keyforge.cards.
26. **On a desk, a hover of 0.35 seconds shows a peek** of the card view next
    to the card. A click on the i button opens the card view in a dialog. On
    a phone, a long press of 0.45 seconds opens it. The card view is the
    shared one of mklv-ui `peek` (2026-12-04).
27. **A wrong guess keeps the selection**, as in Connections. A right guess
    clears it.
28. **`mage ui:check` reads the answers from the database.** Without `-db`,
    `uicheck` checks a deployed site: it opens a random day and makes 3
    guesses, which cannot end a game, so it adds no play to the totals.

## Local midnight (2026-12-02)

The shared puzzle of a day changes at the player's local midnight. The same
rule is in keyfordle and keyforge-bingo, so the cookie contract is the same
on the three sites.

- **The cookie.** `chains.js` writes `tz`, the IANA time zone of the browser
  (`Intl.DateTimeFormat().resolvedOptions().timeZone`), on each page load
  when it changed. Domain `keyforge.cards`, Path `/`, SameSite Lax, Secure,
  Max-Age 1 year, not HttpOnly. The value is the zone name without
  escaping, such as `Pacific/Kiritimati`. The server also accepts an
  escaped name (`url.PathUnescape`, which keeps the "+" of `Etc/GMT+5`), and
  the script compares the decoded value, so the sites do not rewrite the
  cookie in turns. On `localhost` the cookie has no domain and no Secure.
- **The server.** It reads `tz` and checks it with `time.LoadLocation`. A
  missing cookie, a name over 64 characters, `Local` or an unknown name
  gives UTC. The binary embeds `time/tzdata`, so the zones work in the
  distroless image.
- **What is local.** `/`, the calendar (its today mark and its last day),
  the next-day arrow and Random use the local today. Puzzle content,
  storage, totals and link preview images do not change.
- **Future days.** A day is playable when it has started somewhere on
  Earth: it is not after the date at UTC+14 now. `/d/<day>`,
  `/og/d/<day>.png` and `POST /guess` refuse a later day.
- **First visit.** Without the cookie, `/` shows the UTC day. The script
  sets the cookie. If it just set a new zone and the local day is not the
  day of the page, it loads `/` again, one time a day (a flag in
  `sessionStorage`). A page of a given day never reloads or redirects.
- **Caching.** The day pages and the calendar send `Vary: Cookie`, and the
  day pages also send `Cache-Control: no-cache`.
- **The browser.** Progress is stored by day already. The countdown to the
  next puzzle and the "new puzzle" banner now use local midnight.

## Keep going after the loss (2026-12-02)

The game follows KeyFordle here.

- After the 4th mistake the game is a loss, and the totals count it one
  time, with the groups that were found before it. The board stays.
- The page says "Out of mistakes after 4 tries." and offers "Continue?" and
  "Show answers". After "Continue?" it says "Still guessing. Your result
  counts as a miss." and keeps "Show answers".
- The player can keep guessing until every group is found. The server still
  checks each guess, so no answer reaches the browser before the end. The
  guesses after the loss never count in the totals, and a late solve is not
  a win: the result says "Solved after N mistakes" and "It counts as a
  miss."
- "Show answers" shows the groups that are left. The guesses made before it
  stay; no guess counts after it.
- The page shows the result, the totals and the gallery links (`data-over`)
  only when the board is fully shown: a win, a late solve or "Show answers".
- The guess history shows "Out of mistakes. Kept going:" before the first
  guess after the loss. The share grid has the line "(out of mistakes, kept
  going)" at the same place.
- The browser stores the two choices with the guesses. A game lost before
  this change has no stored choice; its status is "lost", so it opens with
  the answers shown, as it did then.
- A request can send up to 64 guesses, because a player who keeps going can
  make more than 4 mistakes.

## Fast generation (2026-12-01)

The first view of a day makes its puzzle inside the request, so the search
must be fast. The output does not change: `TestGolden` compares 8 days of the
fixture byte for byte, and `TestSpeedOnDataset` gives the same hash of 100
real days before and after.

- **Membership.** Each category has a bitset of its cards, built once for
  each dataset load. "Is this card in this category?" is one bit test, not a
  binary search.
- **Titles.** Each title has a number, and a try keeps its picked titles in a
  short slice, not a map.
- **Board masks.** The masks of a candidate are in a slice by category, with
  a list of the categories that it touched. A new candidate clears only
  those.
- **Split count.** `solver.Counter` keeps only the maximal masks of a board,
  indexes them by card, and makes the groups of the lowest free card only
  when the search gets there. It stops at the second split. A test compares
  it with `solver.Board` on 2,005 boards and 4 limits.

On 100 real days in a row, on a laptop:

| Measure | Before   | After  |
| ------- | -------- | ------ |
| p50     | 87 ms    | 26 ms  |
| p95     | 675 ms   | 166 ms |
| max     | 1,277 ms | 253 ms |

The p95 days are the days whose family mix uses the full search budget of
60,000 attempts. Each attempt now costs about 2.8 µs, and 99.8% of the
attempts that reach the check fail it because the board has a second split.
A p95 under 50 ms needs a smaller search budget, which changes the puzzles.

## Generate ahead and random days (2026-12-01, fourth batch)

- **No generate ahead.** The first view of a day makes its puzzle, inside
  that request. There is no Cloud Scheduler job and no `/internal/pregen`
  route. A short version of them ran on 2026-12-01 and was removed the same
  day, by the choice of the user.
- **Why no scheduler.** An instance usually stays warm, because a warmer
  calls it every 10 minutes. But Cloud Run throttles the CPU outside a
  request, so work in a goroutine after a response is not safe. So all work
  stays in the request, and the generator must be fast (see "Fast
  generation").
- **A future day stays hidden.** `/d/<day>`, `/og/d/<day>.png` and `POST
  /guess` refuse a day after today.
- **Random opens a random day.** `POST /random` redirects to `/d/<day>`, with
  each day from 2018-11-15 to today as likely. It makes no puzzle; a day that
  no one opened yet is made on its first view. The rate limit of the old
  random puzzles is gone, because the route makes nothing any more.

## Tier bleed and fair pairs (2026-12-01, third batch)

- **"Printed in" never shares a puzzle with Rarity or Artist.** A shown
  reprint can have another rarity or artist than the usual printing.
- **Same meaning.** A word-list family of titles never shares a puzzle with
  a trait of the same meaning, as a trait or in a house and trait pair
  (`sameMeaningTraits` in `internal/puzzle/meaning.go`):
  - Title has a weapon: Weapon.
  - Title has an animal: Beast, Insect, Cat, Dragon, Dinosaur, Bird, Fish.
  - Title has a body part: none yet.
  - Rank or honorific: Leader, Knight, Soldier.
- **Tier bleed.** A category keeps the tier of its family, but an obscure or
  a famous one can also be a group of the tier next to it
  (`internal/puzzle/bleed.go`). The group has the color of the tier that it
  is used in. The cutoffs:

  | Category                              | Rule                 | Can also be |
  | ------------------------------------- | -------------------- | ----------- |
  | Trait                                 | fewer than 15 cards  | hard        |
  | Keyword                               | fewer than 20 cards  | hard        |
  | Rules text                            | fewer than 40 cards  | hard        |
  | Enhance icon                          | fewer than 30 cards  | hard        |
  | House and trait                       | fewer than 12 cards  | hard        |
  | Printed in a main set (not VM)        | always               | hard        |
  | Shards, Horsemen, Aeronauts, Z-Force  | always               | hard        |
  | Rarity: Special                       | always               | very hard   |
  | Rank or honorific                     | always               | very hard   |
  | First letter                          | fewer than 20 cards  | medium      |
  | Title word                            | 6 cards or fewer     | medium      |

  The bled-in categories of a family are one more choice in the other tier,
  at half the weight. A family is in a puzzle once, in any tier. The
  cooldown and the blocks apply as before.
- **Weight.** A family's weight is now 2 × the square root of its number of
  categories × the fourth root of its number of cards, up to 12. The number
  of categories counts more, so Rarity (4 categories) and First set no
  longer take over the hard tier.

On 1,000 days with the cooldown, no family is above 18.5% of a tier, and
12.3% of the groups are bled in.

- Before: hard was set 27.8%, rarity 23.1%, special 12.0%, animal 7.2%,
  bodypart 6.6%, number 6.0%, weapon 5.4%, color 5.3%, rank 3.9%, anomaly
  2.7%.
- Easy: titleword 18.5%, house 18.1%, firstletter 17.9%, type 16.5%, power
  14.9%, armor 14.1%.
- Medium: ability 12.9%, keyword 12.5%, enhance 11.4%, rulesterm 10.8%,
  aember 10.6%, trait 10.6%, typekeyword 7.6%, housetype 7.5%, housetrait
  7.2%, powershape 4.3%, titleword 3.1%, firstletter 1.5%.
- Hard: set 13.4%, rarity 11.7%, special 8.2%, rulesterm 7.2%, trait 6.5%,
  printedin 5.9%, keyword 5.8%, enhance 5.7%, housetrait 5.4%, number 5.2%,
  weapon 4.2%, bodypart 4.2%, animal 3.9%, color 3.9%, anomaly 3.2%, rank
  2.8%, connected 2.8%.
- Very hard: artist 14.7%, connected 12.0%, printedin 11.1%, mentions 7.7%,
  flavorspeaker 7.1%, alliteration 7.0%, housetitle 5.9%, idiom 5.9%, pun
  5.7%, reprinted 5.6%, reprintedanomaly 5.0%, robot 4.8%, rarity 3.9%,
  character 2.2%, rank 1.4%.

### Has flavor text

- "Has flavor text" (easy, can bleed into medium) is the cards whose shown
  printing has flavor text. The catalog keeps one set of facts for a card, so
  the facts cannot follow a "Printed in" reprint. So "Has flavor text" never
  shares a puzzle with "Printed in". It also never shares one with "Flavor
  quote with a speaker".
- About 40% of the cards have flavor text. `familyDamp` in
  `internal/puzzle/bleed.go` multiplies its weight by 0.25, so it is rare:
  3.8% of easy groups and 0.7% of medium groups over 1,000 days.
- The category is big, so it adds many valid groups of 4 to every board, and
  more candidates have a second split. A puzzle now takes about 190 ms on a
  laptop, against about 80 ms before. Only the first view of a day and a new
  random puzzle pay it.

Family frequency over 1,000 days with the cooldown, with "Has flavor text":

- Easy: firstletter 19.7%, titleword 18.7%, house 17.5%, type 16.8%, power
  12.2%, armor 11.3%, hasflavor 3.8%.
- Medium: keyword 13.5%, enhance 12.9%, rulesterm 12.4%, ability 11.9%,
  aember 9.4%, trait 9.3%, housetype 7.2%, typekeyword 6.6%, housetrait
  6.4%, powershape 4.4%, firstletter 2.7%, titleword 2.6%, hasflavor 0.7%.
- Hard: set 15.0%, rarity 12.7%, rulesterm 7.4%, special 7.0%, keyword
  6.6%, enhance 6.3%, printedin 6.0%, number 4.9%, weapon 4.8%, trait 4.8%,
  bodypart 4.7%, animal 4.5%, anomaly 4.2%, housetrait 3.7%, color 3.5%,
  connected 2.0%, rank 1.9%.
- Very hard: artist 15.8%, printedin 10.6%, connected 10.6%, mentions 7.9%,
  alliteration 7.6%, pun 6.8%, housetitle 6.7%, idiom 6.0%, reprintedanomaly
  5.8%, reprinted 5.2%, flavorspeaker 4.8%, rarity 4.2%, robot 4.2%,
  character 2.4%, rank 1.4%.
- Bled-in groups: 12.1%.

## Revisions (2026-12-01, second batch)

- **Big categories are answers again.** A category with more than 400 cards,
  such as "Rules Text: Destroy" (534), can be an answer. `broadSize` only
  changes the score.
- **Printed in <set>** (very hard): the card has any printing in the set,
  reprints included, so the Vault Masters sets count. It never shares a
  puzzle with "First set" or "Printed in 7+ sets". The 4 answer cards of the
  group show their printing from that set, so the set symbol is a small
  hint. The generator prefers a printing with an image that is not an
  anomaly or a maverick render, then one with the artist and rarity of the
  default printing. The other cards keep their default printing. The puzzle
  stores the printing that it shows. A reprint can have another rarity than
  the default printing; the catalog keeps the default printing's facts.
- **Compound categories** (medium), each the cards in two categories:
  - House and type: "Logos creatures" (61 categories).
  - House and trait: "Sanctum Humans" (120). A pair is never an answer when
    90% or more of the trait's cards are in the house, such as "Brobnar
    Giants".
  - Type and keyword: "Creatures with Taunt" (40). A pair needs 10 cards to
    be an answer.

  A compound never shares a puzzle with a group of either parent family.
  A group that a parent covers is not "easier than its tier" for the score.
- **Near misses for a compound answer.** The generator puts 1 or 2 cards in
  other groups that match exactly one half: for "Logos creatures", a Logos
  action or a Brobnar creature. They are not red herrings. Each adds 4 to
  the score, up to 2.
- **At most 1 red herring a puzzle.** Over the 4 answer categories, at most 1
  card matches an answer outside its own group. The generator plants that
  card on purpose in at most 1 group, and its other picks leave out cards of
  the other answers.
- **No simple near misses** (power plus or minus 1, art studios).
- **Labels are in sentence case.** Only the first letter is a capital. A name
  keeps its own case: house, trait and set names from the dataset labels,
  artists, card titles, characters, keywords and rules terms. Examples:
  "Opie is in the art", `Starts with "S"`, "Rules text: Ready", "Logos
  creatures", "Creatures with Taunt", "Printed in Vault Masters 2025", "___
  Key", "Trait: AI". This replaces the rule of a762d48, which made every word
  a capital. `TestLabel` has a label of each family.

On 320 sample puzzles: a compound group is in 19.1% of puzzles. A puzzle has
0.13 red herrings and 0.66 compound near misses on average (3.5 in a puzzle
with a compound group). A search takes about 6,300 attempts, about 70 ms.

Family frequency over 1,000 days with the cooldown:

- Easy: titleword 18.9%, firstletter 18.7%, house 18.1%, type 16.5%, armor
  14.2%, power 13.6%.
- Medium: ability 13.4%, enhance 12.2%, rulesterm 12.2%, keyword 12.2%,
  aember 11.3%, trait 10.6%, typekeyword 8.5%, housetrait 7.4%, housetype
  6.9%, powershape 5.3%.
- Hard: set 27.8%, rarity 23.1%, special 12.0%, animal 7.2%, bodypart 6.6%,
  number 6.0%, weapon 5.4%, color 5.3%, rank 3.9%, anomaly 2.7%.
- Very hard: artist 15.2%, connected 13.9%, printedin 11.8%, mentions 8.4%,
  flavorspeaker 8.4%, reprinted 7.1%, alliteration 7.1%, pun 6.8%, idiom
  6.7%, housetitle 5.5%, robot 3.8%, reprintedanomaly 3.7%, character 1.6%.

## New families and the family spread (2026-12-01)

The counts are categories with 4 or more cards on dataset 21f1de76bec9.

| Family                         | Tier      | Categories                                   |
| ------------------------------ | --------- | -------------------------------------------- |
| Starts with (first letter)     | Easy      | 26 (answers need 10+ cards: 22)              |
| Power, Armor (exact)           | Easy      | moved from medium                            |
| Enhance icon                   | Medium    | 5 (Æmber 24, Capture 40, Damage 35, …)       |
| Rules text                     | Medium    | 22                                           |
| Power shape                    | Medium    | 2 (Big creatures 8+: 80, Power = armor: 12)  |
| Special card kind              | Hard      | 5 (Token 58, Evil twin 49, Skybeast 23, …)   |
| Rank or honorific              | Hard      | 1 (48 cards)                                 |
| Names another card             | Very hard | 1 (205)                                      |
| Title names a house            | Very hard | 1 (29)                                       |
| Flavor quote with a speaker    | Very hard | 1 (178)                                      |
| Printed in 7+ sets             | Very hard | 1 (177)                                      |
| Reprinted anomaly              | Very hard | 1 (14)                                       |
| Connected cards                | Very hard | 11                                           |
| Character in the art           | Very hard | 1 (Opie, 4)                                  |

- **All families count for uniqueness.** A category of any size can be an
  answer (see "Revisions").
- **Rules text** matches the card text without its reminder text, with word
  boundaries: "ready" does not match "already", "archive" matches
  "archives", "stun" matches "stunned", and "neighbor" matches
  "neighboring". The keywords are not terms. "Move", "swap" and "unforge"
  are not terms. Each term has a test with 3 real cards that match and 3
  that do not.
- **Rank or honorific**: the title starts with a rank word (Dr., Captain,
  Sir, Queen and others). "General Order 24" is not a person, so it is left
  out. Officer, Agent and Ambassador stay title words.
- **Printed in 7+ sets**: 7 sets give 177 cards (6 sets give 306).
- **Connected cards** come from the "Always together", "Always with",
  "Always with another", "Always with one of" and "Always with others"
  threads: one card and its related cards, as a set, when the set has 4 or
  more cards. A known group has a name ("The Sins", "The Shards", "The
  Horsemen", "The Aeronauts", "The Z-Force kit"). Another group is "Cards that
  go together (<creature>)". A group that only repeats a cycle title word
  (Blasters, Brews, Banes, Ambassadors, Plants, Monuments, mutants) is never
  an answer.
- **Power shape** is its own medium family. A puzzle never has a power shape
  group with an exact power or armor group.
- **Starts with** uses the first character of the title as printed, folded
  ("Æ" is "A"). "The Grim Reaper" starts with "T". A title that starts with a
  digit, a bracket or a quote has no first letter.
- **Character in the art** is a Go map in `internal/category/words.go`. To
  add a character, add its name and 4 or more titles as printed. The
  hand-list test checks every title against the dataset. The label is
  "<Name> is in the art".
- **Robot names** are now "Leetspeak name".

### Reprinted anomalies

- A card with an anomaly printing and a house printing shows its oldest house
  printing, so the board never shows the lightning border. The art is the
  same: Opie is in both printings of Timequake.
- "Anomaly" is now the 7 cards that exist only as anomalies. 7 cards are
  enough for a group with its red herring.
- "First set" is still the oldest set of the card overall, so Orb of Wonder
  is "First set: World's Collide". The zoom shows the first set when it is not
  the set on the card.
- Stored puzzles keep their printings.

### Weights and the cooldown

- **Weight.** The generator picks a family of each tier by weight: the square
  root of its number of answer categories times the square root of its
  number of distinct cards, up to 16. So a family with one category and few
  cards (Leetspeak name, Reprinted anomaly) comes up seldom, and Artist does
  not take over.
- **Cooldown.** For day D, the server reads the stored puzzles of the 7 days
  before D. The generator avoids:
  - every category of those puzzles;
  - every family with one category that they used;
  - every easy and very hard family of the 2 days before.

  A day with no stored puzzle is not made for this. If nothing fits, the
  generator makes the puzzle without the cooldown, and the log says so.
  Random puzzles have no cooldown.
- **Retries.** If one search finds no puzzle, the server runs up to 3 searches
  with new seeds. On the made-up test dataset one search failed in CI; on the
  real dataset a search takes about 1,400 attempts.

### Family frequency over 1,000 puzzles

Before (the code before this batch):

- Easy: titleword 34.4%, type 33.2%, house 32.4%.
- Medium: keyword 18.6%, armor 17.3%, trait 16.5%, ability 16.2%, power
  15.9%, aember 15.5%.
- Hard: rarity 14.7%, color 14.0%, bodypart 13.4%, animal 13.2%, set 13.0%,
  weapon 12.4%, number 12.4%, anomaly 6.9%.
- Very hard: artist 25.0%, idiom 23.9%, alliteration 21.5%, pun 21.3%,
  robot 8.3%.

After, as days in a row with the cooldown:

- Easy: titleword 18.1%, firstletter 17.9%, house 17.1%, type 16.2%, armor
  15.7%, power 15.0%.
- Medium: keyword 17.3%, ability 17.0%, enhance 16.8%, trait 15.1%, rulesterm
  15.0%, aember 11.6%, powershape 7.2%.
- Hard: set 27.5%, rarity 20.8%, special 13.1%, animal 6.9%, number 6.3%,
  rank 5.9%, bodypart 5.7%, weapon 5.6%, color 5.6%, anomaly 2.6%.
- Very hard: artist 18.1%, connected 16.3%, mentions 9.4%, flavorspeaker
  8.7%, reprinted 8.3%, alliteration 8.2%, idiom 7.6%, pun 6.9%, housetitle
  6.2%, reprintedanomaly 5.4%, robot 4.9%.

Before, 2,349 groups repeated a category of the 7 days before. After, none
did. Run `CHAINS_DATASET=<file> CHAINS_FREQ=1000 CHAINS_COOLDOWN=1 go test
./internal/puzzle -run FamilyFrequency -v` to measure again.

## Category clean-up (2026-12-01)

- The shared title words leave out "de", "all", "one", "way" and "call"
  (filler), "dr", "key" and "keys" (they make a bad label), and "mega" (it
  only repeats the mega creatures). They are in the stop words, so they also
  do not count in an alliteration. Words that are also a house or a trait
  name (Dis, Mars, Thief, Witch, Knight, Imp) stay.
- On dataset 13cb96bca8b4 the title word family went from 81 to 73
  categories with 4 or more cards.
- A shared title word shows as a title prints it, with a capital first
  letter: "___ Key", never "key".
- Labels were Title Case from a762d48 until the sentence case of the second
  batch (see "Revisions").
- Trait labels come from `labels.traits` in the dataset, as houses and types
  do, with a capital first letter when the dataset has no entry. So the data
  fixes a name such as "AI", and Chains needs no code change.
- A stored puzzle keeps its old labels.

## Guess history

- Under the board, the page lists the guesses of the player, oldest first.
  Each row has the 4 cards as small images and a result: "One away",
  "Wrong", or "Solved" on the color of the group.
- A right guess shows its color but not its label. The solved row above
  already shows the label.
- A wrong guess never shows which card was the odd one out.
- The server builds the history from the guesses that it replays, so the
  history comes back after a reload and shows on a finished game.
- The rows use small card images, not title chips. At 390px, 4 images of
  2.6rem and the result fit on one line, and the images match the cards on
  the board. A tap on an image opens its zoom.
- The help says: "One away" means 3 of your 4 cards are in the same group.

## Hover zoom after a guess

- The listeners were always on `document`, so a guess patch did not remove
  them. The cause was the lookup of the card: a card in a solved row had no
  `data-pos`, so the hover found no zoom. A hover that started on a board
  card that a patch then replaced also measured a removed node.
- Every card button (board, solved row, history) now has `data-pos`. The
  peek finds the card by its position, and finds the board card again if a
  patch replaced it.
- `mage ui:check` checks the hover, the long press and the i button at the
  start, after a wrong guess, after a right guess, and on a solved row.
- 2026-12-04: the card views are mklv-ui `peek`. The arrow keys and a swipe
  step through the cards in the dialog, in screen order. The checks also
  cover the solved rows and the guess history after the game ends.

## Link preview

- `/og/d/YYYY-MM-DD.jpg` and `/og/p/<id>.jpg` render a 1200x630 JPEG: the 16
  cards of the board in a 4×4 grid, with "Chains", the puzzle number, the
  day, "Find the 4 groups" and the 4 group colors. The look is the Chains preview of keyforge-ui
  (`kfpreview`), drawn by the mklv-ui `preview` package.
- The grid is the board in the order that a player sees it. The image never
  shows a label. So the image gives nothing away, and one URL always gives
  the same image.
- The page head points `og:image` and `twitter:image` at the image of its
  puzzle. `/` points at the dated path of today, so a cached image never goes
  stale.
- The title uses TeutonFett (a TTF in keyforge-ui), and the text uses Inter
  (the mklv-ui default).
- The colors are the default keyforge.cards theme. A crawler has no theme
  cookie.
- The server fetches the 16 card images from the public bucket at the same
  time, with a timeout of 10 seconds, and decodes the WebP with
  `golang.org/x/image/webp`.
- An image with its cards is cached in memory (32 images, least recently
  used first out) and sent with `Cache-Control: public, max-age=31536000,
  immutable`.
- If a card image does not load, the image has the text only. It is not
  cached and has `max-age=300`. If the puzzle does not load, the server sends
  the Chains preview of keyforge-ui with `max-age=300`. A preview never answers 500.
- A cold render takes about 0.2 to 0.3 seconds on a laptop, most of it the
  image fetch. Only crawlers pay it.

## Known gaps

- The rarity symbol is small on a phone. Rarity groups are hard to see
  without the zoom.
- The word lists are hand-made. Report a wrong word with the Feedback
  button.
- There is no streak and no history of the player across devices.

## Shared UI (2026-12-03)

Done:

- The page uses the shared frame of keyforge-ui and mklv-ui. The header has
  the key, the KeyForge logo, Chains, the date controls and the menu. The
  footer is gone. Its Ghost Galaxy notice is in the About dialog.
- The date controls are `[‹] [calendar] [›] [Today] [Random]` in the header.
  Today is always there, and it is off on today's page. The calendar colors
  each day from `chains:<day>` through `mklvCalendar.status`.
- `?` opens How to play. `←` and `→` go one day. `r` goes to a random day.
- The site uses `static`, `robots`, `ratelimit`, `localday`, `tz.js`,
  `feedback` and `icons` of mklv-ui. The local copies are gone.
- The preview image is a JPEG of about 100 KB, not a PNG of about 500 KB.
  `og:image` uses the production host. The card links go to
  `gallery.keyforge.cards/card/<id>`, which search engines can read.
- A past day has its date in its title and description.

- The link preview images use the shared preview generator.

## Later

- Mechanics categories from the vex mechanics data.
- Accounts and synced progress, through the Go login service.
