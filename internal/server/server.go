// Package server holds the HTTP routes of keyforge-chains.
package server

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/dmikalova/mklv-ui/robots"
	"github.com/dmikalova/mklv-ui/sitemap"
	"github.com/dmikalova/project-standards/web/compress"
	"github.com/starfederation/datastar-go/datastar"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/game"
	"github.com/dmikalova/keyforge-chains/internal/og"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/store"
	"github.com/dmikalova/keyforge-chains/internal/web"
)

// Store is the part of store.Store the server uses.
type Store interface {
	Puzzle(ctx context.Context, id string) (puzzle.Puzzle, error)
	ClaimDay(
		ctx context.Context,
		day time.Time,
		dataset string,
		c puzzle.Content,
	) (puzzle.Puzzle, error)
	Record(ctx context.Context, id string, p store.Play) (store.Stats, error)
	Stats(ctx context.Context, id string) (store.Stats, error)
}

// Options configure a Server.
type Options struct {
	Store   Store
	Catalog catalog.Source
	// Feedback is the POST handler of the feedback form. Nil turns the form
	// off.
	Feedback http.Handler
	// OG renders the link-preview images. Nil gets one that fetches the
	// card images from the public bucket.
	OG     *og.Renderer
	Logger *slog.Logger
	// Now is the clock. Nil means time.Now.
	Now func() time.Time
}

const (
	queryTimeout = 10 * time.Second
	// maxCached bounds the puzzle cache. A stored puzzle never changes, so
	// the cache never goes stale.
	maxCached = 4000
)

// Server serves the puzzle pages.
type Server struct {
	store    Store
	catalog  catalog.Source
	feedback http.Handler
	og       *og.Renderer
	log      *slog.Logger
	now      func() time.Time

	mu      sync.RWMutex
	puzzles map[string]*puzzle.Puzzle
	// claim serializes the generation of a day's puzzle in this instance.
	claim sync.Mutex
}

// New returns a Server.
func New(o Options) *Server {
	s := &Server{
		store:    o.Store,
		catalog:  o.Catalog,
		feedback: o.Feedback,
		og:       o.OG,
		log:      o.Logger,
		now:      o.Now,
		puzzles:  map[string]*puzzle.Puzzle{},
	}

	if s.now == nil {
		s.now = time.Now
	}

	if s.log == nil {
		s.log = slog.Default()
	}

	if s.og == nil {
		// New fails only if the embedded Go fonts do not parse.
		r, err := og.New(nil, ogCacheSize)
		if err != nil {
			panic(err)
		}

		s.og = r
	}

	return s
}

// Handler returns the routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", s.today)
	mux.HandleFunc("GET /d/{day}", s.day)
	mux.HandleFunc("GET /p/{id}", s.randomPuzzle)
	mux.HandleFunc("POST /random", s.randomDay)
	mux.HandleFunc("POST /guess", s.guess)
	mux.HandleFunc("GET /calendar", s.calendar)
	mux.HandleFunc("GET /og/d/{file}", s.ogDay)
	mux.HandleFunc("GET /og/p/{file}", s.ogRandom)
	mux.HandleFunc("GET /favicon.svg", favicon)
	mux.Handle("GET /robots.txt", robots.Handler(robots.Sitemap(web.SiteURL+sitemap.Path)))

	// The sitemap lists only the home page. No page has a real date of
	// change, so the sitemap has no lastmod.
	site := sitemap.Handler(sitemap.Static(sitemap.URL{Loc: web.SiteURL + "/"}))
	mux.Handle("GET "+sitemap.Path, site)
	mux.Handle("GET "+sitemap.PartPattern, site)
	mux.Handle("GET /static/", web.StaticHandler())
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok")
	})

	if s.feedback != nil {
		mux.Handle("POST /api/feedback", s.feedback)
	}

	return limit(compress.Wrap(securityHeaders(mux), compress.Default))
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) today(w http.ResponseWriter, r *http.Request) {
	s.serveDay(w, r, s.localToday(r))
}

