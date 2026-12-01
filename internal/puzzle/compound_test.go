package puzzle

import (
	"testing"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-chains/internal/category"
)

func TestPrintingIn(t *testing.T) {
	cd := card.Card{ID: "orb", Title: "Orb of Wonder", Type: "artifact", Printings: []card.Printing{
		{Set: "worldscollide", Image: "wc.webp", Anomaly: true, Artist: "A", Rarity: "Rare"},
		{Set: "massmutation", Image: "mm-mav.webp", Maverick: true, Artist: "A", Rarity: "Rare"},
		{Set: "massmutation", Image: "mm.webp", Artist: "A", Rarity: "Rare"},
		{Set: "darktidings", Image: "dt.webp", Artist: "A", Rarity: "Rare"},
	}}

	g := NewGenerator(category.Build(&card.Dataset{Cards: []card.Card{cd}}))

	if p := g.printingIn(0, "massmutation"); p.Image != "mm.webp" {
		t.Errorf("Printed in Mass Mutation shows %s, want the plain printing", p.Image)
	}

	if p := g.printingIn(0, "worldscollide"); p.Image != "wc.webp" {
		t.Errorf("the only World's Collide printing is %s", p.Image)
	}

	if p := g.printingIn(0, "nowhere"); p.Image != "mm.webp" {
		t.Errorf("a set without a printing shows %s, want the default printing", p.Image)
	}
}

func TestConflicts(t *testing.T) {
	tests := []struct {
		f      category.Family
		chosen []category.Family
		want   bool
	}{
		{category.HouseType, []category.Family{category.House}, true},
		{category.HouseType, []category.Family{category.Type}, true},
		{category.HouseTrait, []category.Family{category.Trait}, true},
		{category.TypeKeyword, []category.Family{category.Keyword}, true},
		{category.HouseType, []category.Family{category.TitleWord}, false},
		{category.PrintedIn, []category.Family{category.FirstSet}, true},
		{category.Reprinted, []category.Family{category.PrintedIn}, true},
		{category.PowerShape, []category.Family{category.Armor}, true},
		{category.HasFlavor, []category.Family{category.FlavorSpeaker}, true},
		{category.FlavorSpeaker, []category.Family{category.HasFlavor}, true},
	}

	for _, tt := range tests {
		if got := conflicts(tt.f, tt.chosen); got != tt.want {
			t.Errorf("conflicts(%s, %v) = %v", tt.f, tt.chosen, got)
		}
	}
}

func TestPrintedInBlocks(t *testing.T) {
	for _, f := range []category.Family{category.Rarity, category.Artist, category.FirstSet, category.Reprinted, category.HasFlavor} {
		if !conflicts(category.PrintedIn, []category.Family{f}) ||
			!conflicts(f, []category.Family{category.PrintedIn}) {
			t.Errorf("Printed in and %s can share a puzzle", f)
		}
	}
}

