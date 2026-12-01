package puzzle

import (
	"errors"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/solver"
)

// The rules of a good puzzle.
const (
	// MaxMatch is how many of the 16 cards an answer category can match: the
	// 4 answers and up to 2 red herrings.
	MaxMatch = 6
	// referenceOdds is 1 in how many puzzles can have reference cards.
	referenceOdds = 10
	// broadSize is the pool size from which a category is broad. A broad
	// category, such as "Type: Creature", is too common to be a fair near miss
	// or to make an answer look easier.
	broadSize = 400
)

// The search limits of one Generate call.
const (
	// wantCandidates is how many good candidates the generator compares.
	wantCandidates = 12
	maxAttempts    = 60000
	maxTime        = 4 * time.Second
	// herringOdds is 1 in how many groups take a card of another answer on
	// purpose.
	herringOdds = 2
	// herringTries is how many members the generator looks at to find a red
	// herring.
	herringTries = 60
	// familyAttempts is how many attempts a family mix gets to find its
	// first candidate.
	familyAttempts = 4000
)

// ErrNoPuzzle means the generator found no good candidate in its limits.
var ErrNoPuzzle = errors.New("puzzle: no good candidate found")

// Generator makes puzzles from a catalog.
type Generator struct {
	cat *category.Catalog
	// families lists, for each tier, the families with their answer
	// categories.
	families [Groups][][]int
	broad    []bool
	// Now is the clock of the time limit. Nil means time.Now.
	Now func() time.Time
}

// NewGenerator returns the generator of a catalog.
func NewGenerator(cat *category.Catalog) *Generator {
	g := &Generator{cat: cat, broad: make([]bool, len(cat.Categories))}

	byFamily := map[category.Family][]int{}

	for i, c := range cat.Categories {
		g.broad[i] = len(c.Members) > broadSize

		if g.answerable(c) {
			byFamily[c.Family] = append(byFamily[c.Family], i)
		}
	}

	for _, fi := range category.Families {
		cats := byFamily[fi.Family]
		if len(cats) == 0 {
			continue
		}

		// A family is in the list once per unit of its weight.
		for range weight(fi.Family) {
			g.families[fi.Tier] = append(g.families[fi.Tier], cats)
		}
	}

	return g
}

// weight is how often the generator picks a family, against the other
// families of its tier. Anomaly has few cards, so it would repeat the same
// cards often.
func weight(f category.Family) int {
	if f == category.Anomaly || f == category.Robot {
		return 1
	}

	return 2
}

// implied reports whether every card of an answer family is in a category
// of the other family by definition. A robot name has digits, so a robot
// group is always a number group too. Such a cover does not make the group
// easier than its tier.
func implied(answer, other category.Family) bool {
	return answer == category.Robot && other == category.Number
}

// answerable reports whether a category can be an answer: it has at least 4
// cards that are not reference cards.
func (g *Generator) answerable(c category.Category) bool {
	n := 0

	for _, m := range c.Members {
		if !g.cat.Entries[m].Reference {
			n++
		}
	}

	return n >= solver.GroupSize
}

// Report says how a Generate call went.
type Report struct {
	Attempts   int
	Candidates int
	Score      int
	References bool
}

// candidate is one try of the generator.
type candidate struct {
	cats    [Groups]int
	entries [Groups][4]int
	score   int
}

// Generate makes a puzzle.
func (g *Generator) Generate(rng *rand.Rand) (Content, Report, error) {
	now := g.Now
	if now == nil {
		now = time.Now
	}

	for _, fams := range g.families {
		if len(fams) == 0 {
			return Content{}, Report{}, ErrNoPuzzle
		}
	}

	rep := Report{References: rng.IntN(referenceOdds) == 0}
	deadline := now().Add(maxTime)

	var (
		best  candidate
		found bool
		ev    evaluator
	)

	fams := g.pickFamilies(rng)
	since := 0

	for rep.Attempts < maxAttempts && rep.Candidates < wantCandidates {
		if rep.Attempts%256 == 0 && rep.Attempts > 0 && now().After(deadline) {
			break
		}

		rep.Attempts++
		since++

		// A family mix with no candidate for a while is hard to make
		// unique: pick another one.
		if !found && since > familyAttempts {
			fams, since = g.pickFamilies(rng), 0
		}

		c, ok := g.try(rng, fams, rep.References)
		if !ok {
			continue
		}

		score, ok := ev.evaluate(g, &c)
		if !ok {
			continue
		}

		c.score = score + rng.IntN(3)
		rep.Candidates++

		if !found || c.score > best.score {
			best, found = c, true
		}
	}

	if !found {
		return Content{}, rep, ErrNoPuzzle
	}

	rep.Score = best.score

	return g.content(rng, best), rep, nil
}

