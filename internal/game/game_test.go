package game

import (
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// content has group g at positions 4g to 4g+3, with tier g.
func content() *puzzle.Content {
	var c puzzle.Content

	for g := range puzzle.Groups {
		c.Groups[g] = puzzle.Group{
			Tier:  category.Tier(g),
			Cards: [4]int{4 * g, 4*g + 1, 4*g + 2, 4*g + 3},
		}
	}

	return &c
}

func TestApply(t *testing.T) {
	c := content()

	tests := []struct {
		name     string
		guesses  [][]int
		last     Result
		solved   int
		mistakes int
	}{
		{"no guess", nil, None, 0, 0},
		{"a right guess in any order", [][]int{{3, 1, 0, 2}}, Correct, 1, 0},
		{"a wrong guess", [][]int{{0, 4, 8, 12}}, Wrong, 0, 1},
		{"one away", [][]int{{0, 1, 2, 4}}, OneAway, 0, 1},
		{"a repeat costs nothing", [][]int{{0, 1, 2, 4}, {4, 2, 1, 0}}, Repeat, 0, 1},
		{"too few cards", [][]int{{0, 1, 2}}, Invalid, 0, 0},
		{"a card twice", [][]int{{0, 1, 2, 2}}, Invalid, 0, 0},
		{"a card out of range", [][]int{{0, 1, 2, 16}}, Invalid, 0, 0},
		{"a card of a solved group", [][]int{{0, 1, 2, 3}, {0, 4, 5, 6}}, Invalid, 1, 0},
		{
			"one away does not stick to the next guess",
			[][]int{{0, 1, 2, 4}, {0, 4, 8, 12}},
			Wrong, 0, 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := Replay(c, tt.guesses, false, false)
			if s.Last != tt.last || len(s.Solved) != tt.solved || s.Mistakes != tt.mistakes {
				t.Errorf("got last %d, solved %d, mistakes %d; want %d, %d, %d",
					s.Last, len(s.Solved), s.Mistakes, tt.last, tt.solved, tt.mistakes)
			}
		})
	}
}

func TestWinAndLoss(t *testing.T) {
	c := content()

	win := Replay(
		c,
		[][]int{{12, 13, 14, 15}, {0, 1, 2, 4}, {0, 1, 2, 3}, {4, 5, 6, 7}, {8, 9, 10, 11}},
		false, false,
	)
	if !win.Won() || !win.Over() || win.Lost() {
		t.Fatalf("not a win: %+v", win)
	}

	if want := []int{
		3,
		0,
		1,
		2,
	}; len(win.Solved) != 4 || win.Solved[0] != want[0] ||
		win.Solved[1] != want[1] {
		t.Errorf("Solved = %v, want %v", win.Solved, want)
	}

	if got := win.Grid(c); got != "🟪🟪🟪🟪\n🟨🟨🟨🟩\n🟨🟨🟨🟨\n🟩🟩🟩🟩\n🟦🟦🟦🟦" {
		t.Errorf("Grid = %q", got)
	}

	lose := Replay(
		c,
		[][]int{{0, 4, 8, 12}, {1, 5, 9, 13}, {2, 6, 10, 14}, {3, 7, 11, 15}, {0, 1, 2, 3}},
		false, false,
	)
	if !lose.Lost() || lose.Won() || lose.Last != Invalid || len(lose.Solved) != 0 {
		t.Errorf("not a loss that ignores a late guess: %+v", lose)
	}
}

func TestRemaining(t *testing.T) {
	c := content()
	s := Replay(c, [][]int{{0, 1, 2, 3}}, false, false)

	got := s.Remaining(c, []int{15, 4, 4, 0, 99, -1})
	want := []int{15, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14}

	if len(got) != len(want) {
		t.Fatalf("Remaining = %v, want %v", got, want)
	}

	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Remaining = %v, want %v", got, want)
		}
	}
}

func TestResults(t *testing.T) {
	c := content()
	s := Replay(
		c,
		[][]int{{0, 1, 2, 4}, {0, 4, 8, 12}, {0, 4, 8, 12}, {3, 2, 1, 0}, {0, 1, 2}},
		false,
		false,
	)

	want := []Result{OneAway, Wrong, Correct}
	if len(s.Results) != len(want) || len(s.Results) != len(s.Guesses) {
		t.Fatalf("Results = %v, Guesses = %v", s.Results, s.Guesses)
	}

	for i := range want {
		if s.Results[i] != want[i] {
			t.Errorf("Results = %v, want %v", s.Results, want)
		}
	}
}

// fourMistakes are 4 wrong guesses, each with one card of each group.
var fourMistakes = [][]int{{0, 4, 8, 12}, {1, 5, 9, 13}, {2, 6, 10, 14}, {3, 7, 11, 15}}

func TestKeepGoingAfterTheLoss(t *testing.T) {
	c := content()

	// The player chose to keep going: the guesses after the loss count.
	guesses := append(
		append([][]int{}, fourMistakes...),
		[]int{
			0,
			1,
			2,
			3,
		},
		[]int{4, 5, 6, 8},
		[]int{4, 5, 6, 7},
		[]int{8, 9, 10, 11},
		[]int{12, 13, 14, 15},
	)
	s := Replay(c, guesses, true, false)

	if !s.Lost() || s.Won() || !s.AllSolved() || !s.Over() || !s.Finished() {
		t.Fatalf("not a loss that kept going to the end: %+v", s)
	}

	if s.Mistakes != 5 || s.LostAt != 4 || len(s.Guesses) != 9 {
		t.Errorf("mistakes %d, lost at %d, guesses %d", s.Mistakes, s.LostAt, len(s.Guesses))
	}

	grid := s.Grid(c)
	if !strings.Contains(grid, "🟨🟩🟦🟪\n"+AfterLossLine+"\n🟨🟨🟨🟨") {
		t.Errorf("Grid = %q", grid)
	}

	// A guess after the last group is not accepted.
	s.Apply(c, []int{0, 4, 8, 12})
	if s.Last != Invalid {
		t.Errorf("a guess after the end = %d", s.Last)
	}
}

func TestChoiceAfterTheLoss(t *testing.T) {
	c := content()

	waiting := Replay(c, fourMistakes, false, false)
	if !waiting.Waiting() || waiting.Over() || !waiting.Finished() {
		t.Fatalf("not waiting for a choice: %+v", waiting)
	}

	waiting.Apply(c, []int{0, 1, 2, 3})
	if waiting.Last != Invalid || len(waiting.Solved) != 0 {
		t.Error("a guess was accepted before the player chose to keep going")
	}

	// A guess made while still guessing counts; a guess after the reveal
	// does not.
	shown := Replay(c, append(append([][]int{}, fourMistakes...), []int{0, 1, 2, 3}), true, true)
	if !shown.Over() || shown.Waiting() || len(shown.Solved) != 1 {
		t.Errorf("the reveal lost a guess made before it: %+v", shown)
	}

	shown.Apply(c, []int{4, 5, 6, 7})
	if shown.Last != Invalid || len(shown.Solved) != 1 {
		t.Errorf("a revealed board took a guess: %+v", shown)
	}

	// The choices count only after the loss.
	early := Replay(c, [][]int{{0, 1, 2, 3}}, true, true)
	if early.Over() || early.Lost() || len(early.Solved) != 1 {
		t.Errorf("a reveal before the loss ended the game: %+v", early)
	}
}