func (s *Server) day(w http.ResponseWriter, r *http.Request) {
	d, ok := puzzle.ParseDay(r.PathValue("day"))
	if !ok || !s.playable(d) {
		http.NotFound(w, r)

		return
	}

	s.serveDay(w, r, d)
}

func (s *Server) serveDay(w http.ResponseWriter, r *http.Request, d time.Time) {
	p, err := s.dayPuzzle(r.Context(), d)
	if err != nil {
		s.fail(w, "load a day's puzzle", err, "day", d.Format(puzzle.DateLayout))

		return
	}

	today := s.localToday(r)
	nav := web.DayNav{Day: d, Today: today}

	// Today's page changes at the end of the day, and the day depends on the
	// tz cookie, so no page is cached.
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Vary", "Cookie")
	s.render(w, r, web.PuzzlePage(s.pageView(p, nav, web.CalendarFor(d, today), r)))
}

func (s *Server) pageView(
	p *puzzle.Puzzle,
	nav web.DayNav,
	cal web.CalendarView,
	r *http.Request,
) web.PageView {
	v := web.NewPageView(p, nav, cal, baseURL(r), s.feedback != nil)
	v.Canonical = web.Canonical(r.URL.Path)

	return v
}

// dayPuzzle returns the puzzle of day d. The first request for a day makes a
// puzzle and stores it; every later request reads the stored one.
func (s *Server) dayPuzzle(ctx context.Context, d time.Time) (*puzzle.Puzzle, error) {
	id := d.Format(puzzle.DateLayout)
	if p := s.cached(id); p != nil {
		return p, nil
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	p, err := s.store.Puzzle(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		s.claim.Lock()
		defer s.claim.Unlock()

		var (
			c       puzzle.Content
			dataset string
		)

		c, dataset, err = s.generate(s.recentDays(ctx, d))
		if err != nil {
			return nil, err
		}

		p, err = s.store.ClaimDay(ctx, d, dataset, c)
	}

	if err != nil {
		return nil, err
	}

	return s.remember(p), nil
}

// errNoData means the card data is not loaded yet.
var errNoData = errors.New("the card data is not loaded yet")

// generate makes a new puzzle from the current card data.
// A random puzzle has no recent days, so it skips the cooldown.
func (s *Server) generate(recent []puzzle.Content) (puzzle.Content, string, error) {
	snap := s.catalog.Current()
	if snap == nil {
		return puzzle.Content{}, "", errNoData
	}

	opts := snap.Generator.Cooldown(recent)

	var (
		c   puzzle.Content
		rep puzzle.Report
		err error
	)

	// A search can find no candidate when every family mix that it draws is
	// hard. A new seed draws other mixes, so the server tries again before it
	// gives up.
	for try := range generateTries {
		c, rep, err = snap.Generator.GenerateWith(newRNG(), opts)
		if err == nil {
			break
		}

		s.log.Warn("no puzzle in one search", "try", try+1, "error", err)
	}

	if err != nil {
		return c, "", err
	}

	s.log.Info("generated a puzzle",
		"attempts", rep.Attempts, "candidates", rep.Candidates, "score", rep.Score,
		"recent", len(recent), "cooldownIgnored", rep.CooldownIgnored)

	return c, snap.Catalog.Version, nil
}

func (s *Server) cached(id string) *puzzle.Puzzle {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.puzzles[id]
}

func (s *Server) remember(p puzzle.Puzzle) *puzzle.Puzzle {
	s.mu.Lock()
	defer s.mu.Unlock()

	if len(s.puzzles) >= maxCached {
		clear(s.puzzles)
	}

	s.puzzles[p.ID] = &p

	return &p
}

// loadPuzzle returns a stored puzzle by ID, or store.ErrNotFound.
func (s *Server) loadPuzzle(ctx context.Context, id string) (*puzzle.Puzzle, error) {
	if p := s.cached(id); p != nil {
		return p, nil
	}

	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	p, err := s.store.Puzzle(ctx, id)
	if err != nil {
		return nil, err
	}

	return s.remember(p), nil
}

func (s *Server) randomPuzzle(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !puzzle.ValidRandomID(id) {
		http.NotFound(w, r)

		return
	}

	p, err := s.loadPuzzle(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		s.fail(w, "load a random puzzle", err, "id", id)

		return
	}

	today := s.localToday(r)
	nav := web.DayNav{Today: today}
	w.Header().Set("Vary", "Cookie")
	s.render(w, r, web.PuzzlePage(s.pageView(p, nav, web.CalendarFor(time.Time{}, today), r)))
}

// randomDay redirects to the puzzle of a random day, from puzzle #1 to the
// player's today, each day as likely. It makes no puzzle itself: the day page makes an
// unseen day's puzzle on its first view, as for any day.
func (s *Server) randomDay(w http.ResponseWriter, r *http.Request) {
	days := puzzle.Number(s.localToday(r))
	d := puzzle.Epoch.AddDate(0, 0, rand.IntN(days))

	http.Redirect(w, r, web.DayURL(d.Format(puzzle.DateLayout)), http.StatusSeeOther)
}

// guessSignals are the Datastar signals of the puzzle page.
type guessSignals struct {
	Puzzle  string  `json:"puzzle"`
	Guesses [][]int `json:"guesses"`
	Pick    []int   `json:"pick"`
	Order   []int   `json:"order"`
	// Continued and Revealed are the choices of a player after the loss.
	Continued bool `json:"continued"`
	Revealed  bool `json:"revealed"`
}

// guess replays the player's guesses, applies the new one in pick, and
// patches the game. When the new guess ends the game, it records the play.
func (s *Server) guess(w http.ResponseWriter, r *http.Request) {
	var in guessSignals
	if err := datastar.ReadSignals(r, &in); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)

		return
	}

	if !s.validID(in.Puzzle) || len(in.Guesses) > game.MaxGuesses {
		http.Error(w, "bad request", http.StatusBadRequest)

		return
	}

	p, err := s.loadPuzzle(r.Context(), in.Puzzle)
	if errors.Is(err, store.ErrNotFound) {
		http.Error(w, "no such puzzle", http.StatusNotFound)

		return
	}

	if err != nil {
		s.fail(w, "load a puzzle to guess", err, "id", in.Puzzle)

		return
	}

	st := game.Replay(&p.Content, in.Guesses, in.Continued, in.Revealed)
	st.Last = game.None
	wasFinished := st.Finished()

	if len(in.Pick) > 0 {
		st.Apply(&p.Content, in.Pick)
	}

	// The totals count a game one time, when the guess that wins or loses it
	// comes. The guesses after a loss do not count. The page shows the totals
	// only when the board is fully shown.
	var stats *store.Stats

	if !wasFinished && st.Finished() {
		stats = s.totals(r.Context(), p, &st, true)
	} else if st.Over() {
		stats = s.totals(r.Context(), p, &st, false)
	}

	if !st.Over() {
		stats = nil
	}

	var cards [puzzle.Size]web.CardView
	for i, c := range &p.Cards {
		cards[i] = web.NewCardView(i, c)
	}

	sse := datastar.NewSSE(w, r)
	s.patch(sse, web.Game(web.NewGameView(p, &cards, &st, in.Order, stats)))

	signals := map[string]any{"guesses": st.Guesses, "status": status(&st)}
	if st.Guesses == nil {
		signals["guesses"] = []game.Guess{}
	}

	if st.Last == game.Correct || st.Last == game.Invalid || st.Over() || st.Waiting() {
		signals["pick"] = []int{}
	}

	if err := sse.MarshalAndPatchSignals(signals); err != nil {
		s.log.Warn("patch the signals", "error", err)
	}
}

