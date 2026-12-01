package puzzle

import (
	"slices"

	"github.com/dmikalova/keyforge-chains/internal/category"
)

// sameMeaningTraits are the traits that mean the same as a word-list family
// of titles. A puzzle with "Title has a weapon" and "Trait: Weapon" (or
// "Brobnar Weapons") reads as unfair, so the two never share a puzzle.
var sameMeaningTraits = map[category.Family][]string{
	category.Weapon:   {"weapon"},
	category.Animal:   {"beast", "insect", "cat", "dragon", "dinosaur", "bird", "fish"},
	category.BodyPart: {},
	category.Rank:     {"leader", "knight", "soldier"},
}

// sameMeaning reports whether two answer categories mean the same thing.
func (g *Generator) sameMeaning(cats [Groups]int) bool {
	for _, a := range cats {
		traits, ok := sameMeaningTraits[g.cat.Categories[a].Family]
		if !ok {
			continue
		}

		for _, b := range cats {
			if t := g.traitOf(b); t != "" && slices.Contains(traits, t) {
				return true
			}
		}
	}

	return false
}

// traitOf returns the trait of a trait category or of a house and trait
// pair, or "".
func (g *Generator) traitOf(k int) string {
	c := g.cat.Categories[k]

	switch c.Family {
	case category.Trait:
		return c.Key[len(category.Trait)+1:]
	case category.HouseTrait:
		if len(c.Parents) == 2 {
			return g.traitOf(c.Parents[1])
		}
	}

	return ""
}
