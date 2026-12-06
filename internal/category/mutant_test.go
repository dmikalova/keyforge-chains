package category

import (
	"slices"
	"testing"
)

// TestMutantHalves checks the houses of the halves of mutant titles.
func TestMutantHalves(t *testing.T) {
	for title, want := range map[string][]string{
		"Dino-Bot":      {"saurian", "logos"},
		"Dæmo-Alien":    {"dis", "staralliance"},
		"Umbra-Knight":  {"shadows", "sanctum"},
		"Z-Ray Blaster": nil,
		"Dino-Saurus":   nil,
		"Anger":         nil,
	} {
		if got := mutantHalves(title); !slices.Equal(got, want) {
			t.Errorf("mutantHalves(%q) = %v, want %v", title, got, want)
		}
	}
}