// totals records the play when the game just ended, and returns the totals.
// A failure is logged, and the page shows no totals.
func (s *Server) totals(
	ctx context.Context,
	p *puzzle.Puzzle,
	st *game.State,
	record bool,
) *store.Stats {
	ctx, cancel := context.WithTimeout(ctx, queryTimeout)
	defer cancel()

	var (
		t   store.Stats
		err error
	)

	if record {
		t, err = s.store.Record(
			ctx,
			p.ID,
			store.Play{Won: st.Won(), Mistakes: st.Mistakes, Solved: st.Solved},
		)
	} else {
		t, err = s.store.Stats(ctx, p.ID)
	}

	if err != nil {
		s.log.Error("read the totals", "error", err, "id", p.ID)

		return nil
	}

	return &t
}

func status(st *game.State) string {
	switch {
	case st.Won():
		return "won"
	case st.Lost():
		return "lost"
	case len(st.Guesses) > 0:
		return "playing"
	default:
		return ""
	}
}

// validID reports whether id is a day or a random puzzle ID.
func (s *Server) validID(id string) bool {
	if d, ok := puzzle.ParseDay(id); ok {
		// A day that has not started anywhere stays hidden.
		return s.playable(d)
	}

	return puzzle.ValidRandomID(id)
}

// calendar answers the day picker's month buttons with that month.
func (s *Server) calendar(w http.ResponseWriter, r *http.Request) {
	today := s.localToday(r)
	w.Header().Set("Vary", "Cookie")

	selected, _ := puzzle.ParseDay(r.URL.Query().Get("day"))
	cal := web.CalendarFor(selected, today)

	if year, month, ok := web.ParseMonth(r.URL.Query().Get("month")); ok {
		cal = web.NewCalendar(year, month, selected, today)
	}

	s.patch(datastar.NewSSE(w, r), web.Calendar(cal))
}

