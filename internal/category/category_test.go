package category_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/fixture"
)

func TestFold(t *testing.T) {
	tests := map[string]string{
		"Æmber-vac":               "aember vac",
		"Lærie of the Lake":       "laerie of the lake",
		"Duck, Duck, Superb Duck": "duck duck superb duck",
		"3LL-I0T":                 "3ll i0t",
		"Don’t Believe Your Eyes": "don t believe your eyes",
		"Bleă-Fŏrh":               "blea forh",
		"  ":                      "",
	}

	for in, want := range tests {
		if got := category.Fold(in); got != want {
			t.Errorf("Fold(%q) = %q, want %q", in, got, want)
		}
	}
}

// keys returns the category keys of the card with the title.
func keys(t *testing.T, cat *category.Catalog, title string) []string {
	t.Helper()

	for i, e := range cat.Entries {
		if e.Card.Title != title {
			continue
		}

		var out []string
		for _, k := range cat.ByEntry[i] {
			out = append(out, cat.Categories[k].Key)
		}

		return out
	}

	t.Fatalf("no card %q", title)

	return nil
}

func TestFacts(t *testing.T) {
	cat := category.Build(fixture.Dataset(1))

	tests := []struct {
		title string
		has   []string
		not   []string
	}{
		{"3LL-I0T", []string{"robot", "number"}, []string{"alliteration"}},
		{"Master of 2", []string{"number"}, []string{"robot"}},
		{"Bump in the Night", []string{"idiom"}, []string{"pun"}},
		{"Bomb-arang", []string{"pun", "weapon"}, nil},
		{"Baldric the Bold", []string{"alliteration"}, nil},
		{"Sleep with the Fishes", []string{"idiom", "animal"}, nil},
		{
			"Archon Power",
			[]string{"set:callofthearchons", "rarity:special"},
			[]string{"type:reference"},
		},
	}

	for _, tt := range tests {
		got := keys(t, cat, tt.title)

		for _, k := range tt.has {
			if !slices.Contains(got, k) {
				t.Errorf("%s: no %s in %v", tt.title, k, got)
			}
		}

		for _, k := range tt.not {
			if slices.Contains(got, k) {
				t.Errorf("%s: %s in %v", tt.title, k, got)
			}
		}
	}
}

func TestCatalogShape(t *testing.T) {
	cat := category.Build(fixture.Dataset(1))

	for i, c := range cat.Categories {
		if !slices.IsSorted(c.Members) || len(c.Members) == 0 {
			t.Errorf("%s: members %v", c.Key, c.Members)
		}

		if j, ok := cat.Index(c.Key); !ok || j != i {
			t.Errorf("Index(%s) = %d, %v", c.Key, j, ok)
		}

		if c.Tier != category.TierOf(c.Family) {
			t.Errorf("%s: tier %v", c.Key, c.Tier)
		}

		for _, m := range c.Members {
			if !cat.In(m, i) {
				t.Errorf("%s: In(%d) = false", c.Key, m)
			}
		}
	}

	// Every title word category has 5 or more distinct titles.
	for _, c := range cat.Categories {
		if c.Family != category.TitleWord {
			continue
		}

		titles := map[string]bool{}
		for _, m := range c.Members {
			titles[cat.Entries[m].Card.Title] = true
		}

		if len(titles) < category.MinTitleWord {
			t.Errorf("%s has %d titles", c.Key, len(titles))
		}
	}

	if _, ok := cat.Index("titleword:blaster"); !ok {
		t.Error("no titleword:blaster")
	}

	if _, ok := cat.Index("titleword:the"); ok {
		t.Error("a stop word is a title word")
	}
}

