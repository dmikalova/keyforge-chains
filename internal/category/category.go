// Package category builds the catalog of every category from the card
// dataset. A category is a set of cards that share one fact, such as a house,
// a power or an artist. The generator picks answer categories from the
// catalog, and the solver uses the whole catalog to check that a puzzle has
// one answer.
//
// To add a family, add it to Families and give it a case in facts. The
// mechanics categories will come in this way.
package category

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
)

// Tier is how hard a group is. Each puzzle has one group of each tier.
type Tier int

// The tiers, from easy to very hard.
const (
	Easy Tier = iota
	Medium
	Hard
	VeryHard
)

// Tiers lists the tiers in order.
var Tiers = []Tier{Easy, Medium, Hard, VeryHard}

// String returns the name of the tier.
func (t Tier) String() string {
	switch t {
	case Easy:
		return "easy"
	case Medium:
		return "medium"
	case Hard:
		return "hard"
	default:
		return "very hard"
	}
}

// Color returns the name of the tier's color, as in Connections.
func (t Tier) Color() string {
	switch t {
	case Easy:
		return "yellow"
	case Medium:
		return "green"
	case Hard:
		return "blue"
	default:
		return "purple"
	}
}

// Family is a kind of category. A puzzle has at most one group of each
// family.
type Family string

// The families.
const (
	House        Family = "house"
	Type         Family = "type"
	TitleWord    Family = "titleword"
	Trait        Family = "trait"
	Keyword      Family = "keyword"
	Ability      Family = "ability"
	Power        Family = "power"
	Armor        Family = "armor"
	Aember       Family = "aember"
	FirstSet     Family = "set"
	Rarity       Family = "rarity"
	Anomaly      Family = "anomaly"
	Number       Family = "number"
	Color        Family = "color"
	Animal       Family = "animal"
	BodyPart     Family = "bodypart"
	Weapon       Family = "weapon"
	Artist       Family = "artist"
	Alliteration Family = "alliteration"
	Robot        Family = "robot"
	Idiom        Family = "idiom"
	Pun          Family = "pun"
)

// FamilyInfo is a family and its tier.
type FamilyInfo struct {
	Family Family
	Tier   Tier
}

// Families is every family with its tier. The generator picks a family of a
// tier first, then a category of that family.
var Families = []FamilyInfo{
	{House, Easy},
	{Type, Easy},
	{TitleWord, Easy},
	{Trait, Medium},
	{Keyword, Medium},
	{Ability, Medium},
	{Power, Medium},
	{Armor, Medium},
	{Aember, Medium},
	{FirstSet, Hard},
	{Rarity, Hard},
	{Anomaly, Hard},
	{Number, Hard},
	{Color, Hard},
	{Animal, Hard},
	{BodyPart, Hard},
	{Weapon, Hard},
	{Artist, VeryHard},
	{Alliteration, VeryHard},
	{Robot, VeryHard},
	{Idiom, VeryHard},
	{Pun, VeryHard},
}

// TierOf returns the tier of a family.
func TierOf(f Family) Tier {
	for _, fi := range Families {
		if fi.Family == f {
			return fi.Tier
		}
	}

	return VeryHard
}

// MinTitleWord is how many distinct titles a word needs to be a shared
// title word.
const MinTitleWord = 5

// Entry is one card of the pool with its fixed printing.
type Entry struct {
	Card *card.Card
	// Print is the printing that the puzzle shows.
	Print *card.Printing
	// Reference is true for an archon power, a prophecy or the tide. It is
	// never a category.
	Reference bool
}

// Category is a set of entries that share one fact.
type Category struct {
	// Key is "<family>:<value>", or the family for a family with one category.
	Key    string
	Family Family
	Tier   Tier
	// Value is the fact in words for people, such as "Brobnar" or "3".
	Value string
	// Members are the entry indexes, in order.
	Members []int
}

// Catalog is every entry and every category of a dataset.
type Catalog struct {
	Version    string
	Entries    []Entry
	Categories []Category
	// ByEntry lists the category indexes of each entry, in order.
	ByEntry [][]int
	byKey   map[string]int
	// SetNames maps a set slug to its name.
	SetNames map[string]string
	// Labels are the dataset's names by kind and value.
	Labels map[string]map[string]string
}

// fact is one category that an entry is in.
type fact struct {
	family Family
	value  string
	label  string
}

