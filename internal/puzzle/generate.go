package puzzle

import (
	"errors"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/solver"
)

// The rules of a good puzzle.
const (
	// MaxMatch is how many of the 16 cards an answer category can match: the
	// 4 answers and one red herring.
	MaxMatch = 5
	// MaxHerrings is how many answer matches outside their own group a puzzle
	// can have, over all 4 answers.
	MaxHerrings = 1
	// nearMissPoints is the score of a card that matches one half of a
	// compound answer, above the 1 point of another near miss.
	nearMissPoints = 4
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
	// categories and weights.
	families [Groups][]familyChoice
	broad    []bool
	// member holds, for each category, a bitset of its entries.
	member [][]uint64
	// titleID numbers the distinct titles, by entry.
	titleID []int
	// evalCats are the categories of each entry with 4 or more cards.
	evalCats [][]int
	// Now is the clock of the time limit. Nil means time.Now.
	Now func() time.Time
}

// NewGenerator returns the generator of a catalog.
func NewGenerator(cat *category.Catalog) *Generator {
	g := &Generator{cat: cat, broad: make([]bool, len(cat.Categories))}
	g.buildIndexes()
	g.buildEvalCats()

	byFamily := map[category.Family][]int{}

	for i, c := range cat.Categories {
		g.broad[i] = len(c.Members) > broadSize

		if g.answerable(c) && category.Answerable(c) {
			byFamily[c.Family] = append(byFamily[c.Family], i)
		}
	}

	for _, fi := range category.Families {
		cats := byFamily[fi.Family]
		if len(cats) == 0 {
			continue
		}

		g.families[fi.Tier] = append(g.families[fi.Tier], familyChoice{
			family: fi.Family,
			cats:   cats,
			weight: damp(fi.Family) * g.variety(cats),
			single: len(cats) == 1,
		})

		// The obscure or famous categories of the family can also be groups
		// of the tier next to it, at a lower weight.
		bleed := map[category.Tier][]int{}

		for _, k := range cats {
			if t, ok := bleedTier(g.cat.Categories[k]); ok {
				bleed[t] = append(bleed[t], k)
			}
		}

		for t, bc := range bleed {
			g.families[t] = append(g.families[t], familyChoice{
				family: fi.Family,
				cats:   bc,
				weight: damp(fi.Family) * bleedWeight * g.variety(bc),
				single: len(cats) == 1,
				bled:   true,
			})
		}
	}

	return g
}

// familyChoice is one family of a tier, with its answer categories and its
// weight.
type familyChoice struct {
	family category.Family
	cats   []int
	weight float64
	// single is true for a family with one category, such as Idiom.
	single bool
	// bled is true for the categories of a family from another tier.
	bled bool
}

// maxWeight caps the weight of a family, so a family with many categories,
// such as Artist, does not take over its tier.
const maxWeight = 12

// variety is the weight of a family: twice the square root of its number of
// categories times the fourth root of its number of distinct cards, up to
// maxWeight. A family with one category and few cards, such as Robot, gets a
// low weight, so its few cards do not repeat often. The number of categories
// counts more than the number of cards, so a family with few categories and
// many cards, such as Rarity, does not take over its tier.
func (g *Generator) variety(cats []int) float64 {
	cards := map[int]bool{}

	for _, k := range cats {
		for _, m := range g.cat.Categories[k].Members {
			cards[m] = true
		}
	}

	return min(maxWeight, 2*math.Sqrt(float64(len(cats)))*math.Pow(float64(len(cards)), 0.25))
}

// implied reports whether every card of an answer category is in the other
// category by definition. A robot name has digits, so a robot group is
// always a number group too, and "Logos creatures" are always Logos cards.
// Such a cover does not make the group easier than its tier.
func (g *Generator) implied(answer, other int) bool {
	a := g.cat.Categories[answer]
	if slices.Contains(a.Parents, other) {
		return true
	}

	return a.Family == category.Robot && g.cat.Categories[other].Family == category.Number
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
	// Herrings counts the red herrings of the puzzle: 0 or 1.
	Herrings int
	// NearMisses counts the cards that match one half of a compound answer.
	NearMisses int
	// CooldownIgnored is true when no puzzle fitted the options, so the
	// generator made one without them.
	CooldownIgnored bool
	Attempts        int
	Candidates      int
	Score           int
	References      bool
}

