package category_test

import (
	"slices"
	"testing"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-chains/internal/category"
)

// TestPackets checks the Menagerie packet family: each card of a rule
// model, the member cards without weight too, and no group for a packet
// without a model, with a temporary name, or with fewer than 4 cards.
func TestPackets(t *testing.T) {
	pr := []card.Printing{{Set: "menagerie", Number: "001", Image: "x.webp"}}
	var cards []card.Card
	for _, title := range []string{"Shadys", "Purse-a-phone", "Rad Penny", "Bad Penny", "Trimble", "Monk"} {
		cards = append(cards, card.Card{ID: title, Title: title, Type: "creature", Printings: pr})
	}
	rule := func(name, confidence string, cs ...card.PacketCard) card.Packet {
		return card.Packet{Name: name, Confidence: confidence, MinScore: 1, Cards: cs}
	}
	ds := &card.Dataset{Cards: cards, Packets: []card.Packet{
		rule("Shadys", "high",
			card.PacketCard{Title: "Shadys", Weight: 0.75},
			card.PacketCard{Title: "Purse-a-phone"},
			card.PacketCard{AnyOf: []string{"Rad Penny", "Bad Penny"}, Weight: 0.5},
			card.PacketCard{Trait: "mutant", Weight: 0.5},
		),
		rule("Unknown", "none", card.PacketCard{Title: "Shadys"}, card.PacketCard{Title: "Trimble"},
			card.PacketCard{Title: "Monk"}, card.PacketCard{Title: "Rad Penny"}),
		rule(
			"Grey Monks",
			"high",
			card.PacketCard{Title: "Shadys"},
			card.PacketCard{Title: "Trimble"},
			card.PacketCard{Title: "Monk"},
			card.PacketCard{Title: "Rad Penny"},
		),
		rule("Small", "high", card.PacketCard{Title: "Trimble"}, card.PacketCard{Title: "Monk"}),
	}}
	cat := category.Build(ds)

	var keys []string
	for _, c := range cat.Categories {
		if c.Family == category.Packet {
			keys = append(keys, c.Key)
		}
	}
	if !slices.Equal(keys, []string{"packet:shadys"}) {
		t.Fatalf("packet categories: %v", keys)
	}
	i, _ := cat.Index("packet:shadys")
	c := cat.Categories[i]
	var titles []string
	for _, m := range c.Members {
		titles = append(titles, cat.Entries[m].Card.Title)
	}
	slices.Sort(titles)
	if c.Value != "Shadys" || c.Tier != category.VeryHard ||
		!slices.Equal(titles, []string{"Bad Penny", "Purse-a-phone", "Rad Penny", "Shadys"}) {
		t.Errorf("category: %+v, titles %v", c, titles)
	}
}
