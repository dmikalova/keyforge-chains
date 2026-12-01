package category

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Words returns the folded words of a title: lowercase ASCII, with Æ as "ae"
// and the accents removed. Every character that is not a letter or a digit
// splits two words, so "Bomb-arang" is "bomb" and "arang".
func Words(title string) []string {
	return strings.Fields(Fold(title))
}

// Fold returns the title in lowercase ASCII with one space between words.
// Every character that is not a letter or a digit becomes a space.
func Fold(title string) string {
	var b strings.Builder

	for _, r := range norm.NFD.String(title) {
		switch {
		case r == 'æ' || r == 'Æ':
			b.WriteString("ae")
		case r == 'œ' || r == 'Œ':
			b.WriteString("oe")
		case unicode.Is(unicode.Mn, r):
			// An accent, split off by NFD.
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(unicode.ToLower(r))
		default:
			b.WriteByte(' ')
		}
	}

	return strings.Join(strings.Fields(b.String()), " ")
}

// stopWords never make a shared title word or an alliteration.
var stopWords = set(
	"a", "an", "and", "at", "be", "by", "for", "from", "in", "into", "is", "it", "its",
	"no", "not", "of", "on", "or", "our", "over", "s", "so", "the", "to", "up", "we",
	"what", "with", "you", "your",
	// Filler words, and words that make a bad label, which the user chose to
	// leave out of the shared title words. "mega" only repeats the mega
	// creatures.
	"all", "call", "de", "dr", "key", "keys", "mega", "one", "way",
)

// numberWords are the words that make "Title has a number", with any word
// that is all digits.
var numberWords = set(
	"one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten",
	"eleven", "twelve", "thirteen", "twenty", "thirty", "forty", "fifty", "hundred",
	"thousand", "million", "first", "third", "fourth", "fifth", "zero",
)

// colorWords are the words that make "Title has a color".
var colorWords = set(
	"azure", "black", "blue", "bronze", "cobalt", "crimson", "emerald", "gold", "golden",
	"gray", "green", "grey", "indigo", "orange", "pink", "purple", "red", "ruby",
	"scarlet", "silver", "violet", "white", "yellow",
)

// animalWords are the words that make "Title has an animal". Only real
// animals count, not dragons or other beasts of myth. A word that has a
// second common sense, such as "seal" or "fly", is not in the list.
var animalWords = set(
	"ape", "asp", "badger", "bear", "bee", "bird", "boar", "bug", "bull", "cat", "cow",
	"crab", "crow", "deer", "dog", "dolphin", "duck", "eagle", "eel", "falcon", "fish",
	"fox", "frog", "gopher", "hawk", "hippo", "horse", "hound", "lion", "lynx", "mole",
	"monkey", "moray", "mouse", "owl", "pig", "porcupine", "porpoise", "pup", "rat",
	"raven", "shark", "sloth", "snake", "spider", "tiger", "toad", "urchin", "viper",
	"wasp", "wolf", "worm",
)

// bodyPartWords are the words that make "Title has a body part".
var bodyPartWords = set(
	"arm", "bone", "bones", "brain", "claw", "eye", "eyes", "fang", "fangs", "finger",
	"fingers", "fist", "foot", "hand", "hands", "head", "heart", "knuckle", "knuckles",
	"maw", "paw", "paws", "shoulder", "skull", "skulls", "spine", "talon", "teeth",
	"tentacle", "toes", "tooth", "wing", "wings",
)

// weaponWords are the words that make "Title has a weapon".
var weaponWords = set(
	"axe", "blaster", "bomb", "bow", "cannon", "club", "dagger", "darts", "flamethrower",
	"grenade", "gun", "guns", "harpoon", "javelin", "knife", "lance", "mace", "maul",
	"mines", "missile", "missiles", "saber", "scythe", "spear", "sword", "torpedo",
	"autocannon",
)

// robotTitles are the robot names that spell a word with digits.
var robotList = []string{
	"3LL-I0T", "4CR “Foreseer”", "5C077", "ANT1-10NY", "B0-T", "Boosted B4-RRY",
	"CALV-1N", "CH-337A", "D1-V3 Pod", "DAL-33-T3R", "Golden K1-TT13", "J43G3R V",
	"PYR*0", "Sil-A-T8", "T3R-35A",
}

var robotTitles = titles(robotList...)

// idiomTitles are titles that are an idiom or a common phrase.
var idiomList = []string{
	"All Hands on Deck", "Bait and Switch", "Beware the Ides", "Blast from the Past",
	"Bump in the Night", "Call to Action", "Catch and Release", "Corner the Market",
	"Coup de Grâce", "Dazed and Confused", "Don’t Believe Your Eyes", "Down To Size",
	"Edge of the World", "Fight to the End", "Follow the Leader", "Gone Pear Shaped",
	"Good of the Many", "Hit and Run", "Hold the Line", "Into the Fray", "Keep the Change",
	"Knowledge is Power", "Lay of the Land", "Left in Its Wake", "Life for a Life",
	"Look What I Found!", "Make It So", "Might Makes Right", "Mind Over Matter",
	"Oh, You Shouldn’t Have!", "One Last Job", "Out of Ideas", "Pull Up Stakes",
	"Raise Your Glass", "Sink or Swim", "Sleep with the Fishes", "Stir Up Trouble",
	"Take a Break", "The Big One", "The Chosen One", "The Circle of Life",
	"The Common Cold", "The Evil Eye", "The Floor is Lava", "The Grim Reaper",
	"The Harder They Come", "The Long Con", "The Witching Hour", "They Tell No Tales",
	"Thin the Herd", "Three Sheets to the Wind", "Trickle-Down Theory", "Trust No One",
	"Unleash the Beast", "Walk the Plank", "War of the Worlds", "Watch Your Step",
}

