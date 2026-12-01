package category_test

import (
	"encoding/json"
	"os"
	"slices"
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
