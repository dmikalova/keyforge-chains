package puzzle

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/solver"
)

// TestSampleDataset runs the generator on a real dataset. It runs when
// CHAINS_DATASET names a dataset file, and CHAINS_SAMPLES sets how many
// puzzles it makes. With -v it prints each puzzle.
func TestSampleDataset(t *testing.T) {
	path := os.Getenv("CHAINS_DATASET")
	if path == "" {
		t.Skip("CHAINS_DATASET is not set")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var ds card.Dataset
	if err := json.Unmarshal(raw, &ds); err != nil {
		t.Fatal(err)
	}

	cat := category.Build(&ds)
	gen := NewGenerator(cat)

	n := 20
	if s := os.Getenv("CHAINS_SAMPLES"); s != "" {
		_, _ = fmt.Sscan(s, &n)
	}

	families := map[category.Family]int{}
	herrings, nearMisses, compounds := 0, 0, 0
	attempts := 0

	for seed := range n {
		rng := rand.New(rand.NewPCG(uint64(seed), 7))

		c, rep, err := gen.Generate(rng)
		if err != nil {
			t.Fatalf("seed %d: %v (%+v)", seed, err, rep)
		}

		attempts += rep.Attempts

		if err := c.Check(); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}

		checkUnique(t, cat, &c)

		var b strings.Builder

		fmt.Fprintf(
			&b,
			"seed %d: attempts %d, candidates %d, score %d, herrings %d, near misses %d, refs %v\n",
			seed,
			rep.Attempts,
			rep.Candidates,
			rep.Score,
			rep.Herrings,
			rep.NearMisses,
			rep.References,
		)

		herrings += rep.Herrings
		nearMisses += rep.NearMisses
		marks := cardMarks(cat, &c)

		for _, gr := range c.Groups {
			families[gr.Family]++

			if gr.Family == category.HouseType || gr.Family == category.HouseTrait ||
				gr.Family == category.TypeKeyword {
				compounds++
			}

			var names []string
			for _, p := range gr.Cards {
				names = append(names, c.Cards[p].Title+marks[p])
			}

			fmt.Fprintf(
				&b,
				"  %-9s %-34s %s\n",
				gr.Tier.Color(),
				gr.Label,
				strings.Join(names, " | "),
			)
		}

		t.Log(b.String())
	}

	t.Logf("mean attempts %d, families %v", attempts/n, families)
	t.Logf(
		"compound groups in %.1f%% of puzzles, herrings %.2f and compound near misses %.2f a puzzle",
		100*float64(
			compounds,
		)/float64(
			n,
		),
		float64(herrings)/float64(n),
		float64(nearMisses)/float64(n),
	)
}

// checkUnique checks a generated puzzle again from its card IDs: the
// catalog must give it exactly one split.
func checkUnique(t *testing.T, cat *category.Catalog, c *Content) {
	t.Helper()

	idx := map[string]int{}
	for i, e := range cat.Entries {
		idx[e.Card.ID] = i
	}

	masks := map[int]uint16{}

	for p, cd := range &c.Cards {
		for _, k := range cat.ByEntry[idx[cd.ID]] {
			masks[k] |= 1 << p
		}
	}

	var list []uint16
	for _, m := range masks {
		list = append(list, m)
	}

	b := solver.New(list)
	if n := b.Count(solver.Full, 3); n != 1 {
		t.Fatalf("the puzzle has %d splits", n)
	}

	for _, gr := range c.Groups {
		var q uint16
		for _, p := range gr.Cards {
			q |= 1 << p
		}

		if !b.Valid(q) {
			t.Fatalf("group %q is not valid", gr.Label)
		}
	}
}

// cardMarks notes each card that is a red herring ("also <label>") or a
// near miss of a compound answer ("half of <label>").
func cardMarks(cat *category.Catalog, c *Content) map[int]string {
	idx := map[string]int{}
	for i, e := range cat.Entries {
		idx[e.Card.ID] = i
	}

	groupOf := c.GroupOf()
	out := map[int]string{}

	for p, cd := range &c.Cards {
		e := idx[cd.ID]

		for gi, gr := range c.Groups {
			if gi == groupOf[p] {
				continue
			}

			k, _ := cat.Index(gr.Key)
			if cat.In(e, k) {
				out[p] += " (also " + gr.Label + ")"

				continue
			}

			if ps := cat.Categories[k].Parents; len(ps) == 2 &&
				cat.In(e, ps[0]) != cat.In(e, ps[1]) {
				out[p] += " (half of " + gr.Label + ")"
			}
		}
	}

	return out
}
