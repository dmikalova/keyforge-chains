package puzzle_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/fixture"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

var update = flag.Bool("update", false, "write the golden files")

// goldenDays is how many days in a row the golden test makes.
const goldenDays = 8

// TestGolden makes days in a row from the fixture, with the cooldown and
// fixed seeds, and compares each puzzle byte for byte with the golden file.
// A change of the generator's speed must not change its output. The clock
// stands still, so the time limit never cuts a search.
func TestGolden(t *testing.T) {
	gen := puzzle.NewGenerator(category.Build(fixture.Dataset(1)))
	still := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	gen.Now = func() time.Time { return still }

	var days []puzzle.Content

	for day := range goldenDays {
		var recent []puzzle.Content
		for i := len(days) - 1; i >= 0 && i >= len(days)-7; i-- {
			recent = append(recent, days[i])
		}

		rng := rand.New(rand.NewPCG(uint64(day), 2026))

		c, _, err := gen.GenerateWith(rng, gen.Cooldown(recent))
		if err != nil {
			t.Fatalf("day %d: %v", day, err)
		}

		got, err := json.MarshalIndent(c, "", " ")
		if err != nil {
			t.Fatal(err)
		}

		path := filepath.Join("testdata", fmt.Sprintf("golden-%d.json", day))

		if *update {
			if err := os.WriteFile(path, got, 0o600); err != nil {
				t.Fatal(err)
			}
		}

		want, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (run with -update to write it)", err)
		}

		if !bytes.Equal(got, want) {
			t.Errorf("day %d differs from %s", day, path)
		}

		days = append(days, c)
	}
}