func TestTiers(t *testing.T) {
	names := map[category.Tier][2]string{
		category.Easy:     {"easy", "yellow"},
		category.Medium:   {"medium", "green"},
		category.Hard:     {"hard", "blue"},
		category.VeryHard: {"very hard", "purple"},
	}

	for tier, want := range names {
		if tier.String() != want[0] || tier.Color() != want[1] {
			t.Errorf("tier %d = %s %s", tier, tier.String(), tier.Color())
		}
	}

	if category.TierOf("unknown") != category.VeryHard {
		t.Error("an unknown family is not very hard")
	}
}

func TestDefaultPrinting(t *testing.T) {
	c := &card.Card{Printings: []card.Printing{
		{Set: "a"},
		{Set: "b", Image: "b.webp", Maverick: true},
		{Set: "c", Image: "c.webp"},
	}}

	if p := category.DefaultPrinting(c); p == nil || p.Set != "c" {
		t.Errorf("DefaultPrinting = %+v, want set c", p)
	}

	c.Printings = c.Printings[:2]
	if p := category.DefaultPrinting(c); p == nil || p.Set != "b" {
		t.Errorf("DefaultPrinting = %+v, want the maverick", p)
	}

	c.Printings = c.Printings[:1]
	if p := category.DefaultPrinting(c); p != nil {
		t.Errorf("DefaultPrinting = %+v, want nil", p)
	}
}

