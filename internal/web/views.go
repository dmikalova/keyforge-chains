package web

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/dmikalova/keyforge-ui/cardview"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/game"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/store"
)

// SiteURL is the production address of the site. The canonical links, the
// sitemap and the share text use it. Do not use the request host: a Cloud
// Run host must not get into a link.
const SiteURL = "https://chains.keyforge.cards"

// CardView is one card of a puzzle as the page shows it.
type CardView struct {
	Pos int
	puzzle.Card
	ImageURL string
	// Peek is the standard card view of the card (cardview.Standard).
	Peek cardview.Card
}

// NewCardView returns the view of the card at position pos.
func NewCardView(pos int, c puzzle.Card) CardView {
	v := CardView{Pos: pos, Card: c, ImageURL: catalog.ImageURL(c.Image)}

	b := cardview.Basic{
		ID:     c.ID,
		Title:  c.Title,
		Image:  v.ImageURL,
		House:  c.HouseName,
		Type:   c.TypeName,
		Rarity: c.Rarity,
		Traits: c.Traits,
		Power:  c.Power,
		Armor:  strconv.Itoa(c.Armor),
		Aember: strconv.Itoa(c.Aember),
		Text:   c.Text,
		Flavor: c.Flavor,
		Artist: c.Artist,
	}

	if c.Anomaly {
		b.Rarity = "Anomaly"
	}

	// The set and the first set are categories of the puzzle. The
	// standard view has no set list, so they are notes.
	if c.SetName != "" {
		set := c.SetName
		if c.Number != "" {
			set += " #" + c.Number
		}

		b.Notes = append(b.Notes, "Printed in "+set)
	}

	if c.FirstSetName != "" && c.FirstSetName != c.SetName {
		b.Notes = append(b.Notes, "First printed in "+c.FirstSetName)
	}

	v.Peek = b.Card()

	return v
}

// PageView is everything the puzzle page shows.
type PageView struct {
	ID     string
	Number int
	Day    time.Time
	Cards  [puzzle.Size]CardView
	Nav    DayNav
	// Feedback is true when the feedback form can send.
	Feedback bool
	// Path is the routed path of the page. SiteURL and Path are the
	// canonical URL and the og:url.
	Path string
	Game GameView
}

// NewPageView returns the page of a puzzle at path with the fresh game.
func NewPageView(p *puzzle.Puzzle, nav DayNav, path string, feedback bool) PageView {
	v := PageView{
		ID:       p.ID,
		Number:   p.Number(),
		Day:      p.Day,
		Nav:      nav,
		Path:     path,
		Feedback: feedback,
	}

	for i, c := range &p.Cards {
		v.Cards[i] = NewCardView(i, c)
	}

	v.Game = NewGameView(p, &v.Cards, &game.State{}, nil, nil)

	return v
}

// Daily reports whether the page is a daily puzzle.
func (v PageView) Daily() bool { return v.Number > 0 }

// Title is the page title. A day page has the day too, so each day has its
// own title.
func (v PageView) Title() string {
	if v.Daily() && v.Nav.IsToday() {
		return fmt.Sprintf("KeyForge Chains #%d", v.Number)
	}

	if v.Daily() {
		return fmt.Sprintf("KeyForge Chains #%d · %s", v.Number, v.Day.Format("Jan 2, 2006"))
	}

	return "KeyForge Chains · Random puzzle"
}

// Heading is the name of the puzzle on the page.
func (v PageView) Heading() string {
	if v.Daily() {
		return fmt.Sprintf("Puzzle #%d", v.Number)
	}

	return "Random puzzle"
}

// DayLabel is the day of a daily puzzle, such as "Mon, Nov 30, 2026".
func (v PageView) DayLabel() string {
	if !v.Daily() {
		return ""
	}

	return v.Day.Format("Mon, Jan 2, 2006")
}

// PuzzleURL is the path of a puzzle ID: a day or a random ID.
func PuzzleURL(id string) string {
	if _, ok := puzzle.ParseDay(id); ok {
		return DayURL(id)
	}

	return "/p/" + id
}

// DayURL is the path of a day's puzzle.
func DayURL(day string) string { return "/d/" + day }

// GuessView is one guess in the history: its 4 cards in position order and
// its result. A right guess has the color of its group but no label. A
// wrong guess never says which card was the odd one out.
type GuessView struct {
	Cards []CardView
	// Result is "correct", "one-away" or "wrong".
	Result string
	// Tag is the text of the result.
	Tag string
	// Color is the tier color of a right guess, or "".
	Color string
}

// history returns the guess history of a state.
func history(p *puzzle.Puzzle, cards *[puzzle.Size]CardView, s *game.State) []GuessView {
	groupOf := p.GroupOf()
	out := make([]GuessView, 0, len(s.Guesses))

	for i, g := range s.Guesses {
		gv := GuessView{Result: "wrong", Tag: "Wrong"}

		if i < len(s.Results) {
			switch s.Results[i] {
			case game.Correct:
				gv.Result, gv.Tag = "correct", "Solved"
				gv.Color = p.Groups[groupOf[g[0]]].Tier.Color()
			case game.OneAway:
				gv.Result, gv.Tag = "one-away", "One away"
			}
		}

		for _, pos := range g {
			gv.Cards = append(gv.Cards, cards[pos])
		}

		out = append(out, gv)
	}

	return out
}

