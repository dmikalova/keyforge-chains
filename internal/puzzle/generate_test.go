package puzzle_test

import (
	"math/bits"
	"math/rand/v2"
	"testing"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/fixture"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/solver"
)

// TestGenerateRules generates puzzles from many seeds and checks every rule
// again from the catalog: one split, one group per tier, the cap of 6, and
// distinct titles.
func TestGenerateRules(t *testing.T) {
	cat := category.Build(fixture.Dataset(1))
	gen := puzzle.NewGenerator(cat)

	idx := map[string]int{}
	for i, e := range cat.Entries {
		idx[e.Card.ID] = i
	}

	seeds := 60
	if testing.Short() {
		seeds = 10
	}

	for seed := range seeds {
		c, rep, err := gen.Generate(rand.New(rand.NewPCG(uint64(seed), 1)))
		if err != nil {
			t.Fatalf("seed %d: %v (%+v)", seed, err, rep)
		}

		if err := c.Check(); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}

		masks := map[int]uint16{}
		titles := map[string]bool{}

		for p, cd := range &c.Cards {
			if titles[cd.Title] {
				t.Fatalf("seed %d: title %q twice", seed, cd.Title)
			}

			titles[cd.Title] = true

			for _, k := range cat.ByEntry[idx[cd.ID]] {
				masks[k] |= 1 << p
			}
		}

		var list []uint16
		for _, m := range masks {
			list = append(list, m)
		}

		b := solver.New(list)
		if n := b.Count(solver.Full, 3); n != 1 {
			t.Fatalf("seed %d: %d splits", seed, n)
		}

		families := map[category.Family]bool{}
		herrings := 0

		for gi, gr := range c.Groups {
			if gr.Tier != category.Tier(gi) {
				t.Errorf("seed %d: group %d has tier %v", seed, gi, gr.Tier)
			}

			if families[gr.Family] {
				t.Errorf("seed %d: family %s twice", seed, gr.Family)
			}

			families[gr.Family] = true

			k, ok := cat.Index(gr.Key)
			if !ok {
				t.Fatalf("seed %d: no category %s", seed, gr.Key)
			}

			var q uint16
			for _, p := range gr.Cards {
				q |= 1 << p
			}

			if masks[k]&q != q {
				t.Errorf("seed %d: category %s does not cover its group", seed, gr.Key)
			}

			if n := bits.OnesCount16(masks[k]); n > puzzle.MaxMatch {
				t.Errorf("seed %d: category %s matches %d cards", seed, gr.Key, n)
			}

			herrings += bits.OnesCount16(masks[k]) - 4

			if gr.Label == "" {
				t.Errorf("seed %d: group %d has no label", seed, gi)
			}
		}

		if herrings > puzzle.MaxHerrings {
			t.Errorf("seed %d: %d red herrings", seed, herrings)
		}
	}
}

func TestGenerateNeedsEveryTier(t *testing.T) {
	ds := fixture.Dataset(1)
	ds.Cards = ds.Cards[:3]

	_, _, err := puzzle.NewGenerator(category.Build(ds)).Generate(rand.New(rand.NewPCG(1, 1)))
	if err == nil {
		t.Fatal("a tiny dataset made a puzzle")
	}
}

func TestGenerateStopsAtTheTimeLimit(t *testing.T) {
	gen := puzzle.NewGenerator(category.Build(fixture.Dataset(1)))
	start := time.Now()
	gen.Now = func() time.Time {
		// Each call is an hour later, so the limit passes at once.
		start = start.Add(time.Hour)

		return start
	}

	_, rep, err := gen.Generate(rand.New(rand.NewPCG(3, 3)))
	if err == nil && rep.Candidates == 0 {
		t.Fatalf("no error and no candidate: %+v", rep)
	}

	if rep.Attempts > 300 {
		t.Errorf("the generator ran %d attempts after the limit", rep.Attempts)
	}
}

