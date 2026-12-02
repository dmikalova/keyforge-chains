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

// MaxMistakes is how many wrong guesses end the game.
const MaxMistakes = 4

// MaxGuesses bounds the guesses that a request can send. A player who keeps
// going after the loss can make more than 4 wrong guesses.
const MaxGuesses = 64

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
	// mistake.
	Repeat
	// Invalid is a guess that is not 4 free cards, or a guess after the end.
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
	// Continued is true when the player chose to keep guessing after the
	// loss.
	Continued bool
	// Revealed is true when the player chose to see the answers.
	Revealed bool
	// LostAt is the number of guesses when the last mistake came, or 0.
	LostAt int
}

// AllSolved reports whether the player found every group, before or after
// the loss.
func (s *State) AllSolved() bool { return len(s.Solved) == puzzle.Groups }

// Lost reports whether the player made MaxMistakes mistakes. A win stops the
// game, so a lost game had its last mistake before the last group.
func (s *State) Lost() bool { return s.Mistakes >= MaxMistakes }

// Won reports whether the player found every group before the loss.
func (s *State) Won() bool { return s.AllSolved() && !s.Lost() }

// Finished reports whether the result is known: a win or a loss. The totals
// count a game when it is finished.
func (s *State) Finished() bool { return s.Won() || s.Lost() }

// Over reports whether the board is fully shown: a win, or a loss after the
// player found the rest or chose to see the answers. Only then does the page
// show the result and the gallery links.
func (s *State) Over() bool {
	return s.Won() || (s.Lost() && (s.AllSolved() || s.Revealed))
}

// Waiting reports whether the player lost and has not chosen yet to keep
// guessing or to see the answers.
func (s *State) Waiting() bool { return s.Lost() && !s.Over() && !s.Continued }

// IsSolved reports whether group g is solved.
func (s *State) IsSolved(g int) bool { return slices.Contains(s.Solved, g) }

// Replay applies the guesses in order. The result is the state after the
// last guess. continued and revealed are the choices of the player; they
// count only after the loss.
func Replay(c *puzzle.Content, guesses [][]int, continued, revealed bool) State {
	s := State{Continued: continued}

	for _, g := range guesses {
		s.Apply(c, g)
	}

	// The reveal comes after the guesses that the player made before it.
	s.Revealed = revealed

	return s
}

// Apply applies one guess.
func (s *State) Apply(c *puzzle.Content, cards []int) {
	g, ok := s.normalize(c, cards)
	if !ok || s.Over() || s.Waiting() {
		s.Last = Invalid

		return
	}

	if slices.Contains(s.Guesses, g) {
		s.Last = Repeat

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

	if s.Mistakes == MaxMistakes {
		s.LostAt = len(s.Guesses)
	}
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

// AfterLossLine separates the guesses after the 4th mistake in the grid.
const AfterLossLine = "(out of mistakes, kept going)"

// tierSquares are the emoji of the tiers, as in Connections.
var tierSquares = []string{"🟨", "🟩", "🟦", "🟪"}

// Grid returns the emoji grid of the guesses: one line for each guess, one
// square for each card in the color of its group's tier.
func (s *State) Grid(c *puzzle.Content) string {
	groupOf := c.GroupOf()
	lines := make([]string, 0, len(s.Guesses))

	for i, g := range s.Guesses {
		// The guesses after the loss come after a line that says so.
		if s.LostAt > 0 && i == s.LostAt {
			lines = append(lines, AfterLossLine)
		}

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
