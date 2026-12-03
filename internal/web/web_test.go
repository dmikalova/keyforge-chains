package web

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/dmikalova/mklv-ui/layout"

	"github.com/dmikalova/keyforge-chains/internal/category"
	"github.com/dmikalova/keyforge-chains/internal/game"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/store"
)

func testPuzzle() *puzzle.Puzzle {
	p := &puzzle.Puzzle{ID: "2018-11-16", Day: time.Date(2018, 11, 16, 0, 0, 0, 0, time.UTC)}

	for i := range p.Cards {
		p.Cards[i] = puzzle.Card{
			ID:       "c",
			Title:    "Card",
			Type:     "creature",
			TypeName: "Creature",
			Image:    "x.webp",
		}
	}

	for g := range p.Groups {
		p.Groups[g] = puzzle.Group{
			Tier:  category.Tier(g),
			Label: "Group " + itoa(g),
			Cards: [4]int{4 * g, 4*g + 1, 4*g + 2, 4*g + 3},
		}
	}

	return p
}

func TestShareAndStats(t *testing.T) {
	p := testPuzzle()
	s := game.Replay(&p.Content, [][]int{{0, 1, 2, 4}, {0, 1, 2, 3}}, false, false)

	if got := ShareText(
		p,
		&s,
	); got != "KeyForge Chains #2 (2018-11-16)\n🟨🟨🟨🟩\n🟨🟨🟨🟨\nhttps://chains.keyforge.cards/d/2018-11-16" {
		t.Errorf("ShareText = %q", got)
	}

	st := &store.Stats{Plays: 4, Solves: 3, Mistakes: 6, GroupSolves: [4]int{4, 3, 1, 1}}
	v := NewStatsView(p, st)

	if v.SolveRate != "75%" || v.Mistakes != "1.5" || v.Hardest != "Group 3 (25% solved)" {
		t.Errorf("stats = %+v", v)
	}

	if NewStatsView(p, &store.Stats{}).SolveRate != "" {
		t.Error("no plays gave a solve rate")
	}
}

func TestPageRenders(t *testing.T) {
	p := testPuzzle()
	today := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)
	v := NewPageView(p, DayNav{Day: p.Day, Today: today}, "/d/2018-11-16", true)

	var b bytes.Buffer
	if err := PuzzlePage(v).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	html := b.String()

	for _, want := range []string{
		"Puzzle #2", `data-pos="15"`, `alt="Card"`, "feedback-form", "/d/2018-11-15",
		"<title>KeyForge Chains #2 · Nov 16, 2018</title>",
		"the puzzle of Friday, November 16, 2018",
		`<link rel="canonical" href="https://chains.keyforge.cards/d/2018-11-16">`,
		`<meta property="og:image" content="https://chains.keyforge.cards/og/d/2018-11-16.jpg">`,
		`<meta property="og:image:type" content="image/jpeg">`,
		`href="https://gallery.keyforge.cards/card/c"`,
		`class="mk-datenav"`, `<span>Today</span>`, `data-mk-random`,
		`src="/static/js/chains.js?v=`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the page has no %q", want)
		}
	}

	// The site scripts load with defer, after the page.
	if strings.Contains(html, `chains.js?v=`+Site.Files.Version("js/chains.js")+`">`) {
		t.Error("chains.js is not deferred")
	}

	if strings.Contains(html, "<footer") || strings.Count(html, "<h1") != 1 {
		t.Error("the page has a footer or not one h1")
	}

	if strings.Contains(html, "Group 0") {
		t.Error("the page shows a group label before the end")
	}
}

func TestDayNav(t *testing.T) {
	today := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	first := DayNav{Day: puzzle.Epoch, Today: today}
	if first.Prev() != "" || first.Next() != "/d/2018-11-16" ||
		first.Label() != "#1 · Nov 15, 2018" {
		t.Errorf("first day nav: %q %q %q", first.Prev(), first.Next(), first.Label())
	}

	last := DayNav{Day: today, Today: today}
	if last.Next() != "" || !last.IsToday() || last.Prev() != "/d/2026-11-29" {
		t.Errorf("today nav: %q %q", last.Prev(), last.Next())
	}

	if (DayNav{Today: today}).Daily() {
		t.Error("a random puzzle is daily")
	}
}

func TestCalendar(t *testing.T) {
	today := time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC)

	c := layout.NewCalendar(2010, 1, time.Time{}, today, Hooks(today))
	if c.Year != 2018 || c.Month != 11 || c.Prev != "" || c.Next == "" {
		t.Errorf("clamped to %d-%d, prev %q next %q", c.Year, c.Month, c.Prev, c.Next)
	}

	if !c.Weeks[0][0].Blank || !c.Weeks[2][3].Disabled {
		t.Errorf("November 2018 starts on a Thursday: %+v", c.Weeks[0])
	}

	if c.Weeks[2][4].Disabled || c.Weeks[2][4].Date.Day() != 15 ||
		c.Weeks[2][4].URL != "/d/2018-11-15" {
		t.Errorf("2018-11-15 is not playable: %+v", c.Weeks[2][4])
	}

	c = layout.NewCalendar(2030, 5, today, today, Hooks(today))
	if c.Year != 2026 || c.Month != 11 || c.Next != "" {
		t.Errorf("clamped to %d-%d", c.Year, c.Month)
	}

	if got := CalendarURL(2020, 13, today); got != "/calendar?month=2021-01&day=2026-11-30" {
		t.Errorf("CalendarURL = %q", got)
	}
}

func TestHistory(t *testing.T) {
	p := testPuzzle()

	var cards [puzzle.Size]CardView
	for i, c := range &p.Cards {
		cards[i] = NewCardView(i, c)
	}

	s := game.Replay(&p.Content, [][]int{{0, 1, 2, 4}, {0, 4, 8, 12}, {2, 1, 0, 3}}, false, false)
	v := NewGameView(p, &cards, &s, nil, nil)

	want := []struct{ result, tag, color string }{
		{"one-away", "One away", ""},
		{"wrong", "Wrong", ""},
		{"correct", "Solved", "yellow"},
	}

	if len(v.History) != len(want) {
		t.Fatalf("History = %+v", v.History)
	}

	for i, w := range want {
		h := v.History[i]
		if h.Result != w.result || h.Tag != w.tag || h.Color != w.color || len(h.Cards) != 4 {
			t.Errorf("guess %d = %s %q %q %d cards", i, h.Result, h.Tag, h.Color, len(h.Cards))
		}
	}

	var b bytes.Buffer
	if err := Game(v).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	html := b.String()
	_, hist, ok := strings.Cut(html, `class="history"`)
	if !ok {
		t.Fatal("the game has no history")
	}
	if strings.Contains(hist, "Group 0") {
		t.Error("the history shows a label")
	}
}