// pickFamilies picks one family of each tier, by weight, and returns its
// answer categories. A Generate call keeps its families while it finds
// candidates, so the best score does not favor the families that make red
// herrings most easily.
func (g *Generator) pickFamilies(rng *rand.Rand) [Groups][]int {
	var out [Groups][]int

	for t, fams := range g.families {
		out[t] = fams[rng.IntN(len(fams))]
	}

	return out
}

// try picks 4 answer categories and 4 cards for each. It returns false when
// a category has too few cards left.
func (g *Generator) try(rng *rand.Rand, fams [Groups][]int, refs bool) (candidate, bool) {
	var c candidate

	for t, cats := range fams {
		c.cats[t] = cats[rng.IntN(len(cats))]
	}

	titles := map[string]bool{}

	for _, gi := range rng.Perm(Groups) {
		cat := g.cat.Categories[c.cats[gi]]
		n := 0

		if rng.IntN(herringOdds) == 0 {
			other := c.cats[(gi+1+rng.IntN(Groups-1))%Groups]
			if e, ok := g.pickIn(rng, cat.Members, other, titles, refs); ok {
				c.entries[gi][n] = e
				n++
			}
		}

		for tries := 0; n < 4; tries++ {
			if tries > 40 {
				return c, false
			}

			e := cat.Members[rng.IntN(len(cat.Members))]
			if !g.usable(e, titles, refs) {
				continue
			}

			c.entries[gi][n] = e
			n++
			titles[g.cat.Entries[e].Card.Title] = true
		}
	}

	return c, true
}

// pickIn picks a member that is also in category other.
func (g *Generator) pickIn(
	rng *rand.Rand,
	members []int,
	other int,
	titles map[string]bool,
	refs bool,
) (int, bool) {
	for range herringTries {
		e := members[rng.IntN(len(members))]
		if g.cat.In(e, other) && g.usable(e, titles, refs) {
			titles[g.cat.Entries[e].Card.Title] = true

			return e, true
		}
	}

	return 0, false
}

// usable reports whether an entry can join the puzzle: its title is new, and
// it is not a reference card unless refs allows them.
func (g *Generator) usable(e int, titles map[string]bool, refs bool) bool {
	en := g.cat.Entries[e]

	return !titles[en.Card.Title] && (refs || !en.Reference)
}

// evaluator checks and scores candidates. It keeps its buffers between
// calls.
type evaluator struct {
	masks map[int]uint16
	list  []uint16
}

// evaluate checks the rules and returns the score of a good candidate.
func (ev *evaluator) evaluate(g *Generator, c *candidate) (int, bool) {
	if ev.masks == nil {
		ev.masks = map[int]uint16{}
	}

	clear(ev.masks)

	var groups [Groups]uint16

	for gi := range Groups {
		for i, e := range c.entries[gi] {
			bit := uint16(1) << (gi*4 + i)
			groups[gi] |= bit

			for _, k := range g.cat.ByEntry[e] {
				ev.masks[k] |= bit
			}
		}
	}

	for gi, k := range c.cats {
		m := ev.masks[k]
		if m&groups[gi] != groups[gi] || bits.OnesCount16(m) > MaxMatch {
			return 0, false
		}
	}

	ev.list = ev.list[:0]
	for _, m := range ev.masks {
		ev.list = append(ev.list, m)
	}

	if solver.New(ev.list).Count(solver.Full, 2) != 1 {
		return 0, false
	}

	return ev.score(g, c, groups), true
}

// score rates a good candidate. Red herrings and near misses raise it. A
// group that a category of an easier tier also covers lowers it, because
// the group is then easier than its color says.
func (ev *evaluator) score(g *Generator, c *candidate, groups [Groups]uint16) int {
	score := 0

	for _, k := range c.cats {
		score += 3 * (bits.OnesCount16(ev.masks[k]) - 4)
	}

	near := 0

	for k, m := range ev.masks {
		if g.broad[k] || slices.Contains(c.cats[:], k) || bits.OnesCount16(m) < 4 {
			continue
		}

		for gi := range Groups {
			answer := g.cat.Categories[c.cats[gi]]
			if m&groups[gi] == groups[gi] && !implied(answer.Family, g.cat.Categories[k].Family) {
				tier := g.cat.Categories[k].Tier
				if tier < answer.Tier {
					score -= 6
				} else {
					score--
				}
			}

			if bits.OnesCount16(m&groups[gi]) == 3 {
				near++
			}
		}
	}

	return score + min(near, 8)
}

