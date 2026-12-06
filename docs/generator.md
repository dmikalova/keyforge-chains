# The puzzle generator

The rules that `internal/category`, `internal/solver` and `internal/puzzle`
apply to make a puzzle. The vocabulary is in [../CONTEXT.md](../CONTEXT.md).
A stored puzzle never changes, so a change to these rules applies only to
the days that nobody opened yet.

## Puzzle shape

- A puzzle has 16 cards and 4 groups. Each group has 4 cards and 1 answer
  category.
- Each puzzle has one group of each tier: easy (yellow), medium (green),
  hard (blue) and very hard (purple).
- A puzzle has at most one group of each family.

## Families

`category.Families` is the list of the families and their home tiers.

- **Easy:** house, card type, shared title word, first letter, power, armor,
  has flavor text.
- **Medium:** trait, keyword, ability, power shape, Æmber bonus, Enhance
  icon, rules text, house and type, house and trait, type and keyword.
- **Hard:** first set, rarity, anomaly, title has a number, a color, an
  animal, a body part or a weapon, special card kind, rank or honorific,
  mutant half.
- **Very hard:** artist, alliteration, Leetspeak name, idiom, pun, names
  another card, title names a house, flavor quote with a speaker, printed in
  7+ sets, reprinted anomaly, connected cards, character in the art, printed
  in a set.

To add a family, add it to `category.Families` and give it a case in
`facts`. The solver then checks it on every new puzzle.

### Family notes

- **Shared title word.** A word that 5 or more distinct titles have
  (`MinTitleWord`). Stop words do not count. The stop words also leave out
  "de", "all", "one", "way", "call", "dr", "key", "keys" and "mega". Words
  that are also a house or a trait name (Dis, Mars, Thief, Witch, Knight,
  Imp) stay.
- **First letter.** The first character of the title as printed, folded
  ("Æ" is "A"). "The Grim Reaper" starts with "T". A title that starts with
  a digit, a bracket or a quote has no first letter. An answer needs 10 or
  more cards (`MinFirstLetter`).
- **Word lists.** The colors, animals, body parts, weapons, numbers,
  Leetspeak names, idioms, puns and characters are Go literals in
  `internal/category/words.go`. The lists leave out words with a second
  common sense, such as "seal" and "fly" (animals), "horn" (body parts) and
  "staff" (weapons). The number family uses any digit and these words: one
  to thirteen, twenty to fifty, hundred, thousand, million, zero, first,
  third, fourth and fifth. "Second" has a second sense, so it is not in the
  list.
- **Word match.** The generator splits a title on every character that is
  not a letter or a digit. "Æ" becomes "ae". A word also matches its plural
  with "s" or "es".
- **Leetspeak name.** A Leetspeak name has digits, so it is also in the
  number family. A puzzle with both groups fails the red herring limit.
- **Rules text.** Matches the card text without its reminder text, with word
  boundaries: "ready" does not match "already", "archive" matches
  "archives", "stun" matches "stunned". The keywords are not terms. "Move",
  "swap" and "unforge" are not terms. Each term has a test with 3 real cards
  that match and 3 that do not.
- **Rank or honorific.** The title starts with a rank word (Dr., Captain,
  Sir, Queen and others). "General Order 24" is not a person. Officer, Agent
  and Ambassador stay title words.
- **Power shape.** Big creatures (power 8 or more, `BigPower`) and power
  equal to armor.
- **Printed in 7+ sets.** `ReprintSets` is 7.
- **Printed in a set.** The card has any printing in the set, reprints
  included, so the Vault Masters sets count. The 4 answer cards show their
  printing from that set, so the set symbol is a small hint. The generator
  prefers a printing with an image that is not an anomaly or a maverick
  render, then one with the artist and the rarity of the default printing.
- **Compounds.** House and type ("Logos creatures"), house and trait
  ("Sanctum Humans") and type and keyword ("Creatures with Taunt"). A house
  and trait pair is never an answer when 90% or more of the trait's cards are
  in the house (`impliedShare`). A type and keyword pair needs 10 cards
  (`MinTypeKeyword`).