// RowView is a solved group.
type RowView struct {
	Label string
	Color string
	Cards []CardView
}

// GameView is the game part of the page: the rows, the cards left and the
// controls, or the result.
type GameView struct {
	Rows  []RowView
	Tiles []CardView
	// Won is true when the player found every group. Only a win ends the
	// game.
	Won bool
	// Mistakes counts the wrong guesses.
	Mistakes int
	Toast    string
	// Seq changes with each guess, so a new toast replaces the old one.
	Seq   int
	Share string
	// Grid is the emoji grid of the guesses, as the page shows it.
	Grid  string
	Stats *StatsView
	// History lists the accepted guesses, oldest first.
	History []GuessView
}

// NewGameView returns the game view of a state. order is the card order of
// the player. st is nil when the game is not over or the totals are unknown.
func NewGameView(
	p *puzzle.Puzzle,
	cards *[puzzle.Size]CardView,
	s *game.State,
	order []int,
	st *store.Stats,
) GameView {
	v := GameView{
		Won:      s.Won(),
		Mistakes: s.Mistakes,
		Seq:      len(s.Guesses),
	}

	row := func(g int) RowView {
		gr := p.Groups[g]
		r := RowView{Label: gr.Label, Color: gr.Tier.Color()}

		for _, pos := range gr.Cards {
			r.Cards = append(r.Cards, cards[pos])
		}

		return r
	}

	v.History = history(p, cards, s)

	for _, g := range s.Solved {
		v.Rows = append(v.Rows, row(g))
	}

	if v.Won {
		v.Share = ShareText(p, s)
		v.Grid = s.Grid(&p.Content)
		if st != nil {
			sv := NewStatsView(p, st)
			v.Stats = &sv
		}

		return v
	}

	for _, pos := range s.Remaining(&p.Content, order) {
		v.Tiles = append(v.Tiles, cards[pos])
	}

	switch s.Last {
	case game.OneAway:
		v.Toast = "One away…"
	case game.Wrong:
		v.Toast = "Not a group."
	case game.Repeat:
		v.Toast = "Already guessed: not a group."
		if s.RepeatOf == game.OneAway {
			v.Toast = "Already guessed: one away…"
		}
	}

	return v
}

// ShareText is the text that Share copies: the name, the emoji grid and the
// link.
func ShareText(p *puzzle.Puzzle, s *game.State) string {
	head := "KeyForge Chains · random puzzle"
	link := SiteURL + PuzzleURL(p.ID)

	if p.Daily() {
		head = fmt.Sprintf("KeyForge Chains #%d (%s)", p.Number(), p.Day.Format(puzzle.DateLayout))
	}

	return head + "\n" + s.Grid(&p.Content) + "\n" + link
}

// StatsView is the totals of all players, after the game.
type StatsView struct {
	Plays    int
	Mistakes string
	Hardest  string
}

// NewStatsView summarizes the totals of a puzzle.
func NewStatsView(p *puzzle.Puzzle, st *store.Stats) StatsView {
	v := StatsView{Plays: st.Plays}
	if st.Plays == 0 {
		return v
	}

	v.Mistakes = strconv.FormatFloat(float64(st.Mistakes)/float64(st.Plays), 'f', 1, 64)

	// The hardest group is the one that players solve last most often. A tie
	// goes to the higher tier.
	last := puzzle.Groups - 1
	hardest := 0

	for g := range puzzle.Groups {
		if st.GroupOrder[g][last] >= st.GroupOrder[hardest][last] {
			hardest = g
		}
	}

	share := st.GroupOrder[hardest][last] * 100 / st.Plays
	v.Hardest = fmt.Sprintf("%s (solved last by %d%%)", p.Groups[hardest].Label, share)

	return v
}

// stateExpr is the expression of the page's starting signals.
func stateExpr(v PageView) string {
	order := make([]int, puzzle.Size)
	for i := range order {
		order[i] = i
	}

	return "chains.state(" + js(v.ID) + ", " + js(order) + ")"
}

// js returns v as a JavaScript literal.
func js(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}

	return string(b)
}

func pickExpr(pos int) string { return fmt.Sprintf("$pick = chains.toggle($pick, %d)", pos) }

func pickedExpr(pos int) string { return fmt.Sprintf("$pick.includes(%d)", pos) }

func orderExpr(pos int) string { return fmt.Sprintf("$order.indexOf(%d)", pos) }

// peekID is the element ID of the card view template of the card at pos.
func peekID(pos int) string { return "peek-" + strconv.Itoa(pos) }

// peekRef names the card view of the card at pos in data-mk-peek.
func peekRef(pos int) string { return "#" + peekID(pos) }

func tierClass(color string) string { return "tier-" + color }

func itoa(n int) string { return strconv.Itoa(n) }

// OGImageURL is the path of a puzzle's link-preview image, a WebP. A day's
// image has the day in its path, so today's image never goes stale.
func OGImageURL(id string) string {
	if _, ok := puzzle.ParseDay(id); ok {
		return "/og/d/" + id + ".webp"
	}

	return "/og/p/" + id + ".webp"
}