// candidate is one try of the generator.
type candidate struct {
	cats    [Groups]int
	entries [Groups][4]int
	score   int
	// herrings counts the answer matches outside their own group.
	herrings int
	// nearMisses counts the cards that match one half of a compound answer.
	nearMisses int
}

// Generate makes a puzzle.
func (g *Generator) Generate(rng *rand.Rand) (Content, Report, error) {
	return g.GenerateWith(rng, Options{})
}

// GenerateWith makes a puzzle that avoids what the options name. If no
// puzzle fits, it makes one without the options, on purpose, and says so in
// the report.
func (g *Generator) GenerateWith(rng *rand.Rand, opts Options) (Content, Report, error) {
	c, rep, err := g.generate(rng, opts)
	if err == nil || opts.empty() {
		return c, rep, err
	}

	c, rep, err = g.generate(rng, Options{})
	rep.CooldownIgnored = true

	return c, rep, err
}

func (g *Generator) generate(rng *rand.Rand, opts Options) (Content, Report, error) {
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

	fams := g.pickFamilies(rng, opts)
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
			fams, since = g.pickFamilies(rng, opts), 0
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
	rep.Herrings = best.herrings
	rep.NearMisses = best.nearMisses

	return g.content(rng, best), rep, nil
}

// pickFamilies picks one family of each tier, by weight, and returns its
// answer categories. A Generate call keeps its families while it finds
// candidates, so the best score does not favor the families that make red
// herrings most easily.
func (g *Generator) pickFamilies(rng *rand.Rand, opts Options) [Groups][]int {
	var out [Groups][]int

	var chosen []category.Family

	for t, fams := range g.families {
		// A family is in a puzzle once, in its home tier or bled into another.
		allowed := slices.DeleteFunc(slices.Clone(fams), func(f familyChoice) bool {
			return slices.Contains(chosen, f.family) || conflicts(f.family, chosen)
		})
		if len(allowed) == 0 {
			allowed = fams
		}

		choices := g.filter(allowed, opts)
		if len(choices) == 0 {
			// Nothing in the tier is out of the cooldown: ignore it.
			choices = allowed
		}

		pick := pickWeighted(rng, choices)
		out[t] = pick.cats
		chosen = append(chosen, pick.family)
	}

	return out
}

// blocked are families that must not share a puzzle: an exact power or
// armor group and a "power equals armor" or "big creatures" group; "Printed
// in" and "First set" or "Printed in 7+ sets"; and a compound and either of
// its parent families.
var blocked = map[category.Family][]category.Family{
	category.PowerShape: {category.Power, category.Armor},
	category.Power:      {category.PowerShape},
	category.Armor:      {category.PowerShape},
	category.PrintedIn: {
		category.FirstSet,
		category.Reprinted,
		category.Rarity,
		category.Artist,
		category.HasFlavor,
	},
	category.FirstSet:      {category.PrintedIn},
	category.Rarity:        {category.PrintedIn},
	category.Artist:        {category.PrintedIn},
	category.HasFlavor:     {category.PrintedIn, category.FlavorSpeaker},
	category.FlavorSpeaker: {category.HasFlavor},
	category.Reprinted:     {category.PrintedIn},
	category.HouseType:     {category.House, category.Type},
	category.HouseTrait:    {category.House, category.Trait},
	category.TypeKeyword:   {category.Type, category.Keyword},
	category.House:         {category.HouseType, category.HouseTrait},
	category.Type:          {category.HouseType, category.TypeKeyword},
	category.Trait:         {category.HouseTrait},
	category.Keyword:       {category.TypeKeyword},
	category.Packet:        {category.Connected},
	category.Connected:     {category.Packet},
}

// conflicts reports whether a family is blocked by a chosen family.
func conflicts(f category.Family, chosen []category.Family) bool {
	for _, c := range chosen {
		if slices.Contains(blocked[f], c) {
			return true
		}
	}

	return false
}

// pickWeighted picks a family by weight.
func pickWeighted(rng *rand.Rand, choices []familyChoice) familyChoice {
	total := 0.0
	for _, c := range choices {
		total += c.weight
	}

	r := rng.Float64() * total
	for _, c := range choices {
		if r < c.weight {
			return c
		}

		r -= c.weight
	}

	return choices[len(choices)-1]
}

