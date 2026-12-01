package solver

import (
	"math/bits"
	"math/rand/v2"
	"testing"
)

// group returns the mask of the cards.
func group(cards ...int) uint16 {
	var m uint16
	for _, c := range cards {
		m |= 1 << c
	}

	return m
}

// rows are the 4 groups of a simple board: cards 0-3, 4-7, 8-11 and 12-15.
var rows = []uint16{
	group(0, 1, 2, 3),
	group(4, 5, 6, 7),
	group(8, 9, 10, 11),
	group(12, 13, 14, 15),
}

// cols are the 4 groups across the rows: cards 0, 4, 8, 12 and so on.
var cols = []uint16{
	group(0, 4, 8, 12),
	group(1, 5, 9, 13),
	group(2, 6, 10, 14),
	group(3, 7, 11, 15),
}

func cat(parts ...[]uint16) []uint16 {
	var out []uint16
	for _, p := range parts {
		out = append(out, p...)
	}

	return out
}

func TestCountHandBoards(t *testing.T) {
	tests := []struct {
		name  string
		masks []uint16
		want  int
	}{
		{"no categories", nil, 0},
		{"the 4 answers only", rows, 1},
		{"3 answers cannot cover 16 cards", rows[:3], 0},
		{"a 5-card category is still one answer", cat(rows, []uint16{rows[0] | 1<<4}), 1},
		{
			// Card 4 can swap into group 0, but then group 1 has no
			// category, so the answer is still unique.
			"a red herring that does not close a second split",
			cat(rows, []uint16{group(1, 2, 3, 4)}),
			1,
		},
		{
			// Cards 3 and 4 swap: {0,1,2,4} and {3,5,6,7} are both valid.
			"a swap of two cards between two groups",
			cat(rows, []uint16{group(0, 1, 2, 4), group(3, 5, 6, 7)}),
			2,
		},
		{"rows and columns are two splits", cat(rows, cols), 2},
		{
			// An 8-card category covers groups 0 and 1, so any 4 of those
			// 8 cards make a group. C(8,4)/2 = 35 splits of the 8 cards.
			"a category that covers two groups",
			cat(rows, []uint16{rows[0] | rows[1]}),
			35,
		},
		{
			// A category of all 16 cards: every split is valid.
			"one category of every card",
			[]uint16{Full},
			2627625,
		},
		{
			// A 3-way cycle: groups 0, 1 and 2 each give one card to the
			// next.
			"a cycle of three swaps",
			cat(rows, []uint16{group(1, 2, 3, 8), group(0, 5, 6, 7), group(4, 9, 10, 11)}),
			2,
		},
		{
			"a near miss with 3 cards of one group and 1 of another",
			cat(rows, []uint16{group(0, 1, 2, 12), group(0, 1, 2, 13)}),
			1,
		},
		{
			"a category of 3 cards adds no group",
			cat(rows, []uint16{group(0, 4, 8)}),
			1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := New(tt.masks)
			if got := b.Count(Full, 1<<30); got != tt.want {
				t.Errorf("Count = %d, want %d", got, tt.want)
			}

			if got := brute(tt.masks, true); got != tt.want {
				t.Errorf("brute = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCountStopsAtTheLimit(t *testing.T) {
	b := New([]uint16{Full})
	if got := b.Count(Full, 2); got != 2 {
		t.Errorf("Count(Full, 2) = %d, want 2", got)
	}
}

func TestValid(t *testing.T) {
	b := New(cat(rows, []uint16{group(0, 4, 8, 12, 1)}))

	for _, q := range rows {
		if !b.Valid(q) {
			t.Errorf("Valid(%016b) = false", q)
		}
	}

	if !b.Valid(group(1, 4, 8, 12)) {
		t.Error("a subset of the 5-card category is not valid")
	}

	if b.Valid(group(0, 1, 2)) {
		t.Error("3 cards are valid")
	}

	if b.Valid(group(0, 1, 2, 4)) {
		t.Error("a group with no category is valid")
	}

	// 4 rows, plus 5 subsets of the 5-card category, less none in common.
	if b.Groups() != 9 {
		t.Errorf("Groups = %d, want 9", b.Groups())
	}
}

func TestSplitsMatchCount(t *testing.T) {
	b := New(cat(rows, cols))
	splits := b.Splits(Full, 10)

	if len(splits) != 2 {
		t.Fatalf("Splits = %d, want 2", len(splits))
	}

	for _, s := range splits {
		var all uint16

		for _, q := range s {
			if !b.Valid(q) {
				t.Errorf("split has a group that is not valid: %016b", q)
			}

			if all&q != 0 {
				t.Errorf("split has a card twice: %016b", q)
			}

			all |= q
		}

		if all != Full {
			t.Errorf("split covers %016b, want every card", all)
		}
	}

	if got := len(b.Splits(Full, 1)); got != 1 {
		t.Errorf("Splits with limit 1 = %d", got)
	}
}

// TestCountMatchesBruteForce compares the solver with an enumeration of the
// splits, on random boards. Each board has a planted answer, some random
// categories, and some categories made from two groups of the answer, so
// that many boards have more than one split.
func TestCountMatchesBruteForce(t *testing.T) {
	seeds := 300
	if testing.Short() {
		seeds = 40
	}

	counts := map[int]int{}

	for seed := range seeds {
		masks := randomBoard(uint64(seed))

		got := New(masks).Count(Full, 1<<30)
		want := brute(masks, true)

		if got != want {
			t.Fatalf("seed %d: Count = %d, brute = %d, masks %016b", seed, got, want, masks)
		}

		counts[min(got, 3)]++
	}

	// The boards must test both answers: unique and not unique.
	if counts[1] == 0 || counts[2]+counts[3] == 0 {
		t.Errorf("the random boards do not cover both cases: %v", counts)
	}
}

// TestCountMatchesFullEnumeration checks a few boards against all 2,627,625
// splits, with no pruning in the enumeration.
func TestCountMatchesFullEnumeration(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}

	for seed := range 4 {
		masks := randomBoard(uint64(1000 + seed))

		got := New(masks).Count(Full, 1<<30)
		if want := brute(masks, false); got != want {
			t.Fatalf("seed %d: Count = %d, full enumeration = %d", seed, got, want)
		}
	}
}

func randomBoard(seed uint64) []uint16 {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	perm := rng.Perm(Cards)

	var masks []uint16

	answer := make([]uint16, 4)
	for g := range 4 {
		for i := range 4 {
			answer[g] |= 1 << perm[g*4+i]
		}

		masks = append(masks, answer[g])
	}

	for range rng.IntN(12) {
		// A random category of 3 to 7 cards.
		var m uint16
		for bits.OnesCount16(m) < 3+rng.IntN(5) {
			m |= 1 << rng.IntN(Cards)
		}

		masks = append(masks, m)
	}

	for range rng.IntN(3) {
		// Two cards swapped between two groups.
		a, b := rng.IntN(4), rng.IntN(4)
		if a == b {
			continue
		}

		ca := pick(rng, answer[a])
		cb := pick(rng, answer[b])
		masks = append(masks, answer[a]&^ca|cb)
	}

	return masks
}

// pick returns one random card of the mask.
func pick(rng *rand.Rand, m uint16) uint16 {
	n := rng.IntN(bits.OnesCount16(m))
	for range n {
		m &= m - 1
	}

	return m & -m
}

// brute counts the splits by enumeration. Validity is a direct check against
// the masks. With prune, an enumeration stops at the first group that is not
// valid; without it, it lists every split first.
func brute(masks []uint16, prune bool) int {
	valid := func(q uint16) bool {
		for _, m := range masks {
			if m&q == q {
				return true
			}
		}

		return false
	}

	var rec func(rem uint16, ok bool) int

	rec = func(rem uint16, ok bool) int {
		if rem == 0 {
			if ok {
				return 1
			}

			return 0
		}

		low := rem & -rem
		rest := rem &^ low

		var free []uint16
		for r := rest; r != 0; r &= r - 1 {
			free = append(free, r&-r)
		}

		total := 0

		for i := 0; i < len(free); i++ {
			for j := i + 1; j < len(free); j++ {
				for k := j + 1; k < len(free); k++ {
					q := low | free[i] | free[j] | free[k]
					v := valid(q)

					if prune && !v {
						continue
					}

					total += rec(rem&^q, ok && v)
				}
			}
		}

		return total
	}

	return rec(Full, true)
}

// TestResetGivesAnEmptyBoard checks that a reused board counts as a new one.
func TestResetGivesAnEmptyBoard(t *testing.T) {
	b := New(cat(rows, cols))
	b.Reset()

	if b.Groups() != 0 || b.Count(Full, 10) != 0 || b.Valid(rows[0]) {
		t.Fatalf("a reset board has %d groups", b.Groups())
	}

	for seed := range 50 {
		masks := randomBoard(uint64(seed))

		b.Reset()

		for _, m := range masks {
			b.Add(m)
		}

		if got, want := b.Count(Full, 1<<30), New(masks).Count(Full, 1<<30); got != want {
			t.Fatalf("seed %d: reused board counts %d, new board %d", seed, got, want)
		}
	}
}

// TestCounterMatchesBoard compares the lazy Counter with the Board on the
// hand boards and on many random boards, at several limits.
func TestCounterMatchesBoard(t *testing.T) {
	var c Counter

	boards := [][]uint16{nil, rows, cat(rows, cols), {Full}, cat(rows, []uint16{rows[0] | rows[1]})}

	seeds := 2000
	if testing.Short() {
		seeds = 200
	}

	for seed := range seeds {
		boards = append(boards, randomBoard(uint64(seed)))
	}

	for i, masks := range boards {
		for _, limit := range []int{1, 2, 3, 1 << 30} {
			want := New(masks).Count(Full, limit)
			if got := c.Count(masks, Full, limit); got != want {
				t.Fatalf("board %d, limit %d: Counter %d, Board %d", i, limit, got, want)
			}
		}
	}
}
