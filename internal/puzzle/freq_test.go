package puzzle

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-chains/internal/category"
)

// TestFamilyFrequency makes CHAINS_FREQ puzzles from the dataset in
// CHAINS_DATASET and logs how often each family is the answer, by tier.
// With CHAINS_COOLDOWN=1 the puzzles are days in a row with the cooldown of
// the 7 days before.
func TestFamilyFrequency(t *testing.T) {
	path, n := os.Getenv("CHAINS_DATASET"), 0
	if _, err := fmt.Sscan(os.Getenv("CHAINS_FREQ"), &n); err != nil || path == "" {
		t.Skip("CHAINS_DATASET and CHAINS_FREQ are not set")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var ds card.Dataset
	if err := json.Unmarshal(raw, &ds); err != nil {
		t.Fatal(err)
	}

	gen := NewGenerator(category.Build(&ds))
	cooldown := os.Getenv("CHAINS_COOLDOWN") == "1"

	counts := map[category.Tier]map[category.Family]int{}
	repeats, ignored, bled := 0, 0, 0

	var days []Content

	for seed := range n {
		var opts Options

		// The 7 days before, newest first.
		var recent []Content
		for i := len(days) - 1; i >= 0 && i >= len(days)-7; i-- {
			recent = append(recent, days[i])
		}
		if cooldown {
			opts = gen.Cooldown(recent)
		}

		c, rep, err := gen.GenerateWith(rand.New(rand.NewPCG(uint64(seed), 11)), opts)
		if err != nil {
			t.Fatal(err)
		}

		if rep.CooldownIgnored {
			ignored++
		}

		for _, gr := range c.Groups {
			if counts[gr.Tier] == nil {
				counts[gr.Tier] = map[category.Family]int{}
			}

			counts[gr.Tier][gr.Family]++

			if category.TierOf(gr.Family) != gr.Tier {
				bled++
			}

			for i := range recent {
				for _, rg := range recent[i].Groups {
					if rg.Key == gr.Key {
						repeats++
					}
				}
			}
		}

		days = append(days, c)
	}

	for _, tier := range category.Tiers {
		var parts []string

		for f, k := range counts[tier] {
			parts = append(parts, fmt.Sprintf("%s %.1f%%", f, 100*float64(k)/float64(n)))
		}

		sort.Slice(parts, func(i, j int) bool {
			var a, b float64
			_, _ = fmt.Sscanf(parts[i][strings.LastIndex(parts[i], " ")+1:], "%g", &a)
			_, _ = fmt.Sscanf(parts[j][strings.LastIndex(parts[j], " ")+1:], "%g", &b)

			return a > b
		})
		t.Logf("%s: %s", tier, strings.Join(parts, ", "))
	}

	t.Logf(
		"groups that repeat a category of the 7 days before: %d; cooldown ignored: %d; bled-in groups %.1f%%",
		repeats,
		ignored,
		100*float64(bled)/float64(4*n),
	)
}
