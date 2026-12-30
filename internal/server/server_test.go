package server

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/fixture"
	"github.com/dmikalova/keyforge-chains/internal/game"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/store"
)

// fakeStore keeps puzzles and totals in memory.
type fakeStore struct {
	mu      sync.Mutex
	puzzles map[string]puzzle.Puzzle
	stats   map[string]store.Stats
	records int
}

func newFakeStore() *fakeStore {
	return &fakeStore{puzzles: map[string]puzzle.Puzzle{}, stats: map[string]store.Stats{}}
}

func (f *fakeStore) Puzzle(_ context.Context, id string) (puzzle.Puzzle, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	p, ok := f.puzzles[id]
	if !ok {
		return p, store.ErrNotFound
	}

	return p, nil
}

func (f *fakeStore) ClaimDay(
	ctx context.Context,
	d time.Time,
	ds string,
	c puzzle.Content,
) (puzzle.Puzzle, error) {
	id := d.Format(puzzle.DateLayout)

	f.mu.Lock()
	if _, ok := f.puzzles[id]; !ok {
		f.puzzles[id] = puzzle.Puzzle{ID: id, Day: d, Dataset: ds, Content: c}
	}
	f.mu.Unlock()

	return f.Puzzle(ctx, id)
}

func (f *fakeStore) CreateRandom(_ context.Context, id, ds string, c puzzle.Content) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, ok := f.puzzles[id]; ok {
		return store.ErrIDTaken
	}

	f.puzzles[id] = puzzle.Puzzle{ID: id, Dataset: ds, Content: c}

	return nil
}

func (f *fakeStore) Record(_ context.Context, id string, p store.Play) (store.Stats, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	st := f.stats[id]
	st.Plays++
	st.Mistakes += p.Mistakes

	for n, g := range p.Solved {
		st.GroupOrder[g][n]++
	}

	f.stats[id] = st
	f.records++

	return st, nil
}

func (f *fakeStore) Stats(_ context.Context, id string) (store.Stats, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.stats[id], nil
}

var now = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

func newTestServer(t *testing.T) (*httptest.Server, *fakeStore) {
	t.Helper()

	fs := newFakeStore()
	s := New(Options{
		Store:   fs,
		Catalog: catalog.NewStatic(fixture.Dataset(1)),
		Feedback: http.HandlerFunc(
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
		),
		OG:  testOG(t, nil),
		Now: func() time.Time { return now },
	})

	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)

	return ts, fs
}

func get(t *testing.T, ts *httptest.Server, path string) (int, string) {
	t.Helper()

	resp, err := ts.Client().Get(ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = resp.Body.Close() }()

	b, _ := io.ReadAll(resp.Body)

	return resp.StatusCode, string(b)
}

func TestPages(t *testing.T) {
	ts, fs := newTestServer(t)

	tests := []struct {
		path string
		code int
		want string
	}{
		{"/", http.StatusOK, "Puzzle #2938"},
		{"/", http.StatusOK, `fill="var(--primary-container)"`},
		{"/d/2018-11-15", http.StatusOK, "Puzzle #1"},
		{"/d/2018-11-14", http.StatusNotFound, ""},
		{"/d/2026-12-02", http.StatusNotFound, ""},
		{"/d/nonsense", http.StatusNotFound, ""},
		{"/p/abcdefgh", http.StatusNotFound, ""},
		{"/p/bad", http.StatusNotFound, ""},
		{"/health", http.StatusOK, "ok"},
		{"/robots.txt", http.StatusOK, "User-agent"},
		{"/favicon.svg", http.StatusOK, "<svg"},
		{"/calendar?month=2018-11&day=2018-11-15", http.StatusOK, `class="mk-calendar"`},
		{"/no-such-page", http.StatusNotFound, "Page not found"},
		// The Random link of the header is a GET to a random day.
		{"/random", http.StatusOK, "Puzzle #"},
		// A trailing slash goes to the path without it.
		{"/d/2018-11-15/", http.StatusOK, "Puzzle #1"},
	}

	for _, tt := range tests {
		code, body := get(t, ts, tt.path)
		if code != tt.code || !strings.Contains(body, tt.want) {
			t.Errorf("GET %s = %d, want %d with %q", tt.path, code, tt.code, tt.want)
		}
	}

	resp, err := ts.Client().Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}

	_ = resp.Body.Close()

	if resp.Header.Get("X-Frame-Options") != "DENY" ||
		resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("security headers = %v", resp.Header)
	}

	if _, ok := fs.puzzles["2026-11-30"]; !ok {
		t.Error("today's puzzle was not stored")
	}

	// The same day gives the same puzzle.
	_, a := get(t, ts, "/d/2018-11-15")
	_, b := get(t, ts, "/d/2018-11-15")

	if a != b {
		t.Error("a day's page changed between two requests")
	}
}

