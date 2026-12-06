package category

import "strings"

// mutantPrefixes and mutantSuffixes are the houses of the two halves of a
// More Mutation mutant title, such as "Dino-Bot": a Saurian half and a Logos
// half. The suffix is the house of the card.
var (
	mutantPrefixes = map[string]string{
		"Dæmo": "dis", "Dino": "saurian", "Lyco": "untamed", "Sacro": "sanctum",
		"Techno": "logos", "Umbra": "shadows", "Xeno": "staralliance",
	}
	mutantSuffixes = map[string]string{
		"Fiend": "dis", "Saurus": "saurian", "Beast": "untamed", "Knight": "sanctum",
		"Bot": "logos", "Thief": "shadows", "Alien": "staralliance",
	}
)

// mutantHalves returns the houses of the two halves of a mutant title, or
// nil for another title.
func mutantHalves(title string) []string {
	pre, suf, ok := strings.Cut(title, "-")
	if !ok {
		return nil
	}

	p, okP := mutantPrefixes[pre]
	s, okS := mutantSuffixes[suf]

	if !okP || !okS || p == s {
		return nil
	}

	return []string{p, s}
}
