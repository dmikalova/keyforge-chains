// Package fixture makes a made-up card dataset for tests. Its cards are not
// real cards. It is big enough for the generator: every family has
// categories with many cards.
package fixture

import (
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/keyforge-data/sets"
)

var (
	houses = []string{"brobnar", "dis", "logos", "mars", "sanctum", "shadows", "untamed"}
	types  = []string{
		"creature",
		"creature",
		"creature",
		"action",
		"action",
		"artifact",
		"upgrade",
	}
	traits  = []string{"beast", "human", "robot", "scientist", "knight", "thief", "demon", "mutant"}
	kws     = []string{"elusive", "taunt", "deploy", "poison", "skirmish", "alpha"}
	abils   = []string{"play", "reap", "fight", "action", "destroyed", "omni"}
	artists = []string{"Ana Lopez", "Ben Okafor", "Cy Twombly", "Dee Park", "Eve Moreau", "Fay Wu"}
	rarity  = []string{"Common", "Uncommon", "Rare", "Special"}
	setList = []string{"callofthearchons", "ageofascension", "worldscollide", "massmutation"}
	firsts  = []string{
		"Dark", "Grey", "Red", "Golden", "Mighty", "Ancient", "Brave", "Silent", "Wild", "Swift",
		"Bold", "Iron", "Lucky", "Crimson", "Hidden", "Noble",
	}
	seconds = []string{
		"Wolf", "Blaster", "Imp", "Witch", "Bear", "Monk", "Hand", "Sword", "Officer", "Brew",
		"Shard", "Raven", "Eye", "Knight", "Spider", "Lance", "Heart", "Scholar", "Tower",
		"Bargain", "Charge", "Storm", "Engine", "Banner",
	}
	specials = []string{
		"Bump in the Night", "Sleep with the Fishes", "Three Sheets to the Wind",
		"Hold the Line", "Walk the Plank", "Sink or Swim", "Trust No One",
		"Diplo-Macy", "Pour-tal", "Bull-wark", "Bomb-arang", "Hammer-gram", "Pupgrade",
		"3LL-I0T", "B0-T", "CALV-1N", "ANT1-10NY", "Sil-A-T8", "T3R-35A",
		"Baldric the Bold", "Crogg the Clumsy", "Mab the Mad", "Daring Delt", "Double Doom",
		"Master of 1", "Master of 2", "Master of 3", "Plan 10",
	}
)

// Dataset returns the made-up dataset. The same seed gives the same dataset.
func Dataset(seed uint64) *card.Dataset {
	rng := rand.New(rand.NewPCG(seed, 99))
	ds := &card.Dataset{
		Version: fmt.Sprintf("fixture-%d", seed),
		Labels: map[string]map[string]string{
			"houses": {},
			"types": {
				"creature": "Creature",
				"action":   "Action",
				"artifact": "Artifact",
				"upgrade":  "Upgrade",
			},
			"abilities": {},
		},
	}

	for _, s := range setList {
		ds.Sets = append(ds.Sets, sets.Set{Slug: s, Name: strings.ToUpper(s[:1]) + s[1:]})
	}

	for _, h := range houses {
		ds.Labels["houses"][h] = strings.ToUpper(h[:1]) + h[1:]
	}

	for _, a := range abils {
		ds.Labels["abilities"][a] = strings.ToUpper(a[:1]) + a[1:]
	}

	var titles []string
	for _, f := range firsts {
		for _, s := range seconds {
			titles = append(titles, f+" "+s)
		}
	}

	rng.Shuffle(len(titles), func(i, j int) { titles[i], titles[j] = titles[j], titles[i] })
	titles = append(specials, titles[:300]...)

	pick := func(l []string) string { return l[rng.IntN(len(l))] }

	for i, t := range titles {
		c := card.Card{
			ID:     fmt.Sprintf("card-%03d", i),
			Title:  t,
			House:  pick(houses),
			Type:   pick(types),
			Traits: []string{pick(traits)},
			Aember: rng.IntN(3),
			Text:   "Play: Gain 1 Æmber.",
		}

		if c.Type == "creature" {
			c.Power = &card.Power{N: 1 + rng.IntN(6)}
			c.Armor = rng.IntN(3)
			c.Keywords = map[string]int{pick(kws): 0}
		}

		c.Abilities = []string{pick(abils)}

		c.Printings = []card.Printing{{
			Set:     pick(setList),
			Number:  fmt.Sprintf("%03d", i),
			Rarity:  pick(rarity),
			Artist:  pick(artists),
			Image:   fmt.Sprintf("fixture/%03d.webp", i),
			Anomaly: i%40 == 0,
		}}

		ds.Cards = append(ds.Cards, c)
	}

	// Two reference cards and an evil twin with a title that is already in
	// the pool.
	for i, t := range []string{"Archon Power", "Prophecy of Doom"} {
		ds.Cards = append(ds.Cards, card.Card{
			ID:    fmt.Sprintf("ref-%d", i),
			Title: t,
			Type:  "reference",
			Printings: []card.Printing{
				{
					Set:    setList[0],
					Number: fmt.Sprintf("R%d", i),
					Rarity: "Special",
					Image:  "ref.webp",
				},
			},
		})
	}

	twin := ds.Cards[0]
	twin.ID += "-eviltwin"
	ds.Cards = append(ds.Cards, twin)

	return ds
}
