// Command uicheck plays the puzzle page in headless Chrome at a desk width
// and a phone width. It checks what the Go tests do not reach: the page is
// not blank, a full game plays to the end, a loss reveals the groups, the
// zoom opens, the progress comes back after a reload, and the phone layout
// has no horizontal scroll. Run it with `mage ui:check`.
//
// It reads the answers from the database, because the page never has them.
// It is its own module, so the site's module does not depend on chromedp.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/jackc/pgx/v5"
)

func main() {
	base := flag.String("base", "http://localhost:8080", "the URL of the site")
	out := flag.String("out", "tmp/ui", "the directory for the screenshots")
	db := flag.String(
		"db", "", "the database URL, to read the answers; without it, check a deployed site",
	)
	day := flag.String("day", "2018-11-15", "the day to play")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o750); err != nil {
		fmt.Println("ERROR", err)
		os.Exit(1)
	}

	failed := false

	for _, w := range []width{{"wide", 1280, 900, false}, {"narrow", 390, 844, true}} {
		if !run(*base, *out, *db, *day, w) {
			failed = true
		}
	}

	if failed {
		fmt.Println("FAILED")
		os.Exit(1)
	}

	fmt.Println("ALL UI CHECKS PASS")
}

// width is one screen size.
type width struct {
	name   string
	w, h   int64
	mobile bool
}

// checker runs the checks at one width.
type checker struct {
	ctx    context.Context
	base   string
	out    string
	db     string
	w      width
	failed bool
}

