package puzzle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-chains/internal/category"
)

// TestSpeedOnDataset makes 100 days in a row from the dataset in
// CHAINS_DATASET, with the cooldown and fixed seeds, and logs the time of
// each Generate call (p50, p95, max) and a hash of all the puzzles. The hash
// must not change when only the speed changes. Run it with -cpuprofile to
// see where the time goes.
func TestSpeedOnDataset(t *testing.T) {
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

	gen := NewGenerator(category.Build(&ds))
	still := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	gen.Now = func() time.Time { return still }

	var (
		days  []Content
		times []time.Duration
	)

	sum := sha256.New()

	for day := range 100 {
		var recent []Content
		for i := len(days) - 1; i >= 0 && i >= len(days)-7; i-- {
			recent = append(recent, days[i])
		}

		start := time.Now()

		c, _, err := gen.GenerateWith(
			rand.New(rand.NewPCG(uint64(day), 2026)),
			gen.Cooldown(recent),
		)
		if err != nil {
			t.Fatalf("day %d: %v", day, err)
		}

		times = append(times, time.Since(start))

		b, _ := json.Marshal(c)
		sum.Write(b)

		days = append(days, c)
	}

	slices.Sort(times)
	t.Logf("p50 %v, p95 %v, max %v, hash %s",
		times[len(times)/2], times[len(times)*95/100], times[len(times)-1],
		hex.EncodeToString(sum.Sum(nil))[:16])
}