// Build makes the catalog of a dataset.
func Build(ds *card.Dataset) *Catalog {
	c := &Catalog{
		Version:  ds.Version,
		byKey:    map[string]int{},
		SetNames: map[string]string{},
		Labels:   ds.Labels,
	}

	for _, s := range ds.Sets {
		c.SetNames[s.Slug] = s.Name
	}

	for i := range ds.Cards {
		cd := &ds.Cards[i]

		p := DefaultPrinting(cd)
		if p == nil {
			continue
		}

		c.Entries = append(c.Entries, Entry{Card: cd, Print: p, Reference: cd.Type == "reference"})
	}

	shared := c.sharedWords()
	members := map[string][]int{}
	info := map[string]fact{}

	for i, e := range c.Entries {
		for _, f := range c.facts(e, shared) {
			key := string(f.family)
			if f.value != "" {
				key += ":" + f.value
			}

			if l := members[key]; len(l) > 0 && l[len(l)-1] == i {
				continue
			}

			members[key] = append(members[key], i)
			info[key] = f
		}
	}

	keys := make([]string, 0, len(members))
	for k := range members {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	c.ByEntry = make([][]int, len(c.Entries))

	for _, k := range keys {
		f := info[k]
		idx := len(c.Categories)
		c.Categories = append(c.Categories, Category{
			Key:     k,
			Family:  f.family,
			Tier:    TierOf(f.family),
			Value:   f.label,
			Members: members[k],
		})
		c.byKey[k] = idx

		for _, m := range members[k] {
			c.ByEntry[m] = append(c.ByEntry[m], idx)
		}
	}

	return c
}

// Index returns the index of the category with the key.
func (c *Catalog) Index(key string) (int, bool) {
	i, ok := c.byKey[key]

	return i, ok
}

// In reports whether entry e is in category k.
func (c *Catalog) In(e, k int) bool {
	_, ok := slices.BinarySearch(c.ByEntry[e], k)

	return ok
}

// DefaultPrinting returns the printing that a puzzle shows: the oldest
// printing with an image that is not a maverick render. It returns the oldest
// printing with an image when all are maverick renders, and nil when no
// printing has an image.
func DefaultPrinting(cd *card.Card) *card.Printing {
	var fallback *card.Printing

	for i := range cd.Printings {
		p := &cd.Printings[i]
		if p.Image == "" {
			continue
		}

		if !p.Maverick {
			return p
		}

		if fallback == nil {
			fallback = p
		}
	}

	return fallback
}

// sharedWords returns the title words that MinTitleWord or more distinct
// titles have, with the word as a title prints it.
func (c *Catalog) sharedWords() map[string]string {
	titlesOf := map[string]map[string]bool{}
	shown := map[string]string{}

	for _, e := range c.Entries {
		for _, w := range displayWords(e.Card.Title) {
			f := Fold(w)
			if f == "" || stopWords[f] || len(f) < 2 || allDigits(f) {
				continue
			}

			if titlesOf[f] == nil {
				titlesOf[f] = map[string]bool{}
			}

			titlesOf[f][e.Card.Title] = true

			if _, ok := shown[f]; !ok {
				shown[f] = Capitalize(w)
			}
		}
	}

	out := map[string]string{}

	for f, ts := range titlesOf {
		if len(ts) >= MinTitleWord {
			out[f] = shown[f]
		}
	}

	return out
}

// displayWords splits a title as Words does, but keeps each word as printed.
func displayWords(title string) []string {
	return strings.FieldsFunc(title, func(r rune) bool {
		return Fold(string(r)) == "" && r != 'Æ' && r != 'æ'
	})
}

// facts returns the categories that an entry is in.
func (c *Catalog) facts(e Entry, shared map[string]string) []fact {
	cd := e.Card
	words := Words(cd.Title)
	folded := strings.Join(words, " ")

	var out []fact

	add := func(f Family, value, label string) {
		out = append(out, fact{family: f, value: value, label: label})
	}

	if !e.Reference {
		out = append(out, c.cardFacts(cd)...)
	}

	if cd.Printings[0].Set != "" {
		add(FirstSet, cd.Printings[0].Set, c.setName(cd.Printings[0].Set))
	}

	if r := e.Print.Rarity; r != "" && r != "Anomaly" && r != "Token Creature" {
		add(Rarity, strings.ToLower(r), r)
	}

	if e.Print.Anomaly {
		add(Anomaly, "", "")
	}

	if a := strings.TrimSpace(e.Print.Artist); a != "" {
		add(Artist, Fold(a), a)
	}

	seen := map[string]bool{}

	for _, w := range words {
		if s, ok := shared[w]; ok && !seen[w] {
			seen[w] = true

			add(TitleWord, w, s)
		}
	}

	for _, wp := range []struct {
		family Family
		ok     bool
	}{
		{Number, hasNumber(words)},
		{Color, hasWord(words, colorWords)},
		{Animal, hasWord(words, animalWords)},
		{BodyPart, hasWord(words, bodyPartWords)},
		{Weapon, hasWord(words, weaponWords)},
		{Alliteration, alliterative(words)},
		{Robot, robotTitles[folded]},
		{Idiom, idiomTitles[folded]},
		{Pun, punTitles[folded]},
	} {
		if wp.ok {
			add(wp.family, "", "")
		}
	}

	return out
}

// cardFacts returns the categories of the card's game data. A reference card
// has none.
func (c *Catalog) cardFacts(cd *card.Card) []fact {
	var out []fact

	add := func(f Family, value, label string) {
		out = append(out, fact{family: f, value: value, label: label})
	}

	if cd.House != "" {
		add(House, cd.House, c.label("houses", cd.House))
	}

	if cd.Type != "" {
		add(Type, cd.Type, c.label("types", cd.Type))
	}

	for _, t := range cd.Traits {
		add(Trait, t, c.label("traits", t))
	}

	for k := range cd.Keywords {
		add(Keyword, k, titleCase(k))
	}

	for _, a := range cd.Abilities {
		add(Ability, a, c.label("abilities", a))
	}

	if cd.Power != nil && !cd.Power.X && cd.Type == "creature" {
		n := strconv.Itoa(cd.Power.N)
		add(Power, n, n)
	}

	if cd.Armor > 0 {
		n := strconv.Itoa(cd.Armor)
		add(Armor, n, n)
	}

	if cd.Aember > 0 {
		n := strconv.Itoa(cd.Aember)
		add(Aember, n, n)
	}

	slices.SortFunc(out, func(a, b fact) int {
		return strings.Compare(string(a.family)+":"+a.value, string(b.family)+":"+b.value)
	})

	return out
}

func (c *Catalog) label(kind, value string) string {
	if l := c.Labels[kind][value]; l != "" {
		return l
	}

	return titleCase(value)
}

func (c *Catalog) setName(slug string) string {
	if n := c.SetNames[slug]; n != "" {
		return n
	}

	return slug
}

// titleCase capitalizes the first letter of each word, by rune, so a word
// that starts with Æ or a bracket works, and a letter after an apostrophe
// stays: "j'reen" is "J'reen".
func titleCase(s string) string {
	return Capitalize(strings.Join(strings.Fields(s), " "))
}