func TestBleedTier(t *testing.T) {
	members := func(n int) []int { return make([]int, n) }

	tests := []struct {
		cat  category.Category
		tier category.Tier
		ok   bool
	}{
		{
			category.Category{Family: category.Trait, Key: "trait:krxix", Members: members(5)},
			category.Hard,
			true,
		},
		{
			category.Category{Family: category.Trait, Key: "trait:human", Members: members(210)},
			0,
			false,
		},
		{
			category.Category{Family: category.Keyword, Key: "keyword:omega", Members: members(12)},
			category.Hard,
			true,
		},
		{
			category.Category{
				Family:  category.Keyword,
				Key:     "keyword:elusive",
				Members: members(160),
			},
			0,
			false,
		},
		{
			category.Category{
				Family:  category.RulesTerm,
				Key:     "rulesterm:search",
				Members: members(23),
			},
			category.Hard,
			true,
		},
		{
			category.Category{Family: category.Enhance, Key: "enhance:draw", Members: members(25)},
			category.Hard,
			true,
		},
		{
			category.Category{
				Family:  category.HouseTrait,
				Key:     "housetrait:mars.pilot",
				Members: members(4),
			},
			category.Hard,
			true,
		},
		{
			category.Category{
				Family:  category.PrintedIn,
				Key:     "printedin:callofthearchons",
				Members: members(370),
			},
			category.Hard,
			true,
		},
		{
			category.Category{
				Family:  category.PrintedIn,
				Key:     "printedin:vaultmasters2023",
				Members: members(381),
			},
			0,
			false,
		},
		{
			category.Category{
				Family:  category.Connected,
				Key:     "connected:x",
				Value:   "The Shards",
				Members: members(7),
			},
			category.Hard,
			true,
		},
		{
			category.Category{
				Family:  category.Connected,
				Key:     "connected:y",
				Value:   "The Sins",
				Members: members(7),
			},
			0,
			false,
		},
		{
			category.Category{
				Family:  category.Rarity,
				Key:     "rarity:special",
				Members: members(600),
			},
			category.VeryHard,
			true,
		},
		{
			category.Category{Family: category.Rarity, Key: "rarity:rare", Members: members(900)},
			0,
			false,
		},
		{
			category.Category{Family: category.Rank, Key: "rank", Members: members(48)},
			category.VeryHard,
			true,
		},
		{
			category.Category{
				Family:  category.FirstLetter,
				Key:     "firstletter:j",
				Members: members(15),
			},
			category.Medium,
			true,
		},
		{
			category.Category{
				Family:  category.FirstLetter,
				Key:     "firstletter:s",
				Members: members(321),
			},
			0,
			false,
		},
		{
			category.Category{
				Family:  category.TitleWord,
				Key:     "titleword:pixie",
				Members: members(5),
			},
			category.Medium,
			true,
		},
		{
			category.Category{
				Family:  category.TitleWord,
				Key:     "titleword:officer",
				Members: members(18),
			},
			0,
			false,
		},
		{
			category.Category{Family: category.House, Key: "house:dis", Members: members(5)},
			0,
			false,
		},
	}

	for _, tt := range tests {
		tier, ok := bleedTier(tt.cat)
		if ok != tt.ok || (ok && tier != tt.tier) {
			t.Errorf(
				"bleedTier(%s, %d cards) = %v %v, want %v %v",
				tt.cat.Key,
				len(tt.cat.Members),
				tier,
				ok,
				tt.tier,
				tt.ok,
			)
		}
	}
}

func TestSameMeaning(t *testing.T) {
	pr := []card.Printing{{Set: "s", Number: "1", Image: "x.webp"}}

	var cards []card.Card
	for _, tr := range []string{"weapon", "beast", "knight", "human"} {
		for j := range 4 {
			cards = append(cards, card.Card{
				ID: tr + string(
					rune('a'+j),
				),
				Title:     tr + string(rune('a'+j)) + " Sword Bear",
				House:     "brobnar",
				Type:      "creature",
				Traits:    []string{tr},
				Printings: pr,
			})
		}
	}

	g := NewGenerator(
		category.Build(&card.Dataset{Cards: cards, Labels: map[string]map[string]string{}}),
	)
	idx := func(key string) int {
		k, ok := g.cat.Index(key)
		if !ok {
			t.Fatalf("no %s", key)
		}

		return k
	}

	tests := []struct {
		a, b string
		want bool
	}{
		{"weapon", "trait:weapon", true},
		{"weapon", "housetrait:brobnar.weapon", true},
		{"animal", "trait:beast", true},
		{"weapon", "trait:human", false},
		{"animal", "trait:human", false},
	}

	for _, tt := range tests {
		cats := [Groups]int{idx(tt.a), idx(tt.b), idx("trait:human"), idx("trait:human")}
		if got := g.sameMeaning(cats); got != tt.want {
			t.Errorf("sameMeaning(%s, %s) = %v", tt.a, tt.b, got)
		}
	}
}