// content turns a candidate into a puzzle: the card copies in a random order
// and the groups with their labels.
func (g *Generator) content(rng *rand.Rand, c candidate) Content {
	var out Content

	pos := rng.Perm(Size)

	for gi := range Groups {
		cat := g.cat.Categories[c.cats[gi]]
		gr := Group{Key: cat.Key, Family: cat.Family, Tier: cat.Tier}

		var titles []string

		for i, e := range c.entries[gi] {
			p := pos[gi*4+i]
			out.Cards[p] = g.copyCard(e)
			gr.Cards[i] = p
			titles = append(titles, out.Cards[p].Title)
		}

		slices.Sort(gr.Cards[:])
		gr.Label = Label(cat, titles)
		out.Groups[gi] = gr
	}

	return out
}

// copyCard returns the copy of an entry that the puzzle stores.
func (g *Generator) copyCard(e int) Card {
	en := g.cat.Entries[e]
	cd, p := en.Card, en.Print

	out := Card{
		ID:        cd.ID,
		Title:     cd.Title,
		House:     cd.House,
		HouseName: g.cat.Labels["houses"][cd.House],
		Type:      cd.Type,
		TypeName:  g.cat.Labels["types"][cd.Type],
		Traits:    cd.Traits,
		Armor:     cd.Armor,
		Aember:    cd.Aember,
		Text:      cd.Text,
		Set:       p.Set,
		SetName:   g.cat.SetNames[p.Set],
		Number:    p.Number,
		Rarity:    p.Rarity,
		Artist:    p.Artist,
		Image:     p.Image,
		Flavor:    p.Flavor,
		Anomaly:   p.Anomaly,
	}

	if cd.Power != nil {
		out.Power = cd.Power.String()
	}

	if p.Text != "" {
		out.Text = p.Text
	}

	if first := cd.Printings[0].Set; first != p.Set {
		out.FirstSetName = g.cat.SetNames[first]
	}

	return out
}

// Label returns the label of a group: its category with the group's titles.
// Each word starts with a capital letter, except in a set name and an artist
// name, which keep their own case.
func Label(c category.Category, titles []string) string {
	switch c.Family {
	case category.FirstSet:
		return "First Set: " + c.Value
	case category.Artist:
		return "Artist: " + c.Value
	}

	if l, ok := label(c, titles); ok {
		return category.Capitalize(l)
	}

	return c.Key
}

// label returns the label of a family before the capitals. ok is false for a
// family that has no label.
func label(c category.Category, titles []string) (string, bool) {
	switch c.Family {
	case category.House:
		return "House: " + c.Value, true
	case category.Type:
		return "Type: " + c.Value, true
	case category.TitleWord:
		return titleWordLabel(c, titles), true
	case category.Trait:
		return "Trait: " + c.Value, true
	case category.Keyword:
		return "Keyword: " + c.Value, true
	case category.Ability:
		return "Ability: " + c.Value, true
	case category.Power:
		return "Power " + c.Value, true
	case category.Armor:
		return "Armor " + c.Value, true
	case category.Aember:
		return "Æmber bonus " + c.Value, true
	case category.Rarity:
		return "Rarity: " + c.Value, true
	}

	l, ok := fixedLabels[c.Family]

	return l, ok
}

// fixedLabels are the labels of the families with one category.
var fixedLabels = map[category.Family]string{
	category.Anomaly:      "Anomaly",
	category.Number:       "Title has a number",
	category.Color:        "Title has a color",
	category.Animal:       "Title has an animal",
	category.BodyPart:     "Title has a body part",
	category.Weapon:       "Title has a weapon",
	category.Alliteration: "Alliterative title",
	category.Robot:        "Robot name with digits",
	category.Idiom:        "Idiom or common phrase",
	category.Pun:          "Pun title",
}

// titleWordLabel is "___ Blaster" when the word ends every title, "Dark ___"
// when it starts every title, and `Title has "Imp"` otherwise.
func titleWordLabel(c category.Category, titles []string) string {
	word := category.Fold(c.Value)
	first, last := true, true

	for _, t := range titles {
		w := category.Words(t)
		if len(w) == 0 {
			continue
		}

		first = first && w[0] == word
		last = last && w[len(w)-1] == word
	}

	switch {
	case last && !first:
		return "___ " + c.Value
	case first && !last:
		return c.Value + " ___"
	default:
		return `Title has "` + strings.TrimSpace(c.Value) + `"`
	}
}
