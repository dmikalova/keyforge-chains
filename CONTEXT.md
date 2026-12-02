# Context

The vocabulary of this repository.

## Puzzle

16 cards and 4 groups. A daily puzzle has a day as its ID. A random puzzle
has an 8-letter ID and the URL `/p/<id>`.

## Day

From local midnight to local midnight. Day 1 is 2018-11-15, the KeyForge
release.
The puzzle number of a day is its day number.

## Group

4 cards and the answer category that they share. Each group has a label and
a tier.

## Tier

How hard a group is: easy (yellow), medium (green), hard (blue) or very hard
(purple). Each puzzle has one group of each tier.

## Family

A kind of category, such as house, power or artist. A puzzle has at most one
group of each family.

## Category

A set of cards that share one fact, such as "House: Dis". The catalog has
every category of the dataset.

## Valid group

4 cards that one category of the catalog covers.

## Split

A way to put the 16 cards into 4 valid groups. A good puzzle has exactly one
split.

## Red herring

A card of one group that also matches the answer category of another group.
A puzzle has at most 1 red herring over all its answers, so an answer
category matches 4 or 5 of the 16 cards.

## Entry

A card of the pool with its fixed printing.

## Reference card

An archon power, a prophecy or the tide. It can be in 1 in 10 puzzles and is
never a category.

## Guess

4 card positions that the player submits. The browser keeps the guesses; the
server replays them.

## Totals

The stats of all players for one puzzle: plays, solves, mistakes and the
solve order of each group.
