// Package puzzle holds the puzzle model and the generator.
//
// A puzzle keeps a copy of each card, so a later change to the dataset does
// not change a stored puzzle.
package puzzle

import (
	"fmt"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/category"
)

// Size is the number of cards in a puzzle.
const Size = 16

// Groups is the number of groups in a puzzle.
const Groups = 4

// Card is the copy of a card that a puzzle stores. The printing fields come
// from the printing that the puzzle shows.
type Card struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	House     string   `json:"house,omitempty"`
	HouseName string   `json:"houseName,omitempty"`
	Type      string   `json:"type"`
	TypeName  string   `json:"typeName"`
	Traits    []string `json:"traits,omitempty"`
	Power     string   `json:"power,omitempty"`
	Armor     int      `json:"armor,omitempty"`
	Aember    int      `json:"aember,omitempty"`
	Text      string   `json:"text,omitempty"`
	Set       string   `json:"set"`
	SetName   string   `json:"setName"`
	Number    string   `json:"number"`
	Rarity    string   `json:"rarity,omitempty"`
	Artist    string   `json:"artist,omitempty"`
	Image     string   `json:"image"`
	Flavor    string   `json:"flavor,omitempty"`
	Anomaly   bool     `json:"anomaly,omitempty"`
	// FirstSetName is the name of the set of the card's oldest printing.
	FirstSetName string `json:"firstSetName,omitempty"`
}

// Group is one answer: a category and its 4 cards.
type Group struct {
	Key    string          `json:"key"`
	Family category.Family `json:"family"`
	Tier   category.Tier   `json:"tier"`
	Label  string          `json:"label"`
	// Cards are the positions of the group's cards in Puzzle.Cards, in order.
	Cards [4]int `json:"cards"`
}

// Content is what the generator makes: the cards in their first order and
// the groups from easy to very hard.
type Content struct {
	Cards  [Size]Card    `json:"cards"`
	Groups [Groups]Group `json:"groups"`
}

// Puzzle is a stored puzzle.
type Puzzle struct {
	// ID is the day as YYYY-MM-DD for a daily puzzle, or 8 letters for a
	// random puzzle.
	ID string
	// Day is the day of a daily puzzle. It is zero for a random puzzle.
	Day     time.Time
	Dataset string
	Content
	CreatedAt time.Time
}

// Epoch is the day of puzzle #1: the KeyForge release.
var Epoch = time.Date(2018, time.November, 15, 0, 0, 0, 0, time.UTC)

// DateLayout is how a day is written in a URL and an ID.
const DateLayout = time.DateOnly

// Today returns the day of now in UTC. A new day starts at 00:00 UTC.
func Today(now time.Time) time.Time {
	y, m, d := now.UTC().Date()

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// Number returns the puzzle number of a day: 1 for the epoch.
func Number(day time.Time) int {
	return int(Today(day).Sub(Epoch).Hours()/24) + 1
}

// ParseDay reads a YYYY-MM-DD day. ok is false for anything else.
func ParseDay(s string) (time.Time, bool) {
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return time.Time{}, false
	}

	return t, true
}

// Daily reports whether the puzzle is a daily puzzle.
func (p *Puzzle) Daily() bool { return !p.Day.IsZero() }

// Number returns the puzzle number, or 0 for a random puzzle.
func (p *Puzzle) Number() int {
	if !p.Daily() {
		return 0
	}

	return Number(p.Day)
}

// GroupOf returns the group of each card position.
func (c *Content) GroupOf() [Size]int {
	var out [Size]int

	for g, gr := range c.Groups {
		for _, i := range gr.Cards {
			out[i] = g
		}
	}

	return out
}

// Check reports an error if the content is not a well-formed puzzle: each
// position must be in exactly one group.
func (c *Content) Check() error {
	var seen [Size]bool

	for g, gr := range c.Groups {
		for _, i := range gr.Cards {
			if i < 0 || i >= Size {
				return fmt.Errorf("group %d has position %d", g, i)
			}

			if seen[i] {
				return fmt.Errorf("position %d is in two groups", i)
			}

			seen[i] = true
		}
	}

	return nil
}