// TestPageHidesTheAnswer checks that a fresh page has no group label and no
// group key.
var styleBlock = regexp.MustCompile(`(?s)<style[^>]*>.*?</style>`)

func TestPageHidesTheAnswer(t *testing.T) {
	ts, fs := newTestServer(t)
	_, body := get(t, ts, "/d/2018-11-15")
	p := fs.puzzles["2018-11-15"]

	if strings.Contains(body, `class="row-label"`) {
		t.Error("the page shows a solved row")
	}

	// The card zooms list the facts of each card, and a fact can read like a
	// label (the frame "Anomaly"). The labels must not be in the rest of the
	// page.
	game, _, _ := strings.Cut(body, `<div id="zooms">`)

	// The CSS of the page has words such as [type="color"] that are also
	// group keys, so the key check skips the style blocks.
	markup := styleBlock.ReplaceAllString(body, "")

	for _, g := range p.Groups {
		if strings.Contains(markup, `"`+g.Key+`"`) || strings.Contains(game, ">"+g.Label+"<") ||
			strings.Contains(game, ">"+html.EscapeString(g.Label)+"<") {
			t.Errorf("the page shows group %q", g.Label)
		}
	}
}

func TestRandomGoesToARandomDay(t *testing.T) {
	ts, fs := newTestServer(t)

	client := ts.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	days := map[string]bool{}

	for range 40 {
		resp, err := client.Post(ts.URL+"/random", "", nil)
		if err != nil {
			t.Fatal(err)
		}

		_ = resp.Body.Close()

		loc := resp.Header.Get("Location")
		day, ok := strings.CutPrefix(loc, "/d/")

		d, valid := puzzle.ParseDay(day)
		if resp.StatusCode != http.StatusSeeOther || !ok || !valid ||
			d.Before(puzzle.Epoch) || d.After(puzzle.Today(now)) {
			t.Fatalf("POST /random = %d %q", resp.StatusCode, loc)
		}

		days[day] = true
	}

	if len(days) < 30 {
		t.Errorf("40 random days gave only %d days", len(days))
	}

	if len(fs.puzzles) != 0 {
		t.Errorf("POST /random stored %d puzzles", len(fs.puzzles))
	}
}

// TestStoredRandomPuzzles checks that the random puzzles stored before
// Random went to a random day still open.
func TestStoredRandomPuzzles(t *testing.T) {
	ts, fs := newTestServer(t)
	get(t, ts, "/d/2018-11-15")

	id := puzzle.NewID()
	if err := fs.CreateRandom(
		context.Background(),
		id,
		"v1",
		fs.puzzles["2018-11-15"].Content,
	); err != nil {
		t.Fatal(err)
	}

	code, body := get(t, ts, "/p/"+id)
	if code != http.StatusOK || !strings.Contains(body, "Random puzzle") {
		t.Errorf("GET /p/%s = %d", id, code)
	}

	if resp := head(t, ts, "/og/p/"+id+".png"); resp.StatusCode != http.StatusOK {
		t.Errorf("GET /og/p/%s.png = %d", id, resp.StatusCode)
	}
}

// post sends the Datastar signals to /guess and returns the SSE body.
func post(t *testing.T, ts *httptest.Server, sig map[string]any) (int, string) {
	t.Helper()

	b, _ := json.Marshal(sig)

	resp, err := ts.Client().Post(ts.URL+"/guess", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = resp.Body.Close() }()

	out, _ := io.ReadAll(resp.Body)

	return resp.StatusCode, string(out)
}

func TestGuessPlaysAGame(t *testing.T) {
	ts, fs := newTestServer(t)
	get(t, ts, "/d/2018-11-15")
	p := fs.puzzles["2018-11-15"]

	var guesses [][]int

	g0, g1 := p.Groups[0].Cards, p.Groups[1].Cards
	oneAway := []int{g0[0], g0[1], g0[2], g1[0]}

	_, body := post(t, ts, map[string]any{"puzzle": p.ID, "guesses": guesses, "pick": oneAway})
	if !strings.Contains(body, "One away") {
		t.Fatalf("no one away: %s", body)
	}

	if strings.Contains(body, p.Groups[0].Label) {
		t.Error("a wrong guess shows a group label")
	}

	guesses = append(guesses, oneAway)

	for gi, g := range p.Groups {
		code, body := post(
			t,
			ts,
			map[string]any{"puzzle": p.ID, "guesses": guesses, "pick": g.Cards[:]},
		)
		// templ escapes a quote in a label, such as `Starts With "S"`.
		if code != http.StatusOK || !strings.Contains(body, html.EscapeString(g.Label)) {
			t.Fatalf("group %d: %d %s", gi, code, body)
		}

		guesses = append(guesses, g.Cards[:])
	}

	if fs.records != 1 {
		t.Fatalf("records = %d, want 1", fs.records)
	}

	// A reload sends the finished game again. It must not count twice.
	_, body = post(t, ts, map[string]any{"puzzle": p.ID, "guesses": guesses, "pick": []int{}})
	if !strings.Contains(body, "Solved!") || !strings.Contains(body, `"status":"won"`) {
		t.Errorf("restore: %s", body)
	}

	if fs.records != 1 {
		t.Errorf("records = %d after a restore, want 1", fs.records)
	}

	if st := fs.stats[p.ID]; st.Plays != 1 || st.Mistakes != 1 {
		t.Errorf("stats = %+v", st)
	}
}

