package category

import (
	"fmt"
	"slices"
	"strings"
)

// connectedLabels are the related-card threads of the dataset that make the
// connected cards family: cards that the deck rules put in a deck together.
var connectedLabels = set(
	"Always together", "Always with", "Always with another", "Always with one of",
	"Always with others",
)

// connectedNames are the names of the known groups, by a member's title.
var connectedNames = map[string]string{
	"Desire":            "The Sins",
	"Shard of Hope":     "The Shards",
	"Horseman of Death": "The Horsemen",
	"Red Aeronaut":      "The Aeronauts",
	"Z-Ray Blaster":     "The Z-Force kit",
}

// skippedThreads are groups that only repeat a shared title word, such as
// the Blasters. They count for uniqueness but are never an answer.
var skippedThreads = set("blaster", "brew", "bane", "ambassador", "plant", "monument", "mutant")

// connectedGroup is one group of connected cards: entry indexes in order,
// the lead card's ID and the label.
type connectedGroup struct {
	members []int
	lead    string
	name    string
	skip    bool
}

// connectedGroups returns each group of 4 or more cards that one card and
// its "always with" related cards make. The same set from two cards is one
// group.
func (c *Catalog) connectedGroups() []connectedGroup {
	byID := map[string]int{}
	for i, e := range c.Entries {
		byID[e.Card.ID] = i
	}

	seen := map[string]bool{}

	var out []connectedGroup

	for i, e := range c.Entries {
		for _, rel := range e.Card.Related {
			if !connectedLabels[rel.Label] {
				continue
			}

			set := []int{i}

			for _, id := range rel.Cards {
				if j, ok := byID[id]; ok && !slices.Contains(set, j) {
					set = append(set, j)
				}
			}

			slices.Sort(set)

			key := fmt.Sprint(set)
			if len(set) < 4 || seen[key] {
				continue
			}

			seen[key] = true
			out = append(out, c.nameGroup(set, i))
		}
	}

	return out
}

// nameGroup names a group: a known name, else a shared title word ("The
// Horsemen" from "Horseman"), else "Cards that go together (<lead>)". The
// lead is the card whose related thread made the group.
func (c *Catalog) nameGroup(set []int, lead int) connectedGroup {
	g := connectedGroup{members: set, lead: c.Entries[lead].Card.ID}

	for _, m := range set {
		if n, ok := connectedNames[c.Entries[m].Card.Title]; ok {
			g.name = n

			return g
		}
	}

	if w := c.sharedWord(set); len(w) >= 3 {
		g.skip = skippedThreads[w]
		g.name = "Cards with " + Capitalize(w)

		return g
	}

	name := c.Entries[lead].Card
	if name.Type != "creature" {
		for _, m := range set {
			if c.Entries[m].Card.Type == "creature" {
				name = c.Entries[m].Card

				break
			}
		}
	}

	g.name = "Cards that go together (" + name.Title + ")"

	return g
}

// sharedWord returns a word that every title of the set has, or "".
func (c *Catalog) sharedWord(set []int) string {
	counts := map[string]int{}

	for _, m := range set {
		seen := map[string]bool{}

		for _, w := range Words(c.Entries[m].Card.Title) {
			if !seen[w] && !stopWords[w] {
				seen[w] = true
				counts[w]++
			}
		}
	}

	for w, n := range counts {
		if n == len(set) {
			return strings.TrimSuffix(w, "s")
		}
	}

	return ""
}