// TestHandListsMatchTheDataset checks that every title of the hand lists is
// a real title. It runs when CHAINS_DATASET names a dataset file.
func TestHandListsMatchTheDataset(t *testing.T) {
	path := os.Getenv("CHAINS_DATASET")
	if path == "" {
		t.Skip("CHAINS_DATASET is not set")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var ds card.Dataset
	if err := json.Unmarshal(raw, &ds); err != nil {
		t.Fatal(err)
	}

	titles := map[string]bool{}
	for _, c := range ds.Cards {
		titles[category.Fold(c.Title)] = true
	}

	for _, l := range category.HandLists() {
		for _, title := range l {
			if !titles[category.Fold(title)] {
				t.Errorf("hand list title %q is not in the dataset", title)
			}
		}
	}
}

// TestTitleWordsOnDataset logs the shared title words of a real dataset. It
// runs when CHAINS_DATASET names a dataset file.
func TestTitleWordsOnDataset(t *testing.T) {
	path := os.Getenv("CHAINS_DATASET")
	if path == "" {
		t.Skip("CHAINS_DATASET is not set")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var ds card.Dataset
	if err := json.Unmarshal(raw, &ds); err != nil {
		t.Fatal(err)
	}

	cat := category.Build(&ds)

	var words []string

	for _, c := range cat.Categories {
		if c.Family == category.TitleWord && len(c.Members) >= 4 {
			words = append(words, c.Value)
		}
	}

	t.Logf("%d title words: %v", len(words), words)
}

func TestTitleWordStopList(t *testing.T) {
	ds := fixture.Dataset(1)

	// Five titles for each word that the stop list leaves out, and for one
	// word that is also a house name, which stays.
	for i, w := range []string{"De", "All", "One", "Way", "Call", "Dr.", "Key", "Keys", "Mega", "Dis"} {
		for j := range category.MinTitleWord {
			c := ds.Cards[i*category.MinTitleWord+j]
			ds.Cards[i*category.MinTitleWord+j].Title = w + " " + c.Title
		}
	}

	cat := category.Build(ds)

	for _, w := range []string{"de", "all", "one", "way", "call", "dr", "key", "keys", "mega"} {
		if _, ok := cat.Index("titleword:" + w); ok {
			t.Errorf("%q is a shared title word", w)
		}
	}

	i, ok := cat.Index("titleword:dis")
	if !ok {
		t.Fatal("a word that is a house name was dropped")
	}

	if v := cat.Categories[i].Value; v != "Dis" {
		t.Errorf("the title word shows as %q", v)
	}
}

func TestTitleWordCapital(t *testing.T) {
	ds := fixture.Dataset(1)

	// The first title with the word has it in lower case.
	for j := range category.MinTitleWord {
		word := "Zorp"
		if j == 0 {
			word = "zorp"
		}

		ds.Cards[j].Title = ds.Cards[j].Title + " " + word
	}

	cat := category.Build(ds)

	i, ok := cat.Index("titleword:zorp")
	if !ok || cat.Categories[i].Value != "Zorp" {
		t.Errorf("title word = %+v", cat.Categories[i])
	}
}

func TestTraitLabels(t *testing.T) {
	ds := fixture.Dataset(1)
	ds.Labels["traits"] = map[string]string{"robot": "ROBOT"}

	cat := category.Build(ds)

	for key, want := range map[string]string{"trait:robot": "ROBOT", "trait:beast": "Beast"} {
		i, ok := cat.Index(key)
		if !ok || cat.Categories[i].Value != want {
			t.Errorf("%s = %q, want %q", key, cat.Categories[i].Value, want)
		}
	}
}

func TestCapitalize(t *testing.T) {
	for in, want := range map[string]string{
		`title has "imp"`: `Title Has "Imp"`,
		"___ blaster":     "___ Blaster",
		"æmber bonus 1":   "Æmber Bonus 1",
		"Keyword: AI":     "Keyword: AI",
		"":                "",
	} {
		if got := category.Capitalize(in); got != want {
			t.Errorf("Capitalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTraitCasing(t *testing.T) {
	ds := fixture.Dataset(1)
	ds.Labels["traits"] = map[string]string{"[redacted]": "[Redacted]", "ai": "AI"}

	for i, tr := range []string{"j'reen", "bräkken", "æmberling", "[redacted]", "ai"} {
		ds.Cards[i].Traits = []string{tr}
	}

	cat := category.Build(ds)

	for key, want := range map[string]string{
		"trait:j'reen":     "J'reen",
		"trait:bräkken":    "Bräkken",
		"trait:æmberling":  "Æmberling",
		"trait:[redacted]": "[Redacted]",
		"trait:ai":         "AI",
	} {
		i, ok := cat.Index(key)
		if !ok {
			t.Errorf("no %s", key)

			continue
		}

		if got := cat.Categories[i].Value; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
}

// realCards are real cards (keyforge-data), cut down to the fields that the
// new families read.
func realCards() []card.Card {
	pr := func(set string, anomaly bool, flavor string) card.Printing {
		return card.Printing{
			Set:     set,
			Number:  "001",
			Rarity:  "Rare",
			Image:   set + ".webp",
			Anomaly: anomaly,
			Flavor:  flavor,
		}
	}

	sets := func(n int) []card.Printing {
		names := []string{"callofthearchons", "ageofascension", "worldscollide", "massmutation",
			"darktidings", "windsofexchange", "grimreminders", "menagerie"}

		var out []card.Printing
		for _, s := range names[:n] {
			out = append(out, pr(s, false, ""))
		}

		return out
	}

	return []card.Card{
		{ID: "orbofwonder", Title: "Orb of Wonder", Type: "artifact", Printings: []card.Printing{
			pr(
				"worldscollide",
				true,
				"",
			),
			pr("massmutation", false, ""),
			pr("darktidings", false, ""),
		}},
		{
			ID:        "ghostform",
			Title:     "Ghostform",
			Type:      "creature",
			Printings: []card.Printing{pr("worldscollide", true, "")},
		},
		{ID: "anger", Title: "Anger", House: "brobnar", Type: "action", Printings: []card.Printing{
			pr(
				"callofthearchons",
				false,
				"“Don’t make them angry you say? Heh. The Brobnar are born angry.”\n—Old Bruno",
			),
		}, Mentions: []card.Mention{{ID: "oldbruno-shadows", Title: "Old Bruno"}}},
		{
			ID:    "troll",
			Title: "Troll",
			House: "brobnar",
			Type:  "creature",
			Printings: []card.Printing{
				pr("callofthearchons", false, "Don’t feed it, it’ll go away."),
			},
		},
		{
			ID:    "smaaash",
			Title: "Smaaash",
			House: "brobnar",
			Type:  "creature",
			Printings: []card.Printing{
				pr("callofthearchons", false, "“I’m not sure he knows any other words.”"),
			},
		},
		{
			ID:        "bosszarek",
			Title:     "Boss Zarek",
			House:     "shadows",
			Type:      "creature",
			Enhance:   map[string]int{"capture": 3},
			Printings: sets(1),
		},
		{
			ID:        "archlegatevaleria",
			Title:     "Archlegate Valeria",
			House:     "saurian",
			Type:      "creature",
			Enhance:   map[string]int{"saurian": 1},
			Printings: sets(1),
		},
		{
			ID:        "gigantor",
			Title:     "Gigantor",
			Type:      "creature",
			Flags:     []string{"gigantic"},
			Printings: sets(2),
		},
		{
			ID:        "armadrone",
			Title:     "Armadrone",
			House:     "logos",
			Type:      "creature",
			Flags:     []string{"eviltwin"},
			Printings: sets(2),
		},
		{
			ID:        "drescotera",
			Title:     "Dr. Escotera",
			House:     "logos",
			Type:      "creature",
			Printings: sets(7),
		},
		{ID: "drecker", Title: "Drecker", House: "logos", Type: "creature", Printings: sets(6)},
		{
			ID:        "generalorder24",
			Title:     "General Order 24",
			House:     "staralliance",
			Type:      "artifact",
			Printings: sets(1),
		},
		{ID: "handofdis", Title: "Hand of Dis", House: "dis", Type: "action", Printings: sets(8)},
		{
			ID:        "staralliance",
			Title:     "Star Alliance Plant",
			House:     "staralliance",
			Type:      "creature",
			Printings: sets(1),
		},
		{
			ID:        "shadowself",
			Title:     "Shadow Self",
			House:     "shadows",
			Type:      "creature",
			Printings: sets(1),
		},
		{
			ID:        "discombobulator",
			Title:     "Discombobulator",
			House:     "logos",
			Type:      "artifact",
			Printings: sets(1),
		},
	}
}

func TestNewFamiliesOnRealCards(t *testing.T) {
	ds := &card.Dataset{
		Cards: realCards(),
		Labels: map[string]map[string]string{
			"houses": {
				"brobnar":      "Brobnar",
				"dis":          "Dis",
				"logos":        "Logos",
				"shadows":      "Shadows",
				"saurian":      "Saurian",
				"staralliance": "Star Alliance",
			},
			"enhance": {"capture": "Capture"},
		},
	}
	cat := category.Build(ds)

	tests := []struct {
		key      string
		pos, neg []string
	}{
		{"reprintedanomaly", []string{"Orb of Wonder"}, []string{"Ghostform", "Anger"}},
		{"anomaly", []string{"Ghostform"}, []string{"Orb of Wonder", "Anger"}},
		{"flavorspeaker", []string{"Anger"}, []string{"Troll", "Smaaash"}},
		{"mentions", []string{"Anger"}, []string{"Troll", "Smaaash"}},
		{"hasflavor", []string{"Anger", "Troll", "Smaaash"}, []string{"Boss Zarek", "Ghostform"}},
		{"enhance:capture", []string{"Boss Zarek"}, []string{"Archlegate Valeria", "Troll"}},
		{"special:gigantic", []string{"Gigantor"}, []string{"Armadrone", "Troll"}},
		{"special:eviltwin", []string{"Armadrone"}, []string{"Gigantor", "Troll"}},
		{"rank", []string{"Dr. Escotera"}, []string{"Drecker", "Troll", "General Order 24"}},
		{
			"housetitle",
			[]string{"Hand of Dis", "Star Alliance Plant"},
			[]string{"Shadow Self", "Discombobulator"},
		},
		{"reprinted", []string{"Dr. Escotera", "Hand of Dis"}, []string{"Drecker", "Troll"}},
	}

	for _, tt := range tests {
		got := map[string]bool{}

		if i, ok := cat.Index(tt.key); ok {
			for _, m := range cat.Categories[i].Members {
				got[cat.Entries[m].Card.Title] = true
			}
		}

		for _, title := range tt.pos {
			if !got[title] {
				t.Errorf("%s does not have %s", tt.key, title)
			}
		}

		for _, title := range tt.neg {
			if got[title] {
				t.Errorf("%s has %s", tt.key, title)
			}
		}
	}

	if _, ok := cat.Index("enhance:saurian"); ok {
		t.Error("an Enhance house icon is a category")
	}

	if i, ok := cat.Index("enhance:capture"); !ok || cat.Categories[i].Value != "Capture" {
		t.Error("the Enhance label does not come from the dataset")
	}
}

func TestReprintedAnomalyShowsItsHousePrinting(t *testing.T) {
	for _, c := range realCards()[:2] {
		p := category.DefaultPrinting(&c)

		switch c.Title {
		case "Orb of Wonder":
			if p.Anomaly || p.Set != "massmutation" {
				t.Errorf("Orb of Wonder shows %s (anomaly %v)", p.Set, p.Anomaly)
			}
		case "Ghostform":
			if !p.Anomaly {
				t.Error("Ghostform lost its anomaly printing")
			}
		}
	}

	// "First set" stays the oldest set overall.
	cat := category.Build(&card.Dataset{Cards: realCards()[:1]})
	if _, ok := cat.Index("set:worldscollide"); !ok {
		t.Error("Orb of Wonder's first set is not World's Collide")
	}
}

func TestAnswerable(t *testing.T) {
	big := category.Category{Family: category.RulesTerm, Members: make([]int, 534)}
	skip := category.Category{Family: category.Connected, Members: make([]int, 4), NoAnswer: true}
	few := category.Category{
		Family:  category.FirstLetter,
		Members: make([]int, category.MinFirstLetter-1),
	}

	if !category.Answerable(big) {
		t.Error("a big category is not an answer")
	}

	if category.Answerable(skip) || category.Answerable(few) {
		t.Error("a uniqueness-only category or a rare first letter is an answer")
	}
}

// TestFamilyCountsOnDataset logs the categories with 4 or more cards of
// each family of a real dataset. It runs when CHAINS_DATASET names one.
func TestFamilyCountsOnDataset(t *testing.T) {
	path := os.Getenv("CHAINS_DATASET")
	if path == "" {
		t.Skip("CHAINS_DATASET is not set")
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	var ds card.Dataset
	if err := json.Unmarshal(raw, &ds); err != nil {
		t.Fatal(err)
	}

	cat := category.Build(&ds)
	counts := map[category.Family][]string{}

	for _, c := range cat.Categories {
		if len(c.Members) >= 4 {
			mark := ""
			if !category.Answerable(c) {
				mark = " (uniqueness only)"
			}

			counts[c.Family] = append(
				counts[c.Family],
				fmt.Sprintf("%s %d%s", c.Value, len(c.Members), mark),
			)
		}
	}

	for _, fi := range category.Families {
		t.Logf("%s: %d categories: %v", fi.Family, len(counts[fi.Family]), counts[fi.Family])
	}
}

func TestConnectedAndPowerOnRealCards(t *testing.T) {
	pr := []card.Printing{{Set: "callofthearchons", Number: "001", Image: "x.webp"}}
	horse := func(name string, others ...string) card.Card {
		return card.Card{ID: name, Title: name, House: "sanctum", Type: "creature", Printings: pr,
			Related: []card.Related{{Label: "Always together", Cards: others}}}
	}

	cards := []card.Card{
		horse(
			"Horseman of Death",
			"Horseman of Famine",
			"Horseman of Pestilence",
			"Horseman of War",
		),
		horse(
			"Horseman of Famine",
			"Horseman of Death",
			"Horseman of Pestilence",
			"Horseman of War",
		),
		horse(
			"Horseman of Pestilence",
			"Horseman of Death",
			"Horseman of Famine",
			"Horseman of War",
		),
		horse(
			"Horseman of War",
			"Horseman of Death",
			"Horseman of Famine",
			"Horseman of Pestilence",
		),
		// A Blasters thread is a cycle of shared title words: never a
		// connected group.
		{
			ID:        "Frane's Blaster",
			Title:     "Frane’s Blaster",
			Type:      "upgrade",
			Printings: pr,
			Related: []card.Related{
				{Label: "Blasters", Cards: []string{"a", "b", "c", "d"}},
			},
		},
		// Dr. Verokter: a creature with three cards always in its deck.
		{
			ID:        "Dr. Verokter",
			Title:     "Dr. Verokter",
			Type:      "creature",
			Printings: pr,
			Related: []card.Related{
				{
					Label: "Always with",
					Cards: []string{
						"Rooftop Laboratory",
						"Reckless Experimentation",
						"Groundbreaking Discovery",
					},
				},
			},
		},
		{ID: "Rooftop Laboratory", Title: "Rooftop Laboratory", Type: "artifact", Printings: pr},
		{
			ID:        "Reckless Experimentation",
			Title:     "Reckless Experimentation",
			Type:      "action",
			Printings: pr,
		},
		{
			ID:        "Groundbreaking Discovery",
			Title:     "Groundbreaking Discovery",
			Type:      "action",
			Printings: pr,
		},
		// Power: Bulwark-like 3/3, a big 9, and a plain 2 with 1 armor.
		{
			ID:        "even",
			Title:     "Even Ivan",
			Type:      "creature",
			Power:     &card.Power{N: 3},
			Armor:     3,
			Printings: pr,
		},
		{ID: "big", Title: "Gigantor", Type: "creature", Power: &card.Power{N: 9}, Printings: pr},
		{
			ID:        "small",
			Title:     "Troll",
			Type:      "creature",
			Power:     &card.Power{N: 2},
			Armor:     1,
			Printings: pr,
		},
	}

	cat := category.Build(&card.Dataset{Cards: cards})

	var connected []category.Category

	for _, c := range cat.Categories {
		if c.Family == category.Connected {
			connected = append(connected, c)
		}
	}

	if len(connected) != 2 {
		t.Fatalf("connected groups = %+v", connected)
	}

	names := []string{connected[0].Value, connected[1].Value}
	slices.Sort(names)

	if names[0] != "Cards that go together (Dr. Verokter)" || names[1] != "The Horsemen" {
		t.Errorf("names = %v", names)
	}

	for key, want := range map[string][]string{
		"powershape:eqarmor": {"Even Ivan"},
		"powershape:big":     {"Gigantor"},
	} {
		i, ok := cat.Index(key)
		if !ok {
			t.Fatalf("no %s", key)
		}

		var got []string
		for _, m := range cat.Categories[i].Members {
			got = append(got, cat.Entries[m].Card.Title)
		}

		if !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", key, got, want)
		}
	}
}

func TestCharacterArt(t *testing.T) {
	pr := []card.Printing{{Set: "callofthearchons", Number: "001", Image: "x.webp"}}

	var cards []card.Card
	for i, title := range []string{"Wild Wormhole", "Timequake", "In Here Somewhere…", "Whirlpool", "Troll"} {
		cards = append(
			cards,
			card.Card{ID: strconv.Itoa(i), Title: title, Type: "action", Printings: pr},
		)
	}

	cat := category.Build(&card.Dataset{Cards: cards})

	i, ok := cat.Index("character:opie")
	if !ok || len(cat.Categories[i].Members) != 4 || cat.Categories[i].Value != "Opie" {
		t.Fatalf("Opie = %+v", cat.Categories[i])
	}
}

func TestFirstLetter(t *testing.T) {
	for title, want := range map[string]string{
		"The Grim Reaper": "t",
		"Æmber Imp":       "a",
		"Ĕvil Eye":        "e",
		"[REDACTED]":      "",
		"3LL-I0T":         "",
		"1-2 Punch":       "",
		"“Lion” Bautrem":  "",
	} {
		pr := []card.Printing{{Set: "s", Number: "1", Image: "x.webp"}}
		cat := category.Build(
			&card.Dataset{
				Cards: []card.Card{{ID: "x", Title: title, Type: "action", Printings: pr}},
			},
		)

		got := ""

		for _, c := range cat.Categories {
			if c.Family == category.FirstLetter {
				got = c.Key[len("firstletter:"):]
			}
		}

		if got != want {
			t.Errorf("%q starts with %q, want %q", title, got, want)
		}
	}
}

func TestCompounds(t *testing.T) {
	pr := []card.Printing{{Set: "callofthearchons", Number: "001", Image: "x.webp"}}

	var cards []card.Card

	add := func(n int, house, typ string, traits []string, kw map[string]int) {
		for range n {
			cards = append(cards, card.Card{
				ID: strconv.Itoa(
					len(cards),
				),
				Title:     fmt.Sprint("Card ", len(cards)),
				House:     house,
				Type:      typ,
				Traits:    traits,
				Keywords:  kw,
				Printings: pr,
			})
		}
	}

	add(10, "brobnar", "creature", []string{"giant"}, map[string]int{"taunt": 0})
	add(1, "dis", "creature", []string{"giant"}, nil)
	add(6, "logos", "creature", []string{"human"}, nil)
	add(6, "sanctum", "creature", []string{"human"}, nil)
	add(4, "logos", "action", nil, nil)

	ds := &card.Dataset{Cards: cards, Labels: map[string]map[string]string{
		"houses": {"brobnar": "Brobnar", "dis": "Dis", "logos": "Logos", "sanctum": "Sanctum"},
		"types":  {"creature": "Creature", "action": "Action"},
	}}
	cat := category.Build(ds)

	for key, want := range map[string]struct {
		label  string
		answer bool
	}{
		"housetype:logos.creature":   {"Logos creatures", true},
		"housetype:logos.action":     {"Logos actions", true},
		"housetrait:sanctum.human":   {"Sanctum Humans", true},
		"housetrait:brobnar.giant":   {"Brobnar Giants", false}, // 10 of 11 giants
		"typekeyword:creature.taunt": {"Creatures with Taunt", true},
	} {
		i, ok := cat.Index(key)
		if !ok {
			t.Errorf("no %s", key)

			continue
		}

		c := cat.Categories[i]
		if c.Value != want.label || category.Answerable(c) != want.answer || len(c.Parents) != 2 {
			t.Errorf(
				"%s = %q answer %v parents %v",
				key,
				c.Value,
				category.Answerable(c),
				c.Parents,
			)
		}
	}

	if i, ok := cat.Index("housetype:logos.creature"); ok {
		p := cat.Categories[i].Parents
		if cat.Categories[p[0]].Key != "house:logos" ||
			cat.Categories[p[1]].Key != "type:creature" {
			t.Errorf("parents = %v", p)
		}
	}
}

func TestPrintedIn(t *testing.T) {
	c := realCards()[0] // Orb of Wonder: World's Collide, Mass Mutation, Dark Tidings.
	cat := category.Build(&card.Dataset{Cards: []card.Card{c}})

	for _, set := range []string{"worldscollide", "massmutation", "darktidings"} {
		if _, ok := cat.Index("printedin:" + set); !ok {
			t.Errorf("no printedin:%s", set)
		}
	}
}

func TestPlural(t *testing.T) {
	for in, want := range map[string]string{
		"Human": "Humans", "Horseman": "Horsemen", "Thief": "Thieves", "Elf": "Elves",
		"Witch": "Witches", "Faerie": "Faeries", "AI": "AIs", "Creature": "Creatures",
	} {
		if got := category.Plural(in); got != want {
			t.Errorf("Plural(%q) = %q, want %q", in, got, want)
		}
	}
}