func TestGuessRejectsBadInput(t *testing.T) {
	ts, _ := newTestServer(t)
	get(t, ts, "/d/2018-11-15")

	tooMany := make([][]int, game.MaxGuesses+1)

	for _, sig := range []map[string]any{
		{"puzzle": "nonsense"},
		{"puzzle": "2018-11-15", "guesses": tooMany},
	} {
		if code, _ := post(t, ts, sig); code != http.StatusBadRequest {
			t.Errorf("POST /guess %v = %d", sig, code)
		}
	}

	if code, _ := post(t, ts, map[string]any{"puzzle": "zzzzzzzz"}); code != http.StatusNotFound {
		t.Errorf("unknown puzzle = %d", code)
	}
}

func TestNoData(t *testing.T) {
	s := New(
		Options{
			Store:   newFakeStore(),
			Catalog: emptySource{},
			Now:     func() time.Time { return now },
		},
	)
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)

	if code, _ := get(t, ts, "/"); code != http.StatusServiceUnavailable {
		t.Errorf("GET / without card data = %d", code)
	}
}

func TestWebAppOriginAssociation(t *testing.T) {
	ts, _ := newTestServer(t)

	resp, err := ts.Client().Get(ts.URL + "/.well-known/web-app-origin-association")
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}

	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "json") {
		t.Errorf("Content-Type = %q, want JSON", ct)
	}

	if c := resp.Header.Get("Set-Cookie"); c != "" {
		t.Errorf("Set-Cookie = %q, want none", c)
	}

	var got map[string]struct {
		Scope string `json:"scope"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}

	if len(got) != 1 || got["https://keyforge.cards/"].Scope != "/" {
		t.Errorf("association = %v, want https://keyforge.cards/ with scope /", got)
	}
}

func TestNoManifest(t *testing.T) {
	ts, _ := newTestServer(t)

	if code, _ := get(t, ts, "/manifest.webmanifest"); code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", code)
	}
}

type emptySource struct{}

func (emptySource) Current() *catalog.Snapshot { return nil }

// TestNoMistakeLimit makes 4 mistakes, repeats a one away guess, then finds
// every group. Only the win counts in the totals.
func TestNoMistakeLimit(t *testing.T) {
	ts, fs := newTestServer(t)
	get(t, ts, "/d/2018-11-15")
	p := fs.puzzles["2018-11-15"]

	// 4 wrong guesses: card i of each group.
	var guesses [][]int

	for i := range 4 {
		var g []int
		for _, gr := range p.Groups {
			g = append(g, gr.Cards[i])
		}

		guesses = append(guesses, g)
	}

	g0, g1 := p.Groups[0].Cards, p.Groups[1].Cards
	oneAway := []int{g0[0], g0[1], g0[2], g1[0]}
	guesses = append(guesses, oneAway)

	_, body := post(t, ts, map[string]any{"puzzle": p.ID, "guesses": guesses, "pick": oneAway})
	if !strings.Contains(body, "Already guessed: one away…") ||
		strings.Contains(body, "data-over") ||
		!strings.Contains(body, `"status":"playing"`) {
		t.Fatalf("a repeated one away after 5 mistakes: %s", body)
	}

	for _, gone := range []string{"Continue?", "Show answers", "Out of mistakes", "Next time!"} {
		if strings.Contains(body, gone) {
			t.Errorf("the game shows %q", gone)
		}
	}

	if fs.records != 0 {
		t.Fatalf("mistakes recorded %d plays", fs.records)
	}

	for gi, g := range p.Groups {
		_, body = post(
			t,
			ts,
			map[string]any{"puzzle": p.ID, "guesses": guesses, "pick": g.Cards[:]},
		)
		guesses = append(guesses, g.Cards[:])

		if gi < 3 && strings.Contains(body, "data-over") {
			t.Fatalf("group %d: the board ended early: %s", gi, body)
		}
	}

	if !strings.Contains(body, "data-over") || !strings.Contains(body, "Solved!") ||
		!strings.Contains(body, "<dd>5.0</dd>") {
		t.Errorf("the win after 5 mistakes: %s", body)
	}

	if st := fs.stats[p.ID]; fs.records != 1 || st.Plays != 1 || st.Mistakes != 5 {
		t.Errorf("records %d, stats %+v", fs.records, st)
	}
}