func TestLabel(t *testing.T) {
	cat := func(f category.Family, value string) category.Category {
		return category.Category{Family: f, Key: string(f) + ":" + value, Value: value}
	}

	blasters := []string{"Frane’s Blaster", "Z-Ray Blaster", "Hallowed Blaster", "Gamma Blaster"}

	// One label of each family, with the values that the catalog makes. A
	// label is in sentence case; a name keeps its case.
	tests := []struct {
		cat    category.Category
		titles []string
		want   string
	}{
		{cat(category.House, "Dis"), nil, "House: Dis"},
		{cat(category.Type, "Creature"), nil, "Type: Creature"},
		{cat(category.TitleWord, "Blaster"), blasters, "___ Blaster"},
		{
			cat(category.TitleWord, "Key"),
			[]string{"Bronze Key", "Silver Key", "Gold Key", "Iron Key"},
			"___ Key",
		},
		{
			cat(category.TitleWord, "Dark"),
			[]string{"Dark Faerie", "Dark Minion", "Dark Wave", "Dark Discovery"},
			"Dark ___",
		},
		{
			cat(category.TitleWord, "Imp"),
			[]string{"Dust Imp", "Imp-losion", "Bronze Key Imp", "Æmber Imp"},
			`Title has "Imp"`,
		},
		{cat(category.FirstLetter, "S"), nil, `Starts with "S"`},
		{cat(category.Power, "3"), nil, "Power 3"},
		{cat(category.Armor, "2"), nil, "Armor 2"},
		{cat(category.HasFlavor, ""), nil, "Has flavor text"},
		{cat(category.Trait, "AI"), nil, "Trait: AI"},
		{cat(category.Trait, "[REDACTED]"), nil, "Trait: [REDACTED]"},
		{cat(category.Keyword, "Splash-attack"), nil, "Keyword: Splash-attack"},
		{cat(category.Ability, "Before Fight"), nil, "Ability: Before Fight"},
		{cat(category.Aember, "1"), nil, "Æmber bonus 1"},
		{cat(category.Enhance, "Capture"), nil, "Enhance: Capture"},
		{cat(category.RulesTerm, "Ready"), nil, "Rules text: Ready"},
		{cat(category.PowerShape, "Big creatures (power 8+)"), nil, "Big creatures (power 8+)"},
		{cat(category.HouseType, "Logos creatures"), nil, "Logos creatures"},
		{cat(category.HouseTrait, "Sanctum Humans"), nil, "Sanctum Humans"},
		{cat(category.TypeKeyword, "Creatures with Taunt"), nil, "Creatures with Taunt"},
		{cat(category.FirstSet, "Call of the Archons"), nil, "First set: Call of the Archons"},
		{cat(category.Rarity, "Rare"), nil, "Rarity: Rare"},
		{cat(category.Anomaly, ""), nil, "Anomaly"},
		{cat(category.Special, "Token creature"), nil, "Token creature"},
		{cat(category.Rank, ""), nil, "Title has a rank or honorific"},
		{cat(category.Number, ""), nil, "Title has a number"},
		{cat(category.Color, ""), nil, "Title has a color"},
		{cat(category.Animal, ""), nil, "Title has an animal"},
		{cat(category.BodyPart, ""), nil, "Title has a body part"},
		{cat(category.Weapon, ""), nil, "Title has a weapon"},
		{cat(category.Artist, "VictorG.Art"), nil, "Artist: VictorG.Art"},
		{cat(category.Artist, "Leandro de la Cruz"), nil, "Artist: Leandro de la Cruz"},
		{cat(category.Alliteration, ""), nil, "Alliterative title"},
		{cat(category.Robot, ""), nil, "Leetspeak name"},
		{cat(category.Idiom, ""), nil, "Idiom or common phrase"},
		{cat(category.Pun, ""), nil, "Pun title"},
		{cat(category.Mentions, ""), nil, "Names another card"},
		{cat(category.HouseTitle, ""), nil, "Title names a house"},
		{cat(category.FlavorSpeaker, ""), nil, "Flavor quote with a speaker"},
		{cat(category.Reprinted, ""), nil, "Printed in 7+ sets"},
		{cat(category.ReprintedAnomaly, ""), nil, "Reprinted anomaly"},
		{
			cat(category.Connected, "Cards that go together (Dr. Verokter)"),
			nil,
			"Cards that go together (Dr. Verokter)",
		},
		{cat(category.Connected, "The Sins"), nil, "The Sins"},
		{cat(category.Packet, "Shadys"), nil, "Menagerie packet: Shadys"},
		{cat(category.MutantHalf, "Logos"), nil, "Mutants with a Logos half"},
		{cat(category.MutantHalf, "Untamed"), nil, "Mutants with an Untamed half"},
		{cat(category.Character, "Opie"), nil, "Opie is in the art"},
		{cat(category.PrintedIn, "Vault Masters 2025"), nil, "Printed in Vault Masters 2025"},
		{category.Category{Family: "mechanic", Key: "mechanic:x"}, nil, "mechanic:x"},
	}

	covered := map[category.Family]bool{}

	for _, tt := range tests {
		covered[tt.cat.Family] = true

		if got := puzzle.Label(tt.cat, tt.titles); got != tt.want {
			t.Errorf("Label(%s %q) = %q, want %q", tt.cat.Family, tt.cat.Value, got, tt.want)
		}
	}

	for _, fi := range category.Families {
		if !covered[fi.Family] {
			t.Errorf("no label test for %s", fi.Family)
		}
	}
}

func TestDays(t *testing.T) {
	if n := puzzle.Number(puzzle.Epoch); n != 1 {
		t.Errorf("Number(epoch) = %d", n)
	}

	late := time.Date(2018, 11, 16, 23, 59, 0, 0, time.FixedZone("x", -8*3600))
	if got := puzzle.Today(late); got.Format(puzzle.DateLayout) != "2018-11-17" {
		t.Errorf("Today = %v, want the UTC day", got)
	}

	if _, ok := puzzle.ParseDay("2018-11-31"); ok {
		t.Error("ParseDay took a bad day")
	}

	for range 50 {
		if id := puzzle.NewID(); !puzzle.ValidRandomID(id) {
			t.Fatalf("NewID gave %q", id)
		}
	}

	for _, id := range []string{"", "2018-11-15", "abcdefgi", "abcdefg"} {
		if puzzle.ValidRandomID(id) {
			t.Errorf("ValidRandomID(%q) = true", id)
		}
	}
}
