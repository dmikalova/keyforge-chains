// Package store keeps puzzles and their totals in Postgres.
//
// A day's puzzle is claimed with an insert that does nothing on conflict,
// then read back, so two Cloud Run instances cannot store two puzzles for one
// day.
package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// ErrNotFound means no puzzle has that ID.
var ErrNotFound = errors.New("no puzzle with that ID")

// ErrIDTaken means a new random puzzle drew an ID that is already in use.
var ErrIDTaken = errors.New("the puzzle ID is taken")

// Store is a connection pool plus the queries keyforge-chains needs.
type Store struct {
	pool *pgxpool.Pool
}

// Open connects to Postgres through Supabase's transaction pooler.
func Open(ctx context.Context, databaseURL string) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse the database URL: %w", err)
	}

	// Supabase's transaction pooler hands a different backend to each
	// statement, so a prepared statement cached on one is absent on the next.
	// The simple protocol sends the whole statement every time.
	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	cfg.ConnConfig.StatementCacheCapacity = 0
	cfg.ConnConfig.DescriptionCacheCapacity = 0

	// Cloud Run scales to zero and the pooler charges for idle connections.
	cfg.MaxConns = 4
	cfg.MaxConnIdleTime = time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect to the database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		return nil, fmt.Errorf("ping the database: %w", err)
	}

	return &Store{pool: pool}, nil
}

// Close releases the pool.
func (s *Store) Close() { s.pool.Close() }

// Puzzle returns the puzzle with id, or ErrNotFound.
func (s *Store) Puzzle(ctx context.Context, id string) (puzzle.Puzzle, error) {
	const query = `
		SELECT id, day, dataset, content, created_at
		FROM keyforge_chains.puzzles WHERE id = $1`

	var (
		p   puzzle.Puzzle
		day *time.Time
		raw []byte
	)

	err := s.pool.QueryRow(ctx, query, id).Scan(&p.ID, &day, &p.Dataset, &raw, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}

	if err != nil {
		return p, fmt.Errorf("read puzzle %s: %w", id, err)
	}

	if day != nil {
		p.Day = day.UTC()
	}

	if err := json.Unmarshal(raw, &p.Content); err != nil {
		return p, fmt.Errorf("parse puzzle %s: %w", id, err)
	}

	return p, p.Check()
}

const insertPuzzle = `
	INSERT INTO keyforge_chains.puzzles (id, day, dataset, content)
	VALUES ($1, $2::date, $3, $4::jsonb)
	ON CONFLICT DO NOTHING`

// ClaimDay returns the stored puzzle of a day. When the day has no puzzle
// yet, it stores c first. A concurrent claim is harmless: the insert that
// loses does nothing, and both callers read the winner's puzzle.
func (s *Store) ClaimDay(
	ctx context.Context,
	day time.Time,
	dataset string,
	c puzzle.Content,
) (puzzle.Puzzle, error) {
	id := day.Format(puzzle.DateLayout)

	raw, err := json.Marshal(c)
	if err != nil {
		return puzzle.Puzzle{}, err
	}

	if _, err := s.pool.Exec(ctx, insertPuzzle, id, id, dataset, string(raw)); err != nil {
		return puzzle.Puzzle{}, fmt.Errorf("store puzzle %s: %w", id, err)
	}

	// A separate statement, so its snapshot sees a row another instance
	// committed while the insert above waited on it.
	return s.Puzzle(ctx, id)
}

// CreateRandom stores a random puzzle. It returns ErrIDTaken if the ID is in
// use.
func (s *Store) CreateRandom(ctx context.Context, id, dataset string, c puzzle.Content) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}

	tag, err := s.pool.Exec(ctx, insertPuzzle, id, nil, dataset, string(raw))
	if err != nil {
		return fmt.Errorf("store puzzle %s: %w", id, err)
	}

	if tag.RowsAffected() != 1 {
		return ErrIDTaken
	}

	return nil
}

// Stats are the totals of all players for one puzzle.
type Stats struct {
	Plays    int
	Solves   int
	Mistakes int
	// GroupSolves counts how often each group was solved.
	GroupSolves [puzzle.Groups]int
	// GroupOrder counts how often group g was solved as the n-th group.
	GroupOrder [puzzle.Groups][puzzle.Groups]int
}

// Play is one finished game.
type Play struct {
	Won      bool
	Mistakes int
	// Solved are the solved group indexes in solve order.
	Solved []int
}

// Record adds a finished game to the totals of a puzzle and returns the new
// totals.
func (s *Store) Record(ctx context.Context, id string, p Play) (Stats, error) {
	const upsert = `
		INSERT INTO keyforge_chains.stats AS s
			(puzzle_id, plays, solves, mistakes, group_solves, group_order)
		VALUES ($1, 1, $2, $3, $4::integer[], $5::integer[])
		ON CONFLICT (puzzle_id) DO UPDATE SET
			plays = s.plays + 1,
			solves = s.solves + excluded.solves,
			mistakes = s.mistakes + excluded.mistakes,
			group_solves = ARRAY(
				SELECT a + b FROM unnest(s.group_solves, excluded.group_solves)
				WITH ORDINALITY AS t(a, b, i) ORDER BY i),
			group_order = ARRAY(
				SELECT a + b FROM unnest(s.group_order, excluded.group_order)
				WITH ORDINALITY AS t(a, b, i) ORDER BY i),
			updated_at = now()
		RETURNING plays, solves, mistakes, group_solves, group_order`

	solves := make([]int32, puzzle.Groups)
	order := make([]int32, puzzle.Groups*puzzle.Groups)

	for n, g := range p.Solved {
		if g < 0 || g >= puzzle.Groups || n >= puzzle.Groups {
			return Stats{}, fmt.Errorf("record puzzle %s: bad solved list %v", id, p.Solved)
		}

		solves[g] = 1
		order[g*puzzle.Groups+n] = 1
	}

	won := 0
	if p.Won {
		won = 1
	}

	row := s.pool.QueryRow(ctx, upsert, id, won, p.Mistakes, solves, order)

	st, err := scanStats(row)
	if err != nil {
		return st, fmt.Errorf("record puzzle %s: %w", id, err)
	}

	return st, nil
}

// Stats returns the totals of a puzzle. A puzzle that no one finished has
// zero totals.
func (s *Store) Stats(ctx context.Context, id string) (Stats, error) {
	const query = `
		SELECT plays, solves, mistakes, group_solves, group_order
		FROM keyforge_chains.stats WHERE puzzle_id = $1`

	st, err := scanStats(s.pool.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Stats{}, nil
	}

	if err != nil {
		return st, fmt.Errorf("read the stats of %s: %w", id, err)
	}

	return st, nil
}

func scanStats(row pgx.Row) (Stats, error) {
	var (
		st     Stats
		solves []int32
		order  []int32
	)

	if err := row.Scan(&st.Plays, &st.Solves, &st.Mistakes, &solves, &order); err != nil {
		return st, err
	}

	if len(solves) != puzzle.Groups || len(order) != puzzle.Groups*puzzle.Groups {
		return st, fmt.Errorf("stats have %d group solves and %d orders", len(solves), len(order))
	}

	for g := range puzzle.Groups {
		st.GroupSolves[g] = int(solves[g])
		for n := range puzzle.Groups {
			st.GroupOrder[g][n] = int(order[g*puzzle.Groups+n])
		}
	}

	return st, nil
}
