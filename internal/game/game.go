// Package game replays the guesses of a player on a puzzle.
//
// The server keeps no progress. The browser sends all of its guesses with
// each new guess, and the server replays them from the start.
package game

import (
	"slices"
	"strings"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// MaxGuesses bounds the guesses that a request can send. A player can guess
// as often as they want, but no real game comes near this.
const MaxGuesses = 256

// Result is what the last guess did.
type Result int

// The results of a guess.
const (
	// None means there was no new guess.
	None Result = iota
	Correct
	Wrong
	// OneAway is a wrong guess with 3 cards of one group.
	OneAway
	// Repeat is a wrong guess that the player made before. It costs no
	// mistake. State.RepeatOf has the result of the first time.
	Repeat
	// Invalid is a guess that is not 4 free cards, or a guess after the win.
	Invalid
)

// Guess is 4 card positions in order.
type Guess [4]int

// State is the game after some guesses.
type State struct {
	// Solved are the group indexes in the order the player solved them.
	Solved []int
	// Guesses are the accepted guesses in order: right and wrong.
	Guesses []Guess
	// Results are the result of each accepted guess: Correct, Wrong or
	// OneAway.
	Results []Result
	// Mistakes counts the wrong guesses.
	Mistakes int
	// Last is the result of the last guess.
	Last Result
	// RepeatOf is the result of the first time of a repeated guess: Wrong
	// or OneAway. It is set when Last is Repeat.
	RepeatOf Result
}

// Won reports whether the player found every group. Only a win ends the
// game: a player can guess as often as they want.
func (s *State) Won() bool { return len(s.Solved) == puzzle.Groups }

// IsSolved reports whether group g is solved.
func (s *State) IsSolved(g int) bool { return slices.Contains(s.Solved, g) }

// Replay applies the guesses in order. The result is the state after the
// last guess.
func Replay(c *puzzle.Content, guesses [][]int) State {
	var s State

	for _, g := range guesses {
		s.Apply(c, g)
	}

	return s
}

// Apply applies one guess.
func (s *State) Apply(c *puzzle.Content, cards []int) {
	g, ok := s.normalize(c, cards)
	if !ok || s.Won() {
		s.Last = Invalid

		return
	}

	if i := slices.Index(s.Guesses, g); i >= 0 {
		s.Last, s.RepeatOf = Repeat, s.Results[i]

		return
	}

	s.Guesses = append(s.Guesses, g)
	groupOf := c.GroupOf()

	var count [puzzle.Groups]int
	for _, p := range g {
		count[groupOf[p]]++
	}

	s.Last = Wrong

	for gi, n := range count {
		switch n {
		case 4:
			s.Solved = append(s.Solved, gi)
			s.Last = Correct
			s.Results = append(s.Results, Correct)

			return
		case 3:
			s.Last = OneAway
		}
	}

	s.Results = append(s.Results, s.Last)
	s.Mistakes++
}

// normalize checks that a guess is 4 distinct free card positions and sorts
// them.
func (s *State) normalize(c *puzzle.Content, cards []int) (Guess, bool) {
	var g Guess

	if len(cards) != len(g) {
		return g, false
	}

	groupOf := c.GroupOf()

	for i, p := range cards {
		if p < 0 || p >= puzzle.Size || s.IsSolved(groupOf[p]) {
			return g, false
		}

		g[i] = p
	}

	slices.Sort(g[:])

	for i := 1; i < len(g); i++ {
		if g[i] == g[i-1] {
			return g, false
		}
	}

	return g, true
}

// Remaining returns the positions of the cards that are not in a solved
// group, in the order of order. A position that order leaves out comes last,
// in position order.
func (s *State) Remaining(c *puzzle.Content, order []int) []int {
	groupOf := c.GroupOf()
	seen := [puzzle.Size]bool{}

	var out []int

	add := func(p int) {
		if p < 0 || p >= puzzle.Size || seen[p] || s.IsSolved(groupOf[p]) {
			return
		}

		seen[p] = true
		out = append(out, p)
	}

	for _, p := range order {
		add(p)
	}

	for p := range puzzle.Size {
		add(p)
	}

	return out
}

// tierSquares are the emoji of the tiers, as in Connections.
var tierSquares = []string{"🟨", "🟩", "🟦", "🟪"}

// Grid returns the emoji grid of the guesses: one line for each guess, one
// square for each card in the color of its group's tier.
func (s *State) Grid(c *puzzle.Content) string {
	groupOf := c.GroupOf()
	lines := make([]string, 0, len(s.Guesses))

	for _, g := range s.Guesses {
		var b strings.Builder

		for _, p := range g {
			t := int(c.Groups[groupOf[p]].Tier)
			if t < 0 || t >= len(tierSquares) {
				t = len(tierSquares) - 1
			}

			b.WriteString(tierSquares[t])
		}

		lines = append(lines, b.String())
	}

	return strings.Join(lines, "\n")
}
