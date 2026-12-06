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
	"fmt"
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
	// Families added on 2026-12-01.
	Enhance          Family = "enhance"
	Special          Family = "special"
	RulesTerm        Family = "rulesterm"
	Mentions         Family = "mentions"
	Rank             Family = "rank"
	HouseTitle       Family = "housetitle"
	FlavorSpeaker    Family = "flavorspeaker"
	Reprinted        Family = "reprinted"
	ReprintedAnomaly Family = "reprintedanomaly"
	Connected        Family = "connected"
	PowerShape       Family = "powershape"
	Character        Family = "character"
	PrintedIn        Family = "printedin"
	HouseType        Family = "housetype"
	HouseTrait       Family = "housetrait"
	TypeKeyword      Family = "typekeyword"
	HasFlavor        Family = "hasflavor"
	FirstLetter      Family = "firstletter"
	// Packet is a Menagerie packet: the cards of its rule model.
	Packet Family = "packet"
	// MutantHalf is a house of one half of a mutant title: "Dino-Bot" has a
	// Saurian half and a Logos half.
	MutantHalf Family = "mutanthalf"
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
	{FirstLetter, Easy},
	{Power, Easy},
	{Armor, Easy},
	{HasFlavor, Easy},
	{Trait, Medium},
	{Keyword, Medium},
	{Ability, Medium},
	{PowerShape, Medium},
	{Aember, Medium},
	{Enhance, Medium},
	{RulesTerm, Medium},
	{HouseType, Medium},
	{HouseTrait, Medium},
	{TypeKeyword, Medium},
	{FirstSet, Hard},
	{Rarity, Hard},
	{Anomaly, Hard},
	{Number, Hard},
	{Color, Hard},
	{Animal, Hard},
	{BodyPart, Hard},
	{Weapon, Hard},
	{Special, Hard},
	{Rank, Hard},
	{MutantHalf, Hard},
	{Artist, VeryHard},
	{Alliteration, VeryHard},
	{Robot, VeryHard},
	{Idiom, VeryHard},
	{Pun, VeryHard},
	{Mentions, VeryHard},
	{HouseTitle, VeryHard},
	{FlavorSpeaker, VeryHard},
	{Reprinted, VeryHard},
	{ReprintedAnomaly, VeryHard},
	{Connected, VeryHard},
	{Character, VeryHard},
	{PrintedIn, VeryHard},
	{Packet, VeryHard},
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
	// NoAnswer is true for a category that counts for uniqueness but is
	// never an answer.
	NoAnswer bool
	// Parents are the two category indexes of a compound category, such as
	// "House: Logos" and "Type: Creature" for "Logos creatures".
	Parents []int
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
	// parents are the keys of the two categories of a compound.
	parents []string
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
	noAnswer := map[string]bool{}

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

	for _, g := range c.connectedGroups() {
		key := string(Connected) + ":" + g.lead
		members[key] = g.members
		info[key] = fact{family: Connected, value: g.lead, label: g.name}

		if g.skip {
			noAnswer[key] = true
		}
	}

	for _, g := range c.packetGroups(ds.Packets) {
		key := string(Packet) + ":" + Fold(g.name)
		members[key] = g.members
		info[key] = fact{family: Packet, value: Fold(g.name), label: g.name}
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
			Key:      k,
			Family:   f.family,
			Tier:     TierOf(f.family),
			Value:    f.label,
			Members:  members[k],
			NoAnswer: noAnswer[k],
		})
		c.byKey[k] = idx

		for _, m := range members[k] {
			c.ByEntry[m] = append(c.ByEntry[m], idx)
		}
	}

	c.linkCompounds(info)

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
// printing with an image that is neither an anomaly nor a maverick render.
// A card that began as an anomaly and was reprinted in a house so shows its
// house printing. Without such a printing it takes the oldest that is not a
// maverick render (an anomaly-only card), then the oldest with an image. It
// returns nil when no printing has an image.
func DefaultPrinting(cd *card.Card) *card.Printing {
	var plain, noMaverick, first *card.Printing

	for i := range cd.Printings {
		p := &cd.Printings[i]
		if p.Image == "" {
			continue
		}

		if first == nil {
			first = p
		}

		if !p.Maverick && noMaverick == nil {
			noMaverick = p
		}

		if !p.Maverick && !p.Anomaly && plain == nil {
			plain = p
		}
	}

	switch {
	case plain != nil:
		return plain
	case noMaverick != nil:
		return noMaverick
	default:
		return first
	}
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

	for _, name := range characterTitles[folded] {
		add(Character, Fold(name), name)
	}

	if l, ok := firstLetter(cd.Title); ok {
		add(FirstLetter, l, strings.ToUpper(l))
	}

	for _, s := range printedSets(cd) {
		add(PrintedIn, s, c.setName(s))
	}

	if cd.Printings[0].Set != "" {
		add(FirstSet, cd.Printings[0].Set, c.setName(cd.Printings[0].Set))
	}

	if r := e.Print.Rarity; r != "" && r != "Anomaly" && r != "Token Creature" {
		add(Rarity, strings.ToLower(r), r)
	}

	if strings.TrimSpace(e.Print.Flavor) != "" {
		add(HasFlavor, "", "")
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
		{Rank, len(words) > 0 && rankWords[words[0]] && !notRanks[folded]},
		{HouseTitle, c.namesHouse(folded)},
		{FlavorSpeaker, speaker.MatchString(strings.TrimSpace(e.Print.Flavor))},
		{Reprinted, distinctSets(cd) >= ReprintSets},
		{ReprintedAnomaly, reprintedAnomaly(cd)},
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

	for _, h := range mutantHalves(cd.Title) {
		add(MutantHalf, h, c.label("houses", h))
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

		if cd.Armor > 0 && cd.Power.N == cd.Armor {
			add(PowerShape, "eqarmor", "Power equals armor")
		}

		if cd.Power.N >= BigPower {
			add(PowerShape, "big", fmt.Sprintf("Big creatures (power %d+)", BigPower))
		}
	}

	if cd.Armor > 0 {
		n := strconv.Itoa(cd.Armor)
		add(Armor, n, n)
	}

	if cd.Aember > 0 {
		n := strconv.Itoa(cd.Aember)
		add(Aember, n, n)
	}

	for k, n := range cd.Enhance {
		if n > 0 && enhanceIcons[k] {
			add(Enhance, k, c.label("enhance", k))
		}
	}

	for _, f := range cd.Flags {
		if l, ok := specialKinds[f]; ok {
			add(Special, f, l)
		}
	}

	text := rulesText(cd.Text)
	for _, rt := range rulesTerms {
		if rt.re.MatchString(text) {
			add(RulesTerm, rt.value, rt.label)
		}
	}

	if len(cd.Mentions) > 0 {
		add(Mentions, "", "")
	}

	out = append(out, c.compoundFacts(cd.House, cd.Type, cd.Traits, cd.Keywords)...)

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

// namesHouse reports whether a folded title has a house name as words, such
// as "Hand of Dis" or "Star Alliance Plant".
func (c *Catalog) namesHouse(folded string) bool {
	padded := " " + folded + " "

	for _, name := range c.Labels["houses"] {
		if f := Fold(name); f != "" && strings.Contains(padded, " "+f+" ") {
			return true
		}
	}

	return false
}

// distinctSets counts the sets that printed the card.
func distinctSets(cd *card.Card) int {
	seen := map[string]bool{}
	for _, p := range cd.Printings {
		seen[p.Set] = true
	}

	return len(seen)
}

// reprintedAnomaly reports whether a card has an anomaly printing and a
// printing that is not an anomaly.
func reprintedAnomaly(cd *card.Card) bool {
	var anomaly, plain bool

	for _, p := range cd.Printings {
		if p.Anomaly {
			anomaly = true
		} else {
			plain = true
		}
	}

	return anomaly && plain
}

// printedSets returns each set that printed the card, once, oldest first.
func printedSets(cd *card.Card) []string {
	var out []string

	for _, p := range cd.Printings {
		if p.Set != "" && !slices.Contains(out, p.Set) {
			out = append(out, p.Set)
		}
	}

	return out
}
