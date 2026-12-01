package solver

import "math/bits"

// Counter counts the splits like Board.Count, but it does not list every
// valid group first. It keeps only the maximal masks (a mask inside another
// mask adds no group of its own), and it makes the groups of the lowest free
// card only when the search gets there. A search that finds a second split
// stops at once, so most boards with two splits cost little. Its memory is
// kept between calls.
type Counter struct {
	big []uint16
	// bySize holds the masks by their number of cards.
	bySize [Cards + 1][]uint16
	masks  []uint16
	// byCard lists, for each card, the indexes of the masks that hold it.
	byCard [Cards][]int
}

// Count returns the number of ways to split the cards of rem into groups,
// each inside one of the masks, up to limit. It gives the same number as
// New(masks).Count(rem, limit).
func (c *Counter) Count(masks []uint16, rem uint16, limit int) int {
	c.maximal(masks)

	for card := range c.byCard {
		c.byCard[card] = c.byCard[card][:0]
	}

	for i, m := range c.masks {
		for r := m; r != 0; r &= r - 1 {
			card := bits.TrailingZeros16(r)
			c.byCard[card] = append(c.byCard[card], i)
		}
	}

	return c.count(rem, limit)
}

// maximal keeps the masks with 4 or more cards that no other mask contains,
// each one time. It looks at the big masks first, so a mask only has to be
// checked against the masks already kept.
func (c *Counter) maximal(masks []uint16) {
	// Bucket the masks by size, biggest first. A bucket sort costs less
	// than a sort, and the order inside a size does not change the count.
	for n := range c.bySize {
		c.bySize[n] = c.bySize[n][:0]
	}

	for _, m := range masks {
		if n := bits.OnesCount16(m); n >= GroupSize {
			c.bySize[n] = append(c.bySize[n], m)
		}
	}

	c.big = c.big[:0]
	for n := Cards; n >= GroupSize; n-- {
		c.big = append(c.big, c.bySize[n]...)
	}

	c.masks = c.masks[:0]

	for _, m := range c.big {
		inside := false

		for _, o := range c.masks {
			if m&o == m {
				inside = true

				break
			}
		}

		if !inside {
			c.masks = append(c.masks, m)
		}
	}
}

func (c *Counter) count(rem uint16, limit int) int {
	if rem == 0 {
		return 1
	}

	low := rem & -rem
	idx := c.byCard[bits.TrailingZeros16(rem)]
	total := 0

	for n, i := range idx {
		free := c.masks[i] & rem &^ low
		if bits.OnesCount16(free) < GroupSize-1 {
			continue
		}

		// Every group of the lowest free card and 3 more free cards of the
		// mask.
		for a := free; a != 0; a &= a - 1 {
			for b := a & (a - 1); b != 0; b &= b - 1 {
				for d := b & (b - 1); d != 0; d &= d - 1 {
					q := low | a&-a | b&-b | d&-d

					// A group inside an earlier mask of this card was
					// counted there.
					if c.earlier(q, idx[:n]) {
						continue
					}

					total += c.count(rem&^q, limit-total)
					if total >= limit {
						return total
					}
				}
			}
		}
	}

	return total
}

// earlier reports whether one of the masks holds the group.
func (c *Counter) earlier(q uint16, idx []int) bool {
	for _, i := range idx {
		if c.masks[i]&q == q {
			return true
		}
	}

	return false
}
