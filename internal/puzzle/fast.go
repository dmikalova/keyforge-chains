package puzzle

// The generator answers two questions very often: "is this card in this
// category?" and "was this title picked?". The indexes in this file answer
// both without a map or a search. They are built once for each dataset.

import "slices"

// buildIndexes fills the membership bitsets and the title IDs.
func (g *Generator) buildIndexes() {
	n := len(g.cat.Entries)
	words := (n + 63) / 64

	g.member = make([][]uint64, len(g.cat.Categories))

	for k, c := range g.cat.Categories {
		set := make([]uint64, words)
		for _, m := range c.Members {
			set[m/64] |= 1 << (m % 64)
		}

		g.member[k] = set
	}

	g.titleID = make([]int, n)
	ids := map[string]int{}

	for i, e := range g.cat.Entries {
		id, ok := ids[e.Card.Title]
		if !ok {
			id = len(ids)
			ids[e.Card.Title] = id
		}

		g.titleID[i] = id
	}
}

// in reports whether entry e is in category k.
func (g *Generator) in(e, k int) bool {
	return g.member[k][e/64]&(1<<(e%64)) != 0
}

// picked are the title IDs that a try already used. A try picks 16 cards,
// so a scan of a short slice is faster than a map.
type picked []int

func (p *picked) has(id int) bool {
	return slices.Contains(*p, id)
}

func (p *picked) add(id int) { *p = append(*p, id) }

// buildEvalCats lists, for each entry, its categories that have 4 or more
// cards. A smaller category can never cover a group of 4, so the split count
// and the score never use it. The answer and parent masks, which can be
// small, come from boardMask instead.
func (g *Generator) buildEvalCats() {
	g.evalCats = make([][]int, len(g.cat.Entries))

	for e, cats := range g.cat.ByEntry {
		for _, k := range cats {
			if len(g.cat.Categories[k].Members) >= 4 {
				g.evalCats[e] = append(g.evalCats[e], k)
			}
		}
	}
}

// boardMask returns the mask of the cards of a candidate that are in
// category k, with bit 4g+i for card i of group g.
func (g *Generator) boardMask(c *candidate, k int) uint16 {
	var m uint16

	for gi := range Groups {
		for i, e := range c.entries[gi] {
			if g.in(e, k) {
				m |= 1 << (gi*4 + i)
			}
		}
	}

	return m
}
