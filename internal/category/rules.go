package category

import (
	"regexp"
	"strings"
)

// rulesTerm is a rules word in card text. The pattern matches the word only
// where the rules use it: "ready" does not match "already", and "archive"
// matches "archives" and "archived".
type rulesTerm struct {
	value string
	label string
	re    *regexp.Regexp
}

// rulesTerms are the rules terms. They leave out the keywords, which the
// keyword family covers. "destroy", "discard" and "for each" are on so many
// cards that they are broad: they count for uniqueness but are never an
// answer (see Broad).
var rulesTerms = []rulesTerm{
	term("archive", "Archive", `\barchiv(e|es|ed|ing)\b`),
	term("purge", "Purge", `\bpurg(e|es|ed|ing)\b`),
	term("stun", "Stun", `\bstun(s|ned)?\b`),
	term("ward", "Ward", `\bward(s|ed)?\b`),
	term("enrage", "Enrage", `\benrage(s|d)?\b`),
	term("exhaust", "Exhaust", `\bexhaust(s|ed)?\b`),
	term("ready", "Ready", `\bread(y|ies|ied)\b`),
	term("search", "Search", `\bsearch(es|ed)?\b`),
	term("forgekey", "Forge a key", `\bforg(e|es|ed)\b[^.]{0,30}?\bkeys?\b`),
	term("chains", "Chains", `\bchains?\b`),
	term("flank", "Flank", `\bflank\b`),
	term("neighbor", "Neighbor", `\bneighbor(s|ing)?\b`),
	term("tide", "The tide", `\bthe tide\b`),
	term("shuffle", "Shuffle", `\bshuffl(e|es|ed)\b`),
	term("repeat", "Repeat", `\brepeat(s|ed)?\b`),
	term("powercounter", "Power counter", `\bpower counters?\b`),
	term("token", "Make a token creature", `\bmakes? [^.]{0,40}?\btoken creatures?\b`),
	term(
		"returnhand",
		"Return to hand",
		`\breturn(s|ed)?\b[^.]*?\bto (its|their|your)( owner['’]s)? hands?\b`,
	),
	term("keycost", "Key cost", `\bkeys? costs?\b`),
	term("destroy", "Destroy", `\bdestroy(s|ed)?\b`),
	term("discard", "Discard", `\bdiscard(s|ed)?\b`),
	term("foreach", "For each", `\bfor each\b`),
}

func term(value, label, pattern string) rulesTerm {
	return rulesTerm{value: value, label: label, re: regexp.MustCompile(`(?i)` + pattern)}
}

// reminder matches reminder text in parentheses, such as the reminder of
// Deploy, which names flanks and neighbors.
var reminder = regexp.MustCompile(`\([^)]*\)`)

// rulesText returns the card text without its reminder text, with straight
// apostrophes.
func rulesText(text string) string {
	return strings.ReplaceAll(reminder.ReplaceAllString(text, " "), "’", "'")
}

// speaker matches flavor text that ends in an attribution, such as
// "“…” – Old Bruno" or "…” —Quixo".
var speaker = regexp.MustCompile(`["”]\s*[-–—]+\s*\S[^"“”]*$|\s[–—]\s*[A-Z][^"“”]*$`)

// rankWords are the ranks and honorifics that can start a title.
var rankWords = set(
	"admiral", "baron", "brother", "captain", "chief", "commander", "dr", "duke", "ensign",
	"general", "king", "lady", "lieutenant", "lord", "major", "prince", "princess",
	"professor", "queen", "senator", "sergeant", "sir", "sister",
)

// notRanks are titles that start with a rank word but name no person.
var notRanks = titles("General Order 24")

// enhanceIcons are the Enhance icons that make a category. "house" (any
// house) is left out.
var enhanceIcons = set("aember", "capture", "damage", "discard", "draw")

// specialKinds are the card flags that make the special card kind family.
var specialKinds = map[string]string{
	"tokencreature": "Token creature",
	"eviltwin":      "Evil twin",
	"skybeast":      "Skybeast",
	"gigantic":      "Gigantic",
	"revenant":      "Revenant",
}

// BigPower is the power of "Big creatures (power 8+)".
const BigPower = 8

// ReprintSets is how many sets a card needs for "Printed in 7+ sets".
const ReprintSets = 7

// BroadSize is the size from which a category of the capped families is
// never an answer. It still counts for uniqueness.
const BroadSize = 400

// capped are the families whose broad categories are never an answer.
var capped = map[Family]bool{
	Enhance:          true,
	Special:          true,
	RulesTerm:        true,
	Mentions:         true,
	Rank:             true,
	HouseTitle:       true,
	FlavorSpeaker:    true,
	Reprinted:        true,
	ReprintedAnomaly: true,
	Connected:        true,
	PowerShape:       true,
}

// MinFirstLetter is how many cards a first letter needs to be an answer.
const MinFirstLetter = 10

// Answerable reports whether a category can be an answer by its size: a
// category of a capped family with more than BroadSize cards cannot.
func Answerable(c Category) bool {
	if c.Family == FirstLetter && len(c.Members) < MinFirstLetter {
		return false
	}

	return !c.NoAnswer && (!capped[c.Family] || len(c.Members) <= BroadSize)
}
