// Package solver counts the ways to split the 16 cards of a puzzle into 4
// valid groups of 4.
//
// A card is a bit of a uint16. A category is the mask of the cards that it
// covers. A group of 4 cards is valid if some category mask has all 4 bits.
// A puzzle is good only if Count returns 1.
package solver

import "math/bits"

// Cards is the number of cards in a puzzle.
const Cards = 16

// GroupSize is the number of cards in a group.
const GroupSize = 4

// Full is the mask of all 16 cards.
const Full uint16 = 0xFFFF

// Board is the set of valid groups of one puzzle.
type Board struct {
	// byLow lists the valid groups by their lowest card.
	byLow [Cards][]uint16
	valid [1 << Cards / 64]uint64
	n     int
}

// New returns the board of the category masks. A mask with fewer than 4
// cards adds no group.
func New(masks []uint16) *Board {
	b := &Board{}

	for _, m := range masks {
		b.Add(m)
	}

	return b
}

// Add adds the groups of one category mask. A mask with fewer than 4 cards
// adds no group.
func (b *Board) Add(m uint16) {
	if bits.OnesCount16(m) >= GroupSize {
		b.addSubsets(m)
	}
}

// Reset empties the board and keeps its memory, so one board can check many
// candidates without new allocations.
func (b *Board) Reset() {
	for low := range b.byLow {
		for _, q := range b.byLow[low] {
			b.valid[q/64] = 0
		}

		b.byLow[low] = b.byLow[low][:0]
	}

	b.n = 0
}

// addSubsets adds every group of 4 cards of the mask.
func (b *Board) addSubsets(m uint16) {
	var idx [Cards]uint16

	n := 0

	for r := m; r != 0; r &= r - 1 {
		idx[n] = r & -r
		n++
	}

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			for k := j + 1; k < n; k++ {
				for l := k + 1; l < n; l++ {
					b.add(idx[i] | idx[j] | idx[k] | idx[l])
				}
			}
		}
	}
}

func (b *Board) add(q uint16) {
	w, bit := q/64, uint64(1)<<(q%64)
	if b.valid[w]&bit != 0 {
		return
	}

	b.valid[w] |= bit
	low := bits.TrailingZeros16(q)
	b.byLow[low] = append(b.byLow[low], q)
	b.n++
}

// Valid reports whether the group of 4 cards is valid.
func (b *Board) Valid(q uint16) bool {
	return bits.OnesCount16(q) == GroupSize && b.valid[q/64]&(uint64(1)<<(q%64)) != 0
}

// Groups returns the number of valid groups.
func (b *Board) Groups() int { return b.n }

// Count returns the number of ways to split the cards of rem into valid
// groups, up to limit. Count(Full, 2) == 1 means one answer.
func (b *Board) Count(rem uint16, limit int) int {
	if rem == 0 {
		return 1
	}

	// The lowest free card must be in the next group. Every group that has it
	// and only free cards has it as its lowest card, because the cards below
	// it are taken.
	low := bits.TrailingZeros16(rem)
	total := 0

	for _, q := range b.byLow[low] {
		if q&^rem != 0 {
			continue
		}

		total += b.Count(rem&^q, limit-total)
		if total >= limit {
			return total
		}
	}

	return total
}

// Splits returns up to limit splits of the cards of rem into valid groups.
// Each split lists its groups in the order of their lowest card.
func (b *Board) Splits(rem uint16, limit int) [][]uint16 {
	var out [][]uint16

	var walk func(rem uint16, acc []uint16)

	walk = func(rem uint16, acc []uint16) {
		if len(out) >= limit {
			return
		}

		if rem == 0 {
			out = append(out, append([]uint16(nil), acc...))

			return
		}

		low := bits.TrailingZeros16(rem)
		for _, q := range b.byLow[low] {
			if q&^rem == 0 {
				walk(rem&^q, append(acc, q))
			}
		}
	}

	walk(rem, nil)

	return out
}
