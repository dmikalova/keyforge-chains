package server

import (
	"context"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"

	kfui "github.com/dmikalova/keyforge-ui"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
	"github.com/dmikalova/keyforge-chains/internal/store"
)

const (
	// ogCacheSize is how many preview images the server keeps. One is about
	// 80 KB.
	ogCacheSize = 32
	// ogTimeout bounds one render, card image fetches included.
	ogTimeout = 20 * time.Second
	// cacheImmutable is the header of an image that never changes: a stored
	// puzzle never changes, and a day's image has the day in its path.
	cacheImmutable = "public, max-age=31536000, immutable"
	// cacheShort is the header of a fallback image, so a crawler tries
	// again later.
	cacheShort = "public, max-age=300"
)

// ogFile returns the puzzle ID of an image path: <id>.webp. The old JPEG
// and PNG paths go to the WebP with a 301, so a link preview that a chat app
// keeps still works. ok is false if the function wrote the answer.
func ogFile(w http.ResponseWriter, r *http.Request) (string, bool) {
	file := r.PathValue("file")
	if id, ok := strings.CutSuffix(file, ".webp"); ok {
		return id, true
	}

	for _, old := range []string{".jpg", ".png"} {
		if id, ok := strings.CutSuffix(file, old); ok {
			dir, _ := strings.CutSuffix(r.URL.Path, file)
			http.Redirect(w, r, dir+id+".webp", http.StatusMovedPermanently)

			return "", false
		}
	}

	http.NotFound(w, r)

	return "", false
}

// ogDay serves the preview image of a day: /og/d/YYYY-MM-DD.webp.
func (s *Server) ogDay(w http.ResponseWriter, r *http.Request) {
	id, ok := ogFile(w, r)
	if !ok {
		return
	}

	d, valid := puzzle.ParseDay(id)
	if !valid || !s.playable(d) {
		http.NotFound(w, r)

		return
	}

	p, err := s.dayPuzzle(r.Context(), d)
	if err != nil {
		s.log.Error("load a day's puzzle for its image", "error", err, "day", id)
		s.ogFallback(w, r)

		return
	}

	s.serveOG(w, r, p)
}

// ogRandom serves the preview image of a random puzzle: /og/p/<id>.webp.
func (s *Server) ogRandom(w http.ResponseWriter, r *http.Request) {
	id, ok := ogFile(w, r)
	if !ok {
		return
	}

	if !puzzle.ValidRandomID(id) {
		http.NotFound(w, r)

		return
	}

	p, err := s.loadPuzzle(r.Context(), id)
	if err != nil {
		if err == store.ErrNotFound {
			http.NotFound(w, r)

			return
		}

		s.log.Error("load a random puzzle for its image", "error", err, "id", id)
		s.ogFallback(w, r)

		return
	}

	s.serveOG(w, r, p)
}

func (s *Server) serveOG(w http.ResponseWriter, r *http.Request, p *puzzle.Puzzle) {
	ctx, cancel := context.WithTimeout(r.Context(), ogTimeout)
	defer cancel()

	start := time.Now()

	b, ok, err := s.og.Image(ctx, p)
	if err != nil {
		s.log.Error("render a preview image", "error", err, "id", p.ID)
		s.ogFallback(w, r)

		return
	}

	if took := time.Since(start); took > 50*time.Millisecond {
		s.log.Info("rendered a preview image", "id", p.ID, "ms", took.Milliseconds(), "cards", ok)
	}

	w.Header().Set("Content-Type", "image/webp")

	if ok {
		w.Header().Set("Cache-Control", cacheImmutable)
	} else {
		w.Header().Set("Cache-Control", cacheShort)
	}

	_, _ = w.Write(b)
}

// ogFallback serves the Chains preview image of keyforge-ui. A preview never
// answers 500.
func (s *Server) ogFallback(w http.ResponseWriter, _ *http.Request) {
	b, err := fs.ReadFile(kfui.Previews(), "previews/"+kfui.Chains+".webp")
	if err != nil {
		http.Error(w, "no image", http.StatusServiceUnavailable)

		return
	}

	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", cacheShort)
	_, _ = w.Write(b)
}

// tileMaxAge returns the Cache-Control value of the live tile. The tile
// changes only with the board of the day, so it stays cached until the next
// UTC midnight. The minimum keeps a request at midnight from caching nothing.
func tileMaxAge(now time.Time) string {
	now = now.UTC()
	next := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
	secs := max(int(next.Sub(now)/time.Second), minTileMaxAge)

	return "public, max-age=" + strconv.Itoa(secs)
}

const minTileMaxAge = 60

// tile serves the live tile of the landing page: the board of today,
// kfui.LiveTilePath, and its mask, kfui.LiveMaskPath, both WebP. The landing page is on another
// host and uses the mask in CSS, so the answer allows any origin.
func (s *Server) tile(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), ogTimeout)
	defer cancel()

	var img, mask []byte

	now := s.now()
	day, _ := puzzle.ParseDay(now.UTC().Format(puzzle.DateLayout))

	p, err := s.dayPuzzle(ctx, day)
	if err == nil {
		img, mask, err = s.og.Tile(ctx, p)
	}

	if err != nil {
		s.log.Warn("draw the live tile", "error", err)
		http.Error(w, "no tile", http.StatusServiceUnavailable)

		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", tileMaxAge(now))

	w.Header().Set("Content-Type", "image/webp")

	if kfui.IsLiveMask(r.URL.Path) {
		_, _ = w.Write(mask)

		return
	}

	_, _ = w.Write(img)
}