func run(base, out, db, day string, w width) bool {
	actx, cancel := chromedp.NewExecAllocator(
		context.Background(),
		chromedp.DefaultExecAllocatorOptions[:]...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(actx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	c := &checker{ctx: ctx, base: base, out: out, db: db, w: w}

	chromedp.ListenTarget(ctx, func(ev any) {
		switch e := ev.(type) {
		case *runtime.EventConsoleAPICalled:
			if e.Type == "error" {
				for _, a := range e.Args {
					c.fail("console error", string(a.Value)+" "+a.Description)
				}
			}
		case *runtime.EventExceptionThrown:
			c.fail("exception", e.ExceptionDetails.Text+" "+exception(e.ExceptionDetails))
		}
	})

	c.must(chromedp.Run(ctx, emulation.SetDeviceMetricsOverride(w.w, w.h, 2, w.mobile)))

	c.localToday()
	c.frame(day)

	if db == "" {
		c.live(day)

		return !c.failed
	}

	c.win(day)
	c.zoom()
	c.reload(day)
	c.lose()
	c.calendar(day, true)

	return !c.failed
}

func exception(d *runtime.ExceptionDetails) string {
	if d.Exception == nil {
		return ""
	}

	return d.Exception.Description
}

func (c *checker) fail(label, got string) {
	c.failed = true
	fmt.Printf("FAIL %s %s: %s\n", c.w.name, label, got)
}

func (c *checker) expect(label string, ok bool, got string) {
	if !ok {
		c.fail(label, got)

		return
	}

	fmt.Printf("PASS %s %s: %s\n", c.w.name, label, got)
}

func (c *checker) must(err error) {
	if err != nil {
		fmt.Printf("ERROR %s: %v\n", c.w.name, err)
		os.Exit(1)
	}
}

func (c *checker) wait(d time.Duration) { c.must(chromedp.Run(c.ctx, chromedp.Sleep(d))) }

func (c *checker) eval(js string) string {
	var s string
	c.must(chromedp.Run(c.ctx, chromedp.Evaluate(js, &s)))

	return s
}

func (c *checker) open(path string) {
	c.must(chromedp.Run(c.ctx, chromedp.Navigate(c.base+path), chromedp.WaitReady("body")))
	c.wait(900 * time.Millisecond)
}

func (c *checker) shot(name string) {
	var b []byte
	c.must(
		chromedp.Run(c.ctx, chromedp.Sleep(400*time.Millisecond), chromedp.FullScreenshot(&b, 80)),
	)
	c.must(os.WriteFile(filepath.Join(c.out, c.w.name+"-"+name+".jpg"), b, 0o600))
}

// jsClick clicks the first element that matches the selector.
func (c *checker) jsClick(sel string) bool {
	ok := c.eval(`(() => { const e = document.querySelector(` + strconv.Quote(sel) +
		`); if (!e) return 'missing'; e.click(); return 'ok' })()`)
	if ok != "ok" {
		c.fail("click "+sel, ok)

		return false
	}

	return true
}

func (c *checker) count(sel string) int {
	n, _ := strconv.Atoi(
		c.eval(`String(document.querySelectorAll(` + strconv.Quote(sel) + `).length)`),
	)

	return n
}

func (c *checker) text(sel string) string {
	return c.eval(`document.querySelector(` + strconv.Quote(sel) + `)?.innerText ?? ''`)
}

// noSideScroll checks that the page is no wider than the screen.
func (c *checker) noSideScroll(label string) {
	got := c.eval(`document.documentElement.scrollWidth + ' <= ' + window.innerWidth`)
	parts := strings.Split(got, " <= ")
	a, _ := strconv.Atoi(parts[0])
	b, _ := strconv.Atoi(parts[len(parts)-1])
	c.expect(label+": no horizontal scroll", a <= b, got)
}

// guess selects the cards at the positions and submits them.
func (c *checker) guess(pos []int) {
	c.jsClick("#game .controls button:nth-child(2)") // Deselect all

	for _, p := range pos {
		c.jsClick(fmt.Sprintf(`.tile[data-pos="%d"] .pick`, p))
	}

	c.wait(150 * time.Millisecond)
	c.jsClick("#game .controls button.primary")
	c.wait(1200 * time.Millisecond)
}

type content struct {
	Groups []struct {
		Label string `json:"label"`
		Cards []int  `json:"cards"`
	} `json:"groups"`
}

// answer reads the groups of a puzzle from the database.
func (c *checker) answer(id string) content {
	conn, err := pgx.Connect(c.ctx, c.db)
	c.must(err)

	defer func() { _ = conn.Close(c.ctx) }()

	var raw []byte
	c.must(
		conn.QueryRow(c.ctx, `SELECT content FROM keyforge_chains.puzzles WHERE id = $1`, id).
			Scan(&raw),
	)

	var out content
	c.must(json.Unmarshal(raw, &out))

	return out
}

// win plays a day's puzzle to a win, with one "one away" mistake first.
func (c *checker) win(day string) {
	c.open("/d/" + day)

	tiles := c.count(".grid .tile")
	c.expect("page shows 16 cards", tiles == 16, strconv.Itoa(tiles))
	c.expect("heading", strings.Contains(c.text("h1"), "Puzzle #"), c.text("h1"))
	// The card image shows the name, so a tile has no caption. The alt text
	// names the card for a screen reader.
	c.expect("no captions", c.count(".tile .cap") == 0, strconv.Itoa(c.count(".tile .cap")))
	c.expect(
		"alt text",
		c.count(`.tile img[alt]:not([alt=""])`) == 16,
		strconv.Itoa(c.count(`.tile img[alt]:not([alt=""])`)),
	)
	c.noSideScroll("start")
	c.shot("start")
	c.cardViews(".grid .tile", "at the start")

	a := c.answer(day)

	g0, g1 := a.Groups[0].Cards, a.Groups[1].Cards
	c.guess([]int{g0[0], g0[1], g0[2], g1[0]})
	c.expect("one away", strings.Contains(c.text(".toast"), "One away"), c.text(".toast"))
	c.shot("one-away")
	c.cardViews(".grid .tile", "after a wrong guess")

	for gi := range a.Groups {
		c.guess(a.Groups[gi].Cards)
		rows := c.count("#game .row")
		c.expect(fmt.Sprintf("group %d solved", gi), rows == gi+1, strconv.Itoa(rows)+" rows")

		if gi == 0 {
			c.cardViews(".grid .tile", "after a right guess")
			c.cardViews("#game .row .row-card", "on a solved row")
		}

		if gi == 1 {
			c.noSideScroll("mid-game")
			c.shot("mid-game")
		}
	}

	c.expect("result", c.text(".result h2") == "Solved!", c.text(".result h2"))
	share := c.eval(`document.querySelector(".result [data-share]")?.dataset.share ?? ""`)
	c.expect("share grid", strings.Contains(share, "KeyForge Chains #1 (2018-11-15)") &&
		strings.Count(share, "\n") == 6, share)
	c.expect("stats", c.count(".stats div") == 4, c.text(".stats"))
	c.history(a)
	// The card views keep working after the end: the solved rows and the
	// guess history.
	c.cardViews("#game .row .row-card", "on a solved row after the end")
	c.cardViews(".history .hist-card", "in the history after the end")
	c.noSideScroll("won")
	c.shot("won")
}

// zoom opens a card's zoom from a solved row and checks its gallery link.
func (c *checker) zoom() {
	c.jsClick("#game .row .row-card")
	c.wait(400 * time.Millisecond)

	open := c.eval(`String(!!document.querySelector('dialog.mk-peek-dialog[open]'))`)
	c.expect("zoom opens", open == "true", open)

	link := c.eval(
		`(() => { const a = document.querySelector('dialog.mk-peek-dialog[open] .mk-card-title a'); ` +
			`return a && getComputedStyle(a).pointerEvents !== 'none' ? a.href : 'hidden' })()`,
	)
	c.expect(
		"gallery link after the end",
		strings.HasPrefix(link, "https://gallery.keyforge.cards/card/"),
		link,
	)
	c.noSideScroll("zoom")
	c.shot("zoom")
	c.jsClick("dialog.mk-peek-dialog[open] [data-mk-close]")
}

// reload checks that the finished game comes back after a reload.
func (c *checker) reload(day string) {
	c.open("/d/" + day)
	c.wait(800 * time.Millisecond)

	rows := c.count("#game .row")
	c.expect(
		"progress restored",
		rows == 4 && c.text(".result h2") == "Solved!",
		strconv.Itoa(rows)+" rows",
	)
}

// lose makes a random puzzle and loses it with 4 mistakes.
func (c *checker) lose() {
	c.open("/")
	c.expect("today renders", c.count(".grid .tile") == 16, strconv.Itoa(c.count(".grid .tile")))

	c.randomDay()

	// A day that the win check did not play.
	c.open("/d/" + loseDay)

	a := c.answer(loseDay)

	for i := range 4 {
		var pos []int
		for g := range 4 {
			pos = append(pos, a.Groups[g].Cards[i])
		}

		c.guess(pos)
	}

	// After the 4th mistake the board stays, with a choice.
	c.expect("the loss offers a choice", c.count(".lost-choice") == 1 && c.count(".result") == 0,
		c.text(".lost-choice"))
	c.expect("no board end before the reveal", c.count("#game[data-over]") == 0, "")
	c.shot("lost-choice")

	c.jsClick(`.lost-choice button.primary`)
	c.wait(1200 * time.Millisecond)
	c.expect(
		"keep guessing",
		strings.Contains(c.text(".lost-choice"), "Still guessing"),
		c.text(".lost-choice"),
	)

	// Find 2 groups after the loss, then show the answers.
	for _, gi := range []int{2, 0} {
		c.guess(a.Groups[gi].Cards)
	}

	c.expect(
		"groups after the loss",
		c.count("#game .row") == 2,
		strconv.Itoa(c.count("#game .row")),
	)
	c.expect(
		"the history marks the loss",
		c.count(".history .after-loss-line") == 1 && c.count(".history li.late") == 2,
		strconv.Itoa(c.count(".history li.late")),
	)
	c.noSideScroll("still guessing")
	c.shot("still-guessing")

	c.jsClick(`.lost-choice button:not(.primary)`)
	c.wait(1200 * time.Millisecond)

	c.expect("loss", c.text(".result h2") == "Next time!", c.text(".result h2"))
	c.expect("the rest revealed", c.count("#game .row.revealed") == 2 && c.count("#game .row") == 4,
		strconv.Itoa(c.count("#game .row.revealed")))
	c.expect("board end after the reveal", c.count("#game[data-over]") == 1, "")
	c.expect(
		"the share grid marks the loss",
		strings.Contains(c.text(".grid-share"), "kept going"),
		c.text(".grid-share"),
	)
	c.noSideScroll("lost")
	c.shot("lost")

	c.solveAfterLoss()
}

// lateDay is the day that the check solves after the loss.
const lateDay = "2018-11-17"

// solveAfterLoss loses a day, keeps guessing and finds every group.
func (c *checker) solveAfterLoss() {
	c.open("/d/" + lateDay)

	a := c.answer(lateDay)

	for i := range 4 {
		var pos []int
		for g := range 4 {
			pos = append(pos, a.Groups[g].Cards[i])
		}

		c.guess(pos)
	}

	c.jsClick(`.lost-choice button.primary`)
	c.wait(1200 * time.Millisecond)

	for gi := range a.Groups {
		c.guess(a.Groups[gi].Cards)
	}

	h := c.text(".result h2")
	c.expect("solved after the loss", h == "Solved after 4 mistakes", h)
	c.expect(
		"board end after the last group",
		c.count("#game[data-over]") == 1 && c.count("#game .row") == 4,
		"",
	)
	c.noSideScroll("solved late")
	c.shot("solved-late")

	// A reload shows the same end.
	c.open("/d/" + lateDay)
	c.wait(800 * time.Millisecond)
	c.expect("the late solve comes back", c.text(".result h2") == h, c.text(".result h2"))
}

// calendar opens the day picker and moves to the next month.
func (c *checker) calendar(day string, played bool) {
	c.open("/d/" + day)
	c.jsClick(".mk-datenav-pick")
	c.wait(300 * time.Millisecond)

	shown := c.eval(`String(document.getElementById('mk-calendar-pop').matches(':popover-open'))`)
	c.expect("calendar opens", shown == "true", shown)

	if played {
		won := c.count(`.mk-day[data-status="won"]`)
		c.expect("calendar marks the solved day", won >= 1, strconv.Itoa(won))
	}

	legend := c.text(".mk-cal-legend")
	c.expect("calendar has the legend", strings.Contains(legend, "Solved"), legend)
	c.shot("calendar")

	before := c.text(".mk-cal-title")
	c.jsClick(`[data-mk-cal-month][aria-label="Next month"]`)
	c.wait(800 * time.Millisecond)

	after := c.text(".mk-cal-title")
	c.expect("calendar next month", before != after && after != "", before+" -> "+after)
}

// live checks a deployed site without the database: the pages render, and a
// random day takes 3 guesses of the first cards left, which cannot end it.
func (c *checker) live(day string) {
	for _, path := range []string{"/", "/d/" + day} {
		c.open(path)
		n := c.count(".grid .tile")
		c.expect(path+" shows 16 cards", n == 16, strconv.Itoa(n))
		c.noSideScroll(path)
	}

	c.shot("live-day")

	c.jsClick(`[data-mk-random]`)
	c.wait(2500 * time.Millisecond)

	url := c.eval(`location.pathname`)
	c.expect("random day URL", strings.HasPrefix(url, "/d/"), url)
	c.shot("live-random")

	// 3 guesses cannot end a game, so the live check adds no play to the
	// totals of a real day.
	for i := 0; i < 3 && c.count(".result") == 0; i++ {
		pos := c.eval(
			`[...document.querySelectorAll('.grid .tile')].map(t => t.dataset.pos).filter((_, j, a) => j < 3 || j === 3 + (` +
				strconv.Itoa(
					i,
				) + ` % (a.length - 3))).join(',')`,
		)

		var cards []int

		for p := range strings.SplitSeq(pos, ",") {
			n, _ := strconv.Atoi(p)
			cards = append(cards, n)
		}

		c.guess(cards)

		if i == 0 {
			c.expect("a guess round-trips", c.count("#game .row") == 1 ||
				c.text(".toast") != "", c.text(".toast"))
		}
	}

	c.expect("the game goes on", c.count(".result") == 0, c.text(".toast"))
	c.expect(
		"the history has the guesses",
		c.count(".history li") >= 1,
		strconv.Itoa(c.count(".history li")),
	)
	c.shot("live-guesses")
	c.calendar(day, false)
}

// peek hovers a card on a desk and checks that the peek of its zoom shows.
func (c *checker) peek(sel, when string) {
	if c.w.mobile {
		return
	}

	c.scrollTo(sel)

	xy := c.eval(
		`(() => { const r = document.querySelector(` + strconv.Quote(
			sel,
		) + `).getBoundingClientRect(); ` +
			`return (r.x + r.width / 2) + ',' + (r.y + r.height / 2) })()`,
	)

	var x, y float64
	if _, err := fmt.Sscanf(xy, "%g,%g", &x, &y); err != nil {
		c.fail("peek position", xy)

		return
	}

	c.must(chromedp.Run(c.ctx, input.DispatchMouseEvent(input.MouseMoved, x, y)))
	c.wait(1200 * time.Millisecond)

	shown := c.eval(`(() => { const p = document.querySelector('.mk-peek'); ` +
		`return p && !p.hidden ? p.querySelector('h2')?.innerText ?? 'empty' : 'hidden' })()`)
	c.expect("hover shows a peek "+when, shown != "hidden" && shown != "empty", shown)
	// The peek lives outside the zoom dialog. Its facts must still show as
	// two columns, like the zoom.
	grid := c.eval(`(() => { const d = document.querySelector('.mk-peek dl'); ` +
		`return d ? getComputedStyle(d).display : 'none' })()`)
	c.expect("the peek facts are a grid "+when, grid == "grid", grid)
	// No screenshot: a screenshot fires the events that hide the peek.

	c.must(chromedp.Run(c.ctx, input.DispatchMouseEvent(input.MouseMoved, 1, 1)))
	c.wait(300 * time.Millisecond)

	hidden := c.eval(`String(document.querySelector('.mk-peek')?.hidden)`)
	c.expect("the peek hides "+when, hidden == "true", hidden)
}

// longPress holds a card on a phone. The zoom must open, the card must not
// be selected, and the phone's own image menu must be off: no drag, no text
// selection, and a context menu event that the page cancels.
func (c *checker) longPress(sel, when string) {
	if !c.w.mobile {
		return
	}

	c.must(chromedp.Run(c.ctx, emulation.SetTouchEmulationEnabled(true).WithMaxTouchPoints(5)))
	c.scrollTo(sel)

	xy := c.eval(
		`(() => { const r = document.querySelector(` + strconv.Quote(
			sel,
		) + `).getBoundingClientRect(); ` +
			`return (r.x + r.width / 2) + ',' + (r.y + r.height / 2) })()`,
	)

	var x, y float64
	if _, err := fmt.Sscanf(xy, "%g,%g", &x, &y); err != nil {
		c.fail("long press position", xy)

		return
	}

	before := c.count(".tile.selected")

	pt := []*input.TouchPoint{{X: x, Y: y}}
	c.must(chromedp.Run(c.ctx, input.DispatchTouchEvent(input.TouchStart, pt)))
	c.wait(800 * time.Millisecond)
	c.must(chromedp.Run(c.ctx, input.DispatchTouchEvent(input.TouchEnd, []*input.TouchPoint{})))
	c.wait(400 * time.Millisecond)

	open := c.eval(`String(!!document.querySelector('dialog.mk-peek-dialog[open]'))`)
	c.expect("long press opens the zoom "+when, open == "true", open)

	picked := c.count(".tile.selected")
	c.expect("long press does not change the selection "+when, picked == before,
		strconv.Itoa(before)+" -> "+strconv.Itoa(picked))

	// Each card image must turn off the native image menu.
	got := c.eval(`(() => {
		const out = [];
		for (const sel of [` + strconv.Quote(sel+" img") + `, 'dialog.mk-peek-dialog[open] .mk-card-image img']) {
			const img = document.querySelector(sel);
			if (!img) { out.push(sel + ' missing'); continue; }
			const s = getComputedStyle(img);
			if (img.draggable) out.push(sel + ' draggable');
			if (s.userSelect !== 'none' && s.webkitUserSelect !== 'none') out.push(sel + ' selectable');
			const e = new MouseEvent('contextmenu', { bubbles: true, cancelable: true });
			img.dispatchEvent(e);
			if (!e.defaultPrevented) out.push(sel + ' context menu');
		}
		return out.join('; ') || 'ok';
	})()`)
	c.expect("no native image menu on a long press "+when, got == "ok", got)
	c.shot("long-press-" + strings.ReplaceAll(when, " ", "-"))

	c.jsClick("dialog.mk-peek-dialog[open] [data-mk-close]")
	c.must(chromedp.Run(c.ctx, emulation.SetTouchEmulationEnabled(false)))
}

// cardViews checks every way to open a card's details on the first card
// that matches sel: the hover peek on a desk, the long press on a phone, and
// the i button (or a tap on a solved row's card).
func (c *checker) cardViews(sel, when string) {
	c.peek(sel, when)
	c.longPress(sel, when)

	button := sel + " .info"
	if strings.Contains(sel, "row-card") || strings.Contains(sel, "hist-card") {
		button = sel
	}

	before := c.count(".tile.selected")

	c.jsClick(button)
	c.wait(300 * time.Millisecond)

	open := c.eval(`String(!!document.querySelector('dialog.mk-peek-dialog[open]'))`)
	c.expect("the i button opens the zoom "+when, open == "true", open)

	if open == "true" {
		c.jsClick("dialog.mk-peek-dialog[open] [data-mk-close]")
	}

	after := c.count(".tile.selected")
	c.expect("opening the zoom changes no selection "+when, after == before,
		strconv.Itoa(before)+" -> "+strconv.Itoa(after))
}

// history checks the guess history after the won game: one "One away" row
// and 4 right rows, no group label, and no mark on the odd card.
func (c *checker) history(a content) {
	n := c.count(".history li")
	c.expect("history has every guess", n == 5, strconv.Itoa(n))

	first := c.eval(`(() => { const li = document.querySelector('.history li'); ` +
		`return li.className + ' | ' + li.querySelector('.guess-tag').innerText + ' | ' + li.querySelectorAll('img').length })()`)
	c.expect(
		"history starts with the one-away guess",
		strings.Contains(first, "one-away") && strings.Contains(first, "One away") &&
			strings.HasSuffix(first, "| 4"),
		first,
	)

	bg := c.eval(
		`getComputedStyle(document.querySelector('.history li.correct')).backgroundColor + ' vs ' + ` +
			`getComputedStyle(document.querySelector('.history li.one-away')).backgroundColor`,
	)
	parts := strings.Split(bg, " vs ")
	c.expect("a right guess has its group color", len(parts) == 2 && parts[0] != parts[1], bg)

	right := c.count(".history li.correct")
	c.expect("history colors the right guesses", right == 4, strconv.Itoa(right))

	text := c.text(".history")
	for _, g := range a.Groups {
		if strings.Contains(text, g.Label) {
			c.fail("history shows a label", g.Label)
		}
	}

	marks := c.count(".history .odd, .history [data-odd]")
	c.expect("history marks no odd card", marks == 0, strconv.Itoa(marks))
	c.noSideScroll("history")
}

// loseDay is the day that the lose check plays. It is not the day of the win
// check, so its progress starts fresh.
const loseDay = "2018-11-16"

// randomDay clicks Random and checks that it opens a day from puzzle #1 to
// today, never a future day.
func (c *checker) randomDay() {
	c.jsClick(`[data-mk-random]`)
	c.wait(1500 * time.Millisecond)

	url := c.eval(`location.pathname`)
	day, ok := strings.CutPrefix(url, "/d/")

	d, err := time.Parse(time.DateOnly, day)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	c.expect("Random opens a past day", ok && err == nil &&
		!d.Before(time.Date(2018, 11, 15, 0, 0, 0, 0, time.UTC)) && !d.After(today), url)
	c.expect("the random day renders", c.count(".grid .tile")+c.count("#game .row") > 0, url)
}

// localToday sets the browser to a far-east time zone and checks that the
// script writes the tz cookie and that "/" shows the day of that zone. The
// first page is made for the zone that the server knew, so the script may
// load it again one time.
func (c *checker) localToday() {
	// The two zones are 25 hours apart, so at any time at least one of them
	// is on another day than UTC, and the check cannot pass by chance.
	days := map[string]string{}

	for _, zone := range []string{"Pacific/Kiritimati", "Pacific/Pago_Pago"} {
		c.must(chromedp.Run(c.ctx, emulation.SetTimezoneOverride(zone)))

		c.open("/")
		c.wait(1500 * time.Millisecond)

		got := c.eval(`(document.cookie.match(/(?:^|; )tz=([^;]*)/) || [])[1] || ''`)
		c.expect("the tz cookie "+zone, got == zone, got)

		local := c.eval(`new Date().toLocaleDateString('en-CA')`)
		served := c.eval(`document.getElementById('play')?.dataset.today ?? ''`)
		c.expect("/ shows the local day in "+zone, served == local, served+" vs "+local)

		days[zone] = served
	}

	c.expect(
		"the two zones are on two days",
		days["Pacific/Kiritimati"] != days["Pacific/Pago_Pago"],
		fmt.Sprint(days),
	)

	c.must(chromedp.Run(c.ctx, emulation.SetTimezoneOverride("")))
}

// scrollTo puts the first match of sel in the middle of the screen, so a
// pointer event at its place reaches it.
func (c *checker) scrollTo(sel string) {
	c.eval(
		`(() => { document.querySelector(` + strconv.Quote(
			sel,
		) + `)?.scrollIntoView({block: "center"}); return "" })()`,
	)
	c.wait(300 * time.Millisecond)
}