func (s *Server) patch(sse *datastar.ServerSentEventGenerator, c templ.Component) {
	if err := sse.PatchElementTempl(c); err != nil {
		s.log.Warn("patch an element", "error", err)
	}
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := c.Render(r.Context(), w); err != nil {
		s.log.Error("render a page", "error", err, "path", r.URL.Path)
	}
}

func (s *Server) fail(w http.ResponseWriter, what string, err error, attrs ...any) {
	s.log.Error(what, append([]any{"error", err}, attrs...)...)

	if errors.Is(err, errNoData) {
		http.Error(
			w,
			"The card data is loading. Try again in a moment.",
			http.StatusServiceUnavailable,
		)

		return
	}

	http.Error(w, "Something went wrong. Try again in a moment.", http.StatusInternalServerError)
}

// baseURL is the scheme and host the client used. Cloud Run ends TLS in
// front of the service and says so in X-Forwarded-Proto.
func baseURL(r *http.Request) string {
	scheme := "https"
	if p := r.Header.Get("X-Forwarded-Proto"); p != "" {
		scheme = p
	} else if r.TLS == nil && isLocal(r.Host) {
		scheme = "http"
	}

	return scheme + "://" + r.Host
}

func isLocal(host string) bool {
	return strings.HasPrefix(host, "localhost") || strings.HasPrefix(host, "127.0.0.1") ||
		strings.HasPrefix(host, "[::1]")
}

// newRNG returns a generator seeded from crypto/rand, so puzzles cannot be
// predicted.
func newRNG() *rand.Rand {
	var seed [16]byte

	_, _ = cryptorand.Read(seed[:]) // crypto/rand.Read never fails.

	return rand.New(
		rand.NewPCG(binary.LittleEndian.Uint64(seed[:8]), binary.LittleEndian.Uint64(seed[8:])),
	)
}

// favicon serves the key logo that every keyforge.cards site shares.
func favicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFileFS(w, r, web.Static, "img/favicon.svg")
}

// generateTries is how many searches the server runs for one puzzle.
const generateTries = 3

// cooldownDays is how many days before a day the cooldown looks at.
const cooldownDays = 7

// recentDays returns the stored puzzles of the days before d, for the
// cooldown. A day with no stored puzzle is left out; it is not made.
func (s *Server) recentDays(ctx context.Context, d time.Time) []puzzle.Content {
	var out []puzzle.Content

	for i := 1; i <= cooldownDays; i++ {
		day := d.AddDate(0, 0, -i)
		if day.Before(puzzle.Epoch) {
			break
		}

		p, err := s.loadPuzzle(ctx, day.Format(puzzle.DateLayout))
		if err != nil {
			if !errors.Is(err, store.ErrNotFound) {
				s.log.Warn("read a recent day for the cooldown", "error", err)
			}

			continue
		}

		out = append(out, p.Content)
	}

	return out
}
