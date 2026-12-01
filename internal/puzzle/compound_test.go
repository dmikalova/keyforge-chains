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
	}

	for _, tt := range tests {
		if got := conflicts(tt.f, tt.chosen); got != tt.want {
			t.Errorf("conflicts(%s, %v) = %v", tt.f, tt.chosen, got)
		}
	}
}
