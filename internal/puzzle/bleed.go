package puzzle

import (
	"strings"

	"github.com/dmikalova/keyforge-chains/internal/category"
)

// The cutoffs of tier bleed: a category that is obscure for its family can
// also be a group of the next tier, and a famous one of the tier before.
const (
	// rareTrait: a trait with fewer cards is hard, not medium.
	rareTrait = 15
	// rareKeyword: a keyword with fewer cards is hard.
	rareKeyword = 20
	// rareRulesTerm: a rules term with fewer cards is hard.
	rareRulesTerm = 40
	// rareEnhance: an Enhance icon with fewer cards is hard.
	rareEnhance = 30
	// rareHouseTrait: a house and trait pair with fewer cards is hard.
	rareHouseTrait = 12
	// rareLetter: a first letter with fewer cards is medium, not easy.
	rareLetter = 20
	// rareTitleWord: a shared title word with at most this many cards is
	// medium.
	rareTitleWord = 6
	// bleedWeight is the weight of bled-in categories against their home
	// weight.
	bleedWeight = 0.5
)

// obviousConnected are the connected groups whose cards plainly belong
// together, so they are hard, not very hard.
var obviousConnected = map[string]bool{
	"The Shards": true, "The Horsemen": true, "The Aeronauts": true, "The Z-Force kit": true,
}

// bleedTier returns the other tier that a category can be used in, if any.
func bleedTier(c category.Category) (category.Tier, bool) {
	n := len(c.Members)

	switch c.Family {
	case category.Trait:
		return category.Hard, n < rareTrait
	case category.Keyword:
		return category.Hard, n < rareKeyword
	case category.RulesTerm:
		return category.Hard, n < rareRulesTerm
	case category.Enhance:
		return category.Hard, n < rareEnhance
	case category.HouseTrait:
		return category.Hard, n < rareHouseTrait
	case category.PrintedIn:
		return category.Hard, !strings.HasPrefix(c.Key, string(category.PrintedIn)+":vaultmasters")
	case category.Connected:
		return category.Hard, obviousConnected[c.Value]
	case category.Rarity:
		return category.VeryHard, c.Key == "rarity:special"
	case category.Rank:
		return category.VeryHard, true
	case category.FirstLetter:
		return category.Medium, n < rareLetter
	case category.TitleWord:
		return category.Medium, n <= rareTitleWord
	case category.HasFlavor:
		return category.Medium, true
	}

	return 0, false
}

// familyDamp multiplies the weight of a family, in its home tier and when it
// bleeds. A family not in the map has 1.
var familyDamp = map[category.Family]float64{
	category.HasFlavor: 0.25,
}

// damp returns the weight multiplier of a family.
func damp(f category.Family) float64 {
	if d, ok := familyDamp[f]; ok {
		return d
	}

	return 1
}
