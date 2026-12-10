package web

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/peek"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/game"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/store"
)

// SiteURL is the production address of the site. The canonical links, the
// sitemap and the share text use it. Do not use the request host: a Cloud
// Run host must not get into a link.
const SiteURL = "https://chains.keyforge.cards"

// GalleryBase is the card gallery. A card's page is GalleryBase + "/card/<id>".
// The gallery robots.txt keeps search engines off "/?card=", so the links
// use the card page.
const GalleryBase = "https://gallery.keyforge.cards"

// GalleryLabel is the text of the gallery link in the card view. The link is
// a section of its own, not the title, because the page hides it until the
// game ends (app.css).
const GalleryLabel = "Open in the card gallery"

// CardView is one card of a puzzle as the page shows it.
type CardView struct {
	Pos int
	puzzle.Card
	ImageURL   string
	GalleryURL string
	Facts      []Fact
	// Paragraphs are the lines of the card text.
	Paragraphs []string
}

// Fact is one row of the card zoom.
type Fact struct {
	Label string
	Value string
}

// NewCardView returns the view of the card at position pos.
func NewCardView(pos int, c puzzle.Card) CardView {
	v := CardView{
		Pos:        pos,
		Card:       c,
		ImageURL:   catalog.ImageURL(c.Image),
		GalleryURL: GalleryBase + "/card/" + url.PathEscape(c.ID),
	}

	add := func(label, value string) {
		if value != "" {
			v.Facts = append(v.Facts, Fact{label, value})
		}
	}

	add("House", c.HouseName)
	add("Type", c.TypeName)
	add("Traits", traitList(c.Traits))
	add("Power", c.Power)

	if c.Armor > 0 {
		add("Armor", strconv.Itoa(c.Armor))
	}

	if c.Aember > 0 {
		add("Æmber", strconv.Itoa(c.Aember))
	}

	set := c.SetName
	if c.Number != "" {
		set += " #" + c.Number
	}

	add("Set", set)
	add("First set", c.FirstSetName)
	add("Rarity", c.Rarity)

	if c.Anomaly {
		add("Frame", "Anomaly")
	}

	add("Artist", c.Artist)

	for p := range strings.SplitSeq(c.Text, "\n") {
		if p = strings.TrimSpace(p); p != "" {
			v.Paragraphs = append(v.Paragraphs, p)
		}
	}

	return v
}

func traitList(traits []string) string {
	out := make([]string, len(traits))
	for i, t := range traits {
		if t != "" {
			out[i] = strings.ToUpper(t[:1]) + t[1:]
		}
	}

	return strings.Join(out, " • ")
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
	// AfterLoss is true for the first guess after the 4th mistake. The
	// history shows a line before it.
	AfterLoss bool
	// Late is true for every guess after the 4th mistake.
	Late bool
}

// history returns the guess history of a state.
func history(p *puzzle.Puzzle, cards *[puzzle.Size]CardView, s *game.State) []GuessView {
	groupOf := p.GroupOf()
	out := make([]GuessView, 0, len(s.Guesses))

	for i, g := range s.Guesses {
		gv := GuessView{Result: "wrong", Tag: "Wrong"}
		gv.Late = s.LostAt > 0 && i >= s.LostAt
		gv.AfterLoss = s.LostAt > 0 && i == s.LostAt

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

// RowView is a solved or revealed group.
type RowView struct {
	Label    string
	Color    string
	Cards    []CardView
	Revealed bool
}

// GameView is the game part of the page: the rows, the cards left and the
// controls, or the result.
type GameView struct {
	Rows  []RowView
	Tiles []CardView
	// MistakesLeft counts down from game.MaxMistakes.
	MistakesLeft int
	Over, Won    bool
	// Lost is true after the 4th mistake. Waiting is true while the player
	// has not chosen to keep guessing or to see the answers; Continued is
	// true when the player keeps guessing.
	Lost, Waiting, Continued bool
	// Mistakes counts every mistake, also the ones after the loss.
	Mistakes int
	// SolvedLate is true when the player found every group after the loss.
	SolvedLate bool
	Toast      string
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
		MistakesLeft: max(game.MaxMistakes-s.Mistakes, 0),
		Over:         s.Over(),
		Won:          s.Won(),
		Lost:         s.Lost(),
		Waiting:      s.Waiting(),
		Continued:    s.Lost() && s.Continued && !s.Over(),
		Mistakes:     s.Mistakes,
		SolvedLate:   s.Lost() && s.AllSolved(),
		Seq:          len(s.Guesses),
	}

	row := func(g int, revealed bool) RowView {
		gr := p.Groups[g]
		r := RowView{Label: gr.Label, Color: gr.Tier.Color(), Revealed: revealed}

		for _, pos := range gr.Cards {
			r.Cards = append(r.Cards, cards[pos])
		}

		return r
	}

	v.History = history(p, cards, s)

	for _, g := range s.Solved {
		v.Rows = append(v.Rows, row(g, false))
	}

	if v.Over {
		for g := range puzzle.Groups {
			if !s.IsSolved(g) {
				v.Rows = append(v.Rows, row(g, true))
			}
		}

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
		v.Toast = "Already guessed!"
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
	Plays     int
	SolveRate string
	Mistakes  string
	Hardest   string
}

// NewStatsView summarizes the totals of a puzzle.
func NewStatsView(p *puzzle.Puzzle, st *store.Stats) StatsView {
	v := StatsView{Plays: st.Plays}
	if st.Plays == 0 {
		return v
	}

	v.SolveRate = strconv.Itoa(st.Solves*100/st.Plays) + "%"
	v.Mistakes = strconv.FormatFloat(float64(st.Mistakes)/float64(st.Plays), 'f', 1, 64)

	// The hardest group is the one solved least often. A tie goes to the
	// higher tier.
	hardest := 0
	for g := range puzzle.Groups {
		if st.GroupSolves[g] <= st.GroupSolves[hardest] {
			hardest = g
		}
	}

	solved := st.GroupSolves[hardest] * 100 / st.Plays
	v.Hardest = fmt.Sprintf("%s (%d%% solved)", p.Groups[hardest].Label, solved)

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

// cardPeek is the card view of a card: the image, the facts, the text, the
// flavor text and the gallery link. The facts are the ones that the groups
// use, so a player can look at them during the game.
func cardPeek(c CardView) peek.View {
	facts := make([]peek.Fact, len(c.Facts))
	for i, f := range c.Facts {
		facts[i] = peek.Fact{Label: f.Label, Value: f.Value}
	}

	return peek.View{
		Title: c.Title,
		Image: peek.Image{URL: c.ImageURL, Lazy: true},
		Sections: []templ.Component{
			peek.Facts(facts),
			peek.Text(c.Paragraphs),
			peek.Flavor(c.Flavor),
			peek.Links([]peek.Link{{URL: c.GalleryURL, Label: GalleryLabel, NewTab: true}}),
		},
	}
}

func tierClass(color string) string { return "tier-" + color }

func itoa(n int) string { return strconv.Itoa(n) }

func mistakeDots(left int) []bool {
	dots := make([]bool, game.MaxMistakes)
	for i := range dots {
		dots[i] = i < left
	}

	return dots
}

// OGImageURL is the path of a puzzle's link-preview image, a JPEG. A day's
// image has the day in its path, so today's image never goes stale.
func OGImageURL(id string) string {
	if _, ok := puzzle.ParseDay(id); ok {
		return "/og/d/" + id + ".jpg"
	}

	return "/og/p/" + id + ".jpg"
}
