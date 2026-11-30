package store_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/fixture"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/store"
)

// The store tests need a Postgres with db/schema.hcl applied. They run when
// CHAINS_TEST_DATABASE_URL names one; README.md says how to start one.
func open(t *testing.T) *store.Store {
	t.Helper()

	url := os.Getenv("CHAINS_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("CHAINS_TEST_DATABASE_URL is not set")
	}

	s, err := store.Open(context.Background(), url)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	t.Cleanup(s.Close)

	return s
}

func content(t *testing.T, seed uint64) puzzle.Content {
	t.Helper()

	gen := puzzle.NewGenerator(category.Build(fixture.Dataset(1)))

	c, _, err := gen.Generate(rand.New(rand.NewPCG(seed, seed)))
	if err != nil {
		t.Fatal(err)
	}

	return c
}

func TestClaimDayKeepsTheFirstPuzzle(t *testing.T) {
	s := open(t)
	ctx := context.Background()

	// A day far in the future, so a test run never meets a real day.
	day := time.Date(2999, time.Month(1+rand.IntN(12)), 1+rand.IntN(28), 0, 0, 0, 0, time.UTC)

	a, err := s.ClaimDay(ctx, day, "v1", content(t, 1))
	if err != nil {
		t.Fatal(err)
	}

	b, err := s.ClaimDay(ctx, day, "v2", content(t, 2))
	if err != nil {
		t.Fatal(err)
	}

	if a.Dataset != b.Dataset || !reflect.DeepEqual(a.Cards, b.Cards) || !b.Day.Equal(day) ||
		b.Number() == 0 {
		t.Errorf("the second claim changed the puzzle: %s %s", a.Dataset, b.Dataset)
	}
}

func TestRandomAndStats(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	id := puzzle.NewID()
	c := content(t, 3)

	if err := s.CreateRandom(ctx, id, "v1", c); err != nil {
		t.Fatal(err)
	}

	if err := s.CreateRandom(ctx, id, "v1", c); !errors.Is(err, store.ErrIDTaken) {
		t.Errorf("a second insert = %v, want ErrIDTaken", err)
	}

	p, err := s.Puzzle(ctx, id)
	if err != nil || p.Daily() || !reflect.DeepEqual(p.Cards, c.Cards) || p.Groups != c.Groups {
		t.Fatalf("Puzzle = %+v, %v", p.ID, err)
	}

	if _, err := s.Puzzle(ctx, puzzle.NewID()); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("an unknown ID = %v", err)
	}

	st, err := s.Stats(ctx, id)
	if err != nil || st.Plays != 0 {
		t.Fatalf("Stats before a play = %+v, %v", st, err)
	}

	if _, err := s.Record(
		ctx,
		id,
		store.Play{Won: true, Mistakes: 1, Solved: []int{2, 0, 1, 3}},
	); err != nil {
		t.Fatal(err)
	}

	st, err = s.Record(ctx, id, store.Play{Mistakes: 4, Solved: []int{2}})
	if err != nil {
		t.Fatal(err)
	}

	if st.Plays != 2 || st.Solves != 1 || st.Mistakes != 5 {
		t.Errorf("totals = %+v", st)
	}

	if st.GroupSolves != [4]int{1, 1, 2, 1} || st.GroupOrder[2][0] != 2 ||
		st.GroupOrder[0][1] != 1 {
		t.Errorf("group totals = %v %v", st.GroupSolves, st.GroupOrder)
	}

	if _, err := s.Record(ctx, id, store.Play{Solved: []int{7}}); err == nil {
		t.Error("a bad group index was recorded")
	}
}