- **Connected cards.** They come from the "Always together", "Always with",
  "Always with another", "Always with one of" and "Always with others"
  threads: one card and its related cards, when the set has 4 or more cards.
  A known group has a name ("The Sins", "The Shards", "The Horsemen", "The
  Aeronauts", "The Z-Force kit"). Another group is
  `Cards that go together (<creature>)`. A group that only repeats a cycle title word is never an
  answer.
- **Menagerie packets.** The cards of each packet rule model of the dataset
  (`card.Packet`): the cards that count as evidence, and the member cards,
  which come with the packet but add nothing to its score. A trait feature
  names no card. A packet without a model, with a temporary name (Grey Monks,
  Shards), or with fewer than 4 cards is no category. The label is
  `Menagerie packet: <name>`. A packet group and a connected group are never
  in one puzzle: many packets repeat a deck rule.
- **Mutant half.** A More Mutation mutant title has 2 halves, and each half
  stands for a house: Dæmo and Fiend are Dis, Dino and Saurus are Saurian,
  Lyco and Beast are Untamed, Sacro and Knight are Sanctum, Techno and Bot
  are Logos, Umbra and Thief are Shadows, Xeno and Alien are Star Alliance.
  "Dino-Bot" is in "Mutants with a Saurian half" and "Mutants with a Logos
  half". Each house has about 11 mutants.
- **Character in the art.** A Go map in `internal/category/words.go`. To add
  a character, add its name and 4 or more titles as printed. A test checks
  every title against the dataset.
- **Anomaly.** The cards that exist only as anomalies. The rarities
  "Anomaly" and "Token Creature" are not rarity categories. Maverick is not a
  category.
- **Reference cards** (archon powers, prophecies, the tide) are in the pool
  of 1 puzzle in 10 (`referenceOdds`). They are never a category.

## The validity rule

This rule is the core of the generator.

- A group of 4 cards is valid if some category in the whole catalog covers
  all 4 cards. Every category counts, of any size.
- A candidate is good only if there is exactly one way to split its 16 cards
  into 4 valid groups.
- A puzzle has at most 1 red herring (`MaxHerrings`): over all 4 answers, at
  most 1 card matches an answer outside its own group. So an answer category
  matches 4 or 5 of the 16 cards (`MaxMatch`).
- `solver.Counter` counts the splits. It keeps the maximal masks of a board,
  indexes them by card, and makes the groups of the lowest free card only
  when the search gets there. It stops at the second split. There are
  2,627,625 ways to split 16 cards into 4 groups of 4, so the tests also
  check the solver against a full enumeration.

## Blocked pairs

Some families never share a puzzle (`blocked` in `internal/puzzle/generate.go`):

- Power shape and an exact power or armor group.
- "Printed in a set" and first set, printed in 7+ sets, rarity, artist or
  has flavor text. A shown reprint can have another rarity or artist, and the
  facts of a card do not follow the reprint.
- Has flavor text and flavor quote with a speaker.
- A compound and either of its parent families.

A word-list family of titles also never shares a puzzle with a trait of the
same meaning, as a trait or in a house and trait pair (`sameMeaningTraits` in
`internal/puzzle/meaning.go`). For example, "Title has an animal" never meets
Beast, Insect, Cat, Dragon, Dinosaur, Bird or Fish.

## Card pool

- The pool has all cards that have an image.
- A puzzle never has two cards with the same title. This removes the evil
  twin and the second house of one card.
- Each card has one fixed printing: the oldest printing that is not a
  maverick render. A card with an anomaly printing and a house printing shows
  its oldest house printing. The image, the set, the rarity and the artist
  come from the fixed printing. "First set" is the oldest set of the card
  overall.
- The puzzle row stores a copy of each card and the printing that it shows.

## Labels

The generator writes an exact label for each group in sentence case. A name
keeps its own case: house, trait and set names from the dataset labels,
artists, card titles, characters, keywords and rules terms. Examples:
"Power 3", "Opie is in the art", `Starts with "S"`, "Logos creatures",
"Printed in Vault Masters 2025", "Trait: AI". A title word label is
`_** Blaster` when the word ends all 4 titles, `Dark **_` when it starts all
4, and `Title has "Imp"` otherwise. Trait labels come from
`labels.traits` in the dataset. `TestLabel` has a label of each family.

## The search

1. Pick one family of each tier by weight. This is the family mix.
2. Search for 12 good candidates in the mix (`wantCandidates`). If the mix
   gives no candidate in 4,000 attempts (`familyAttempts`), pick a new mix.
3. Keep the candidate with the best score.

One generate call stops at 60,000 attempts or 4 seconds. If one search finds
no puzzle, the server runs up to 3 searches with new seeds
(`generateTries`).

### Weight

The weight of a family is 2 × the square root of its number of categories ×
the fourth root of its number of distinct cards, up to 12 (`maxWeight`).
`familyDamp` multiplies the weight of "Has flavor text" by 0.25, because
about 40% of the cards have flavor text.

### Tier bleed

A category keeps the tier of its family. An obscure or a famous category can
also be a group of the next tier (`internal/puzzle/bleed.go`). The group has
the color of the tier that it is used in. A bled-in category has half its
home weight in the other tier.

| Category                             | Rule                | Can also be |
| ------------------------------------ | ------------------- | ----------- |
| Trait                                | fewer than 15 cards | hard        |
| Keyword                              | fewer than 20 cards | hard        |
| Rules text                           | fewer than 40 cards | hard        |
| Enhance icon                         | fewer than 30 cards | hard        |
| House and trait                      | fewer than 12 cards | hard        |
| Printed in a main set (not VM)       | always              | hard        |
| Shards, Horsemen, Aeronauts, Z-Force | always              | hard        |
| Rarity: Special                      | always              | very hard   |
| Rank or honorific                    | always              | very hard   |
| First letter                         | fewer than 20 cards | medium      |
| Title word                           | 6 cards or fewer    | medium      |
| Has flavor text                      | always              | medium      |

### Score

- A card that matches one half of a compound answer adds 4, up to 2 cards.
  The generator plants these cards on purpose: for "Logos creatures", a
  Logos action or a Brobnar creature.
- A category that covers 3 cards of one group adds 1, up to 8.
- A group that a category of an easier tier also covers loses 6, because
  the group is then easier than its color. Another category that covers a
  whole group loses 1.
- A category with more than 400 cards (`broadSize`) is broad. A broad
  category counts for the validity rule, but not for the score.

### Cooldown

For day D, the server reads the stored puzzles of the 7 days before D
(`cooldownDays`). The generator avoids:

- every category of those puzzles;
- every family with one category that they used;
- every easy and very hard family of the 2 days before.

A day with no stored puzzle is not made for the cooldown. If nothing fits,
the generator makes the puzzle without the cooldown, and the log says so. A
random puzzle has no cooldown.

## Speed

The first view of a day makes its puzzle inside the request. There is no
generate-ahead job, because Cloud Run throttles the CPU outside a request.
So the search must be fast:

- Each category has a bitset of its cards, built once for each dataset load.
- Each title has a number, and an attempt keeps its picked titles in a short
  slice.
- The masks of a candidate are in a slice by category, with a list of the
  categories that it touched.

On 100 real days on a laptop, the p50 was 26 ms and the p95 166 ms
(2026-12-01, before "Has flavor text", which about doubles the time). The
p95 days use the full budget of 60,000 attempts. `TestGolden` compares 8
days of the fixture byte for byte.

## Measure

Print sample puzzles from the real dataset:

```sh
CHAINS_DATASET=path/to/dataset.json CHAINS_SAMPLES=50 go test ./internal/puzzle -run Sample -v
```

Measure the family frequency over 1,000 days with the cooldown:

```sh
CHAINS_DATASET=path/to/dataset.json CHAINS_FREQ=1000 CHAINS_COOLDOWN=1 go test ./internal/puzzle -run FamilyFrequency -v
```

Measure the speed:

```sh
CHAINS_DATASET=path/to/dataset.json go test ./internal/puzzle -run SpeedOnDataset -v
```
