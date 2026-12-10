schema "keyforge_chains" {}

// One row per puzzle: a daily puzzle or a random puzzle. The row keeps a copy
// of the cards and the groups, so a later change to the card data does not
// change a puzzle.
table "puzzles" {
  schema = schema.keyforge_chains

  // The day as YYYY-MM-DD for a daily puzzle, or a random 8-letter ID.
  column "id" {
    type = text
    null = false
  }

  // The day of a daily puzzle. Null for a random puzzle.
  column "day" {
    type = date
    null = true
  }

  // The version of the card dataset that made the puzzle.
  column "dataset" {
    type = text
    null = false
  }

  // The 16 cards and the 4 groups (puzzle.Content as JSON).
  column "content" {
    type = jsonb
    null = false
  }

  column "created_at" {
    type    = timestamptz
    null    = false
    default = sql("now()")
  }

  primary_key {
    columns = [column.id]
  }

  index "puzzles_day_key" {
    unique  = true
    columns = [column.day]
  }

  check "puzzles_day_id" {
    expr = "day IS NULL OR id = to_char(day, 'YYYY-MM-DD')"
  }
}

// The totals of all players for one puzzle. A play counts when a game ends.
table "stats" {
  schema = schema.keyforge_chains

  column "puzzle_id" {
    type = text
    null = false
  }

  column "plays" {
    type    = integer
    null    = false
    default = 0
  }

  // The columns solves and group_solves are not in use: only a win ends a
  // game. Drop them by hand, then remove them here.
  column "solves" {
    type    = integer
    null    = false
    default = 0
  }

  // The sum of the mistakes of every play.
  column "mistakes" {
    type    = integer
    null    = false
    default = 0
  }

  column "group_solves" {
    type    = sql("integer[]")
    null    = false
    default = sql("'{0,0,0,0}'::integer[]")
  }

  // How often group g was solved as the n-th group: element 4g + n.
  column "group_order" {
    type = sql("integer[]")
    null = false
  }

  column "updated_at" {
    type    = timestamptz
    null    = false
    default = sql("now()")
  }

  primary_key {
    columns = [column.puzzle_id]
  }

  foreign_key "stats_puzzle_fk" {
    columns     = [column.puzzle_id]
    ref_columns = [table.puzzles.column.id]
    on_delete   = CASCADE
  }

  check "stats_group_solves_count" {
    expr = "cardinality(group_solves) = 4"
  }

  check "stats_group_order_count" {
    expr = "cardinality(group_order) = 16"
  }
}

// Feedback from the feedback form is not stored: it goes to Discord only.