// Options change one Generate call.
type Options struct {
	// AvoidFamilies are families with one category that the call must not
	// use.
	AvoidFamilies map[category.Family]bool
	// AvoidKeys are categories that the call must not use.
	AvoidKeys map[string]bool
}

// empty reports whether the options avoid nothing.
func (o Options) empty() bool { return len(o.AvoidFamilies) == 0 && len(o.AvoidKeys) == 0 }

// filter returns the families and categories that the options allow, with
// the weight of each family unchanged.
func (g *Generator) filter(fams []familyChoice, o Options) []familyChoice {
	if o.empty() {
		return fams
	}

	var out []familyChoice

	for _, f := range fams {
		if o.AvoidFamilies[f.family] {
			continue
		}

		f.cats = slices.DeleteFunc(
			slices.Clone(f.cats),
			func(k int) bool { return o.AvoidKeys[g.cat.Categories[k].Key] },
		)
		if len(f.cats) > 0 {
			out = append(out, f)
		}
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

	if g.sameMeaning(c.cats) {
		return c, false
	}

	var titles picked

	// At most one group takes a red herring on purpose.
	herringGroup := -1
	if rng.IntN(herringOdds) == 0 {
		herringGroup = rng.IntN(Groups)
	}

	// A compound answer gets 1 or 2 near misses on purpose: cards of other
	// groups that match one half of it.
	compound, wantNear := -1, 0

	for gi, k := range c.cats {
		if len(g.cat.Categories[k].Parents) == 2 {
			compound, wantNear = gi, 1+rng.IntN(2)
		}
	}

	for _, gi := range rng.Perm(Groups) {
		cat := g.cat.Categories[c.cats[gi]]
		n := 0

		if compound >= 0 && gi != compound && wantNear > 0 {
			if e, ok := g.pickHalf(
				rng,
				cat.Members,
				c.cats,
				gi,
				c.cats[compound],
				&titles,
				refs,
			); ok {
				c.entries[gi][n] = e
				n++
				wantNear--
			}
		}

		if gi == herringGroup && n < 4 {
			other := c.cats[(gi+1+rng.IntN(Groups-1))%Groups]
			if e, ok := g.pickIn(rng, cat.Members, other, &titles, refs); ok {
				c.entries[gi][n] = e
				n++
			}
		}

		for tries := 0; n < 4; tries++ {
			if tries > 40 {
				return c, false
			}

			e := cat.Members[rng.IntN(len(cat.Members))]
			if !g.usable(e, &titles, refs) || g.inOther(e, c.cats, gi) {
				continue
			}

			c.entries[gi][n] = e
			n++
			titles.add(g.titleID[e])
		}
	}

	return c, true
}

// pickIn picks a member that is also in category other.
func (g *Generator) pickIn(
	rng *rand.Rand,
	members []int,
	other int,
	titles *picked,
	refs bool,
) (int, bool) {
	for range herringTries {
		e := members[rng.IntN(len(members))]
		if g.in(e, other) && g.usable(e, titles, refs) {
			titles.add(g.titleID[e])

			return e, true
		}
	}

	return 0, false
}

// usable reports whether an entry can join the puzzle: its title is new, and
// it is not a reference card unless refs allows them.
func (g *Generator) usable(e int, titles *picked, refs bool) bool {
	en := g.cat.Entries[e]

	return !titles.has(g.titleID[e]) && (refs || !en.Reference)
}

// evaluator checks and scores candidates. It keeps its buffers between
// calls.
type evaluator struct {
	// masks holds the mask of each category on the board, by category
	// index. touched lists the categories with a mask, so a new candidate
	// clears only those.
	masks   []uint16
	touched []int
	list    []uint16
	counter solver.Counter
}

// evaluate checks the rules and returns the score of a good candidate.
func (ev *evaluator) evaluate(g *Generator, c *candidate) (int, bool) {
	if len(ev.masks) != len(g.cat.Categories) {
		ev.masks = make([]uint16, len(g.cat.Categories))
	}

	for _, k := range ev.touched {
		ev.masks[k] = 0
	}

	ev.touched = ev.touched[:0]

	var groups [Groups]uint16

	for gi := range Groups {
		for i, e := range c.entries[gi] {
			bit := uint16(1) << (gi*4 + i)
			groups[gi] |= bit

			for _, k := range g.evalCats[e] {
				if ev.masks[k] == 0 {
					ev.touched = append(ev.touched, k)
				}

				ev.masks[k] |= bit
			}
		}
	}

	c.herrings, c.nearMisses = 0, 0

	for gi, k := range c.cats {
		m := g.boardMask(c, k)
		if m&groups[gi] != groups[gi] || bits.OnesCount16(m) > MaxMatch {
			return 0, false
		}

		c.herrings += bits.OnesCount16(m) - 4

		if p := g.cat.Categories[k].Parents; len(p) == 2 {
			once := (g.boardMask(c, p[0]) ^ g.boardMask(c, p[1])) &^ m &^ groups[gi]
			c.nearMisses += bits.OnesCount16(once)
		}
	}

	if c.herrings > MaxHerrings {
		return 0, false
	}

	ev.list = ev.list[:0]
	for _, k := range ev.touched {
		ev.list = append(ev.list, ev.masks[k])
	}

	if ev.counter.Count(ev.list, solver.Full, 2) != 1 {
		return 0, false
	}

	return ev.score(g, c, groups), true
}

// score rates a good candidate. Red herrings and near misses raise it. A
// group that a category of an easier tier also covers lowers it, because
// the group is then easier than its color says.
func (ev *evaluator) score(g *Generator, c *candidate, groups [Groups]uint16) int {
	// A card that matches one half of a compound answer is the best kind of
	// near miss: it looks right and is not.
	score := nearMissPoints * min(c.nearMisses, 2)

	near := 0

	for _, k := range ev.touched {
		m := ev.masks[k]
		if g.broad[k] || slices.Contains(c.cats[:], k) || bits.OnesCount16(m) < 4 {
			continue
		}

		for gi := range Groups {
			if m&groups[gi] == groups[gi] && !g.implied(c.cats[gi], k) {
				tier := g.cat.Categories[k].Tier
				if tier < category.Tier(gi) {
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
		gr := Group{Key: cat.Key, Family: cat.Family, Tier: category.Tier(gi)}

		var titles []string

		for i, e := range c.entries[gi] {
			p := pos[gi*4+i]
			shown := g.cat.Entries[e].Print
			if cat.Family == category.PrintedIn {
				shown = g.printingIn(e, cat.Key[len(category.PrintedIn)+1:])
			}

			out.Cards[p] = g.copyCard(e, shown)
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
func (g *Generator) copyCard(e int, p *card.Printing) Card {
	cd := g.cat.Entries[e].Card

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
// A label is in sentence case: the first letter is a capital, and a name
// (house, trait, set, artist, card title, keyword) keeps its own case.
func Label(c category.Category, titles []string) string {
	l, ok := label(c, titles)
	if !ok {
		return c.Key
	}

	r, n := utf8.DecodeRuneInString(l)

	return string(unicode.ToUpper(r)) + l[n:]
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
	case category.PowerShape:
		return c.Value, true
	case category.FirstLetter:
		return `Starts with "` + c.Value + `"`, true
	case category.Connected:
		return c.Value, true
	case category.Packet:
		return "Menagerie packet: " + c.Value, true
	case category.MutantHalf:
		return "Mutants with " + article(c.Value) + " " + c.Value + " half", true
	case category.Character:
		return c.Value + " is in the art", true
	case category.PrintedIn:
		return "Printed in " + c.Value, true
	case category.HouseType, category.HouseTrait, category.TypeKeyword:
		return c.Value, true
	case category.Armor:
		return "Armor " + c.Value, true
	case category.Aember:
		return "Æmber bonus " + c.Value, true
	case category.FirstSet:
		return "First set: " + c.Value, true
	case category.Artist:
		return "Artist: " + c.Value, true
	case category.Rarity:
		return "Rarity: " + c.Value, true
	case category.Enhance:
		return "Enhance: " + c.Value, true
	case category.Special:
		return c.Value, true
	case category.RulesTerm:
		return "Rules text: " + c.Value, true
	}

	l, ok := fixedLabels[c.Family]

	return l, ok
}

// fixedLabels are the labels of the families with one category.
var fixedLabels = map[category.Family]string{
	category.Anomaly:          "Anomaly",
	category.Number:           "Title has a number",
	category.Color:            "Title has a color",
	category.Animal:           "Title has an animal",
	category.BodyPart:         "Title has a body part",
	category.Weapon:           "Title has a weapon",
	category.Alliteration:     "Alliterative title",
	category.Robot:            "Leetspeak name",
	category.Idiom:            "Idiom or common phrase",
	category.Pun:              "Pun title",
	category.HasFlavor:        "Has flavor text",
	category.Mentions:         "Names another card",
	category.Rank:             "Title has a rank or honorific",
	category.HouseTitle:       "Title names a house",
	category.FlavorSpeaker:    "Flavor quote with a speaker",
	category.Reprinted:        "Printed in " + strconv.Itoa(category.ReprintSets) + "+ sets",
	category.ReprintedAnomaly: "Reprinted anomaly",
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

// familyCooldown is how many recent days block every family of the easy
// and the very hard tier, so house and type, or artist, do not come up day
// after day.
const familyCooldown = 2

// Cooldown returns the options that keep a daily puzzle from repeating the
// recent days, newest first:
//
//   - every category of the recent puzzles;
//   - every family with one category that they used;
//   - every easy and very hard family of the last familyCooldown days.
func (g *Generator) Cooldown(recent []Content) Options {
	opts := Options{AvoidFamilies: map[category.Family]bool{}, AvoidKeys: map[string]bool{}}

	single := map[category.Family]bool{}

	for _, fams := range g.families {
		for _, f := range fams {
			single[f.family] = f.single
		}
	}

	for i := range recent {
		for _, gr := range recent[i].Groups {
			opts.AvoidKeys[gr.Key] = true

			if single[gr.Family] {
				opts.AvoidFamilies[gr.Family] = true
			}

			if i < familyCooldown && (gr.Tier == category.Easy || gr.Tier == category.VeryHard) {
				opts.AvoidFamilies[gr.Family] = true
			}
		}
	}

	return opts
}

// pickHalf picks a member that matches exactly one parent of the compound
// category, and not the compound itself: for "Logos creatures", a Logos
// action or a Brobnar creature.
func (g *Generator) pickHalf(
	rng *rand.Rand,
	members []int,
	cats [Groups]int,
	gi, compound int,
	titles *picked,
	refs bool,
) (int, bool) {
	parents := g.cat.Categories[compound].Parents

	for range herringTries {
		e := members[rng.IntN(len(members))]
		if g.in(e, compound) || !g.usable(e, titles, refs) || g.inOther(e, cats, gi) {
			continue
		}

		if g.in(e, parents[0]) != g.in(e, parents[1]) {
			titles.add(g.titleID[e])

			return e, true
		}
	}

	return 0, false
}

// printingIn returns the printing of an entry in a set, for a "Printed in"
// answer: the set symbol on the board is a small hint. It prefers a printing
// with an image that is not an anomaly or a maverick render, then one with
// the artist and rarity of the default printing. Without a printing in the
// set it keeps the default printing.
func (g *Generator) printingIn(e int, set string) *card.Printing {
	en := g.cat.Entries[e]

	var best *card.Printing

	bestScore := -1

	for i := range en.Card.Printings {
		p := &en.Card.Printings[i]
		if p.Set != set || p.Image == "" {
			continue
		}

		score := 0
		if !p.Anomaly && !p.Maverick {
			score += 4
		}

		if p.Artist == en.Print.Artist && p.Rarity == en.Print.Rarity {
			score += 2
		}

		if score > bestScore {
			best, bestScore = p, score
		}
	}

	if best == nil {
		return en.Print
	}

	return best
}

// inOther reports whether an entry is in the answer category of another
// group. Such a card is a red herring, and a puzzle has at most one, which
// try plants on purpose; so the plain picks leave them out.
func (g *Generator) inOther(e int, cats [Groups]int, gi int) bool {
	for j, k := range cats {
		if j != gi && g.in(e, k) {
			return true
		}
	}

	return false
}

// article returns "an" before a word that starts with a vowel, else "a".
func article(word string) string {
	if word != "" && strings.ContainsRune("AEIOUaeiou", rune(word[0])) {
		return "an"
	}

	return "a"
}