var idiomTitles = titles(idiomList...)

// punTitles are titles that are a pun.
var punList = []string{
	"All Tide Up", "Allusions of Grandeur", "Ballcano", "Be Our Geist", "Beehemoth",
	"Bomb-arang", "Bull-wark", "Creed of Nurture", "Cross Porpoises", "Di-No You Didn’t!",
	"Diplo-Macy", "Ghoul-keeping", "Gilt ’Em Good", "Hammer-gram", "Hoaxpitality",
	"Hologrammophone", "Imp-losion", "Impspector", "Impzilla", "Infurnace", "Keyforgery",
	"Mastermindy", "Minutemartian", "Miss Chievous", "Monsquito", "Mushroom with a View",
	"Nice to Greet You", "No Safety in Numbers", "Phlox ’em All!", "Pied Viper",
	"Pour-tal", "Pupgrade", "Purse-a-phone", "Recyclops", "Rein and Cycle",
	"Saury About That", "Shield-U-Later", "Sic Semper Tyrannosaurus", "Spoo-key Charge",
	"Survival of the Richest", "Technorachnophobia", "Terrordactyl", "Tide Down",
	"Timoti the Dammed", "Vineapple Tree", "Æmbitrage", "Æmberlution",
}

var punTitles = titles(punList...)

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}

	return m
}

// titles returns the set of the folded titles.
func titles(list ...string) map[string]bool {
	m := make(map[string]bool, len(list))
	for _, t := range list {
		m[Fold(t)] = true
	}

	return m
}

// hasWord reports whether a word or its plural ("s" or "es") is in the list.
func hasWord(words []string, list map[string]bool) bool {
	for _, w := range words {
		if list[w] {
			return true
		}

		if s, ok := strings.CutSuffix(w, "es"); ok && list[s] {
			return true
		}

		if s, ok := strings.CutSuffix(w, "s"); ok && list[s] {
			return true
		}
	}

	return false
}

// hasNumber reports whether the title has a digit or a number word. A robot
// name such as "B0-T" has a digit, so it has a number.
func hasNumber(words []string) bool {
	for _, w := range words {
		if numberWords[w] || hasDigit(w) {
			return true
		}
	}

	return false
}

// hasDigit reports whether a word has a digit anywhere.
func hasDigit(w string) bool {
	return strings.ContainsAny(w, "0123456789")
}

func allDigits(w string) bool {
	if w == "" {
		return false
	}

	for _, r := range w {
		if r < '0' || r > '9' {
			return false
		}
	}

	return true
}

// alliterative reports whether a title has 2 or more words that are not stop
// words, and all of them start with the same letter.
func alliterative(words []string) bool {
	var (
		first byte
		count int
	)

	for _, w := range words {
		if stopWords[w] || len(w) < 2 || allDigits(w) {
			continue
		}

		if count == 0 {
			first = w[0]
		} else if w[0] != first {
			return false
		}

		count++
	}

	return count >= 2
}

// HandLists returns the hand-written title lists: the robot names, the
// idioms, the puns and the characters in the art.
func HandLists() [][]string {
	out := [][]string{robotList, idiomList, punList}
	for _, list := range characterArt {
		out = append(out, list)
	}

	return out
}

// Capitalize returns s with the first letter of each word in upper case. A
// word is a run of characters between spaces, so a quote or "___" before a
// letter stays: `title has "imp"` becomes `Title Has "Imp"`. The other
// letters keep their case.
func Capitalize(s string) string {
	words := strings.Split(s, " ")

	for i, w := range words {
		r := []rune(w)
		for j, c := range r {
			if unicode.IsLetter(c) {
				r[j] = unicode.ToUpper(c)

				break
			}
		}

		words[i] = string(r)
	}

	return strings.Join(words, " ")
}

// firstLetter returns the first character of a title as printed, folded to
// a lowercase ASCII letter (Æ is "a"). "The Grim Reaper" starts with "t".
// ok is false for a title that starts with a digit, a bracket or a quote.
func firstLetter(title string) (string, bool) {
	r, _ := utf8.DecodeRuneInString(title)

	f := Fold(string(r))
	if f == "" || f[0] < 'a' || f[0] > 'z' {
		return "", false
	}

	return f[:1], true
}

// characterArt maps a character to the titles of the cards whose art shows
// it. To add a character, add its name and at least 4 titles as printed; the
// hand-list test checks the titles against the dataset.
var characterArt = map[string][]string{
	"Opie": {"Wild Wormhole", "Timequake", "In Here Somewhere…", "Whirlpool"},
}

// characterTitles maps a folded title to the characters in its art.
var characterTitles = func() map[string][]string {
	out := map[string][]string{}

	for name, list := range characterArt {
		for _, t := range list {
			out[Fold(t)] = append(out[Fold(t)], name)
		}
	}

	return out
}()
