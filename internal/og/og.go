// Package og renders the link-preview image of a puzzle: 3 cards of its
// board, fanned, with the name, the number and the day. The look is the
// Chains preview of keyforge-ui, drawn by the mklv-ui preview package.
//
// The cards come from the board, but the pick does not look at the groups,
// and the image never shows a label, so the image gives nothing away. The
// pick depends only on the puzzle ID, so one URL always gives the same image.
package og

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"io"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	kfui "github.com/dmikalova/keyforge-ui"
	kfpreview "github.com/dmikalova/keyforge-ui/preview"
	"github.com/dmikalova/mklv-ui/preview"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// The image size that link previews expect.
var (
	Width  = preview.OG.W
	Height = preview.OG.H
)

// Cards is how many cards the image shows.
const Cards = 3

// Limit is the largest JPEG, in bytes. An image with cards is about 100 KB.
const Limit = 150 << 10

// The limits of a card image fetch.
const (
	fetchTimeout = 10 * time.Second
	maxImage     = 8 << 20
)

// Fetcher returns the bytes of an image URL.
type Fetcher func(ctx context.Context, url string) ([]byte, error)

// Renderer renders and caches preview images.
type Renderer struct {
	fetch Fetcher
	// base is the Chains spec of keyforge-ui without cards: the fonts, the
	// colors and the group color tiles.
	base preview.Spec

	mu    sync.Mutex
	cache *lru
}

// New returns a Renderer that keeps up to size images. A nil fetch gets the
// images over HTTP from the public bucket.
func New(fetch Fetcher, size int) (*Renderer, error) {
	if fetch == nil {
		fetch = HTTPFetcher(&http.Client{Timeout: fetchTimeout})
	}

	app, ok := kfui.AppByID(kfui.Chains)
	if !ok {
		return nil, errors.New("og: no Chains app in keyforge-ui")
	}

	look := kfpreview.Looks[kfui.Chains]
	look.Cards = nil

	base, err := kfpreview.Spec(context.Background(), app, look, nil)
	if err != nil {
		return nil, err
	}

	return &Renderer{fetch: fetch, base: base, cache: newLRU(size)}, nil
}

// HTTPFetcher returns a Fetcher that uses the client.
func HTTPFetcher(client *http.Client) Fetcher {
	return func(ctx context.Context, url string) ([]byte, error) {
		ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}

		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}

		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("get %s: %s", url, resp.Status)
		}

		return io.ReadAll(io.LimitReader(resp.Body, maxImage))
	}
}

// Pick returns the positions of the cards that the image shows. It depends
// only on the puzzle ID, never on the groups.
func Pick(id string) [Cards]int {
	h := fnv.New64a()
	_, _ = io.WriteString(h, id)
	sum := h.Sum64()

	perm := rand.New(rand.NewPCG(sum, sum^0x5bd1e995)).Perm(puzzle.Size)

	var out [Cards]int

	copy(out[:], perm[:Cards])

	return out
}

// Image returns the JPEG of a puzzle. ok is false when a card image did not
// load: the JPEG then has the text only, and the caller must not cache it
// for long. A text-only image is not kept in the cache.
func (r *Renderer) Image(ctx context.Context, p *puzzle.Puzzle) (jpg []byte, ok bool, err error) {
	if b := r.cached(p.ID); b != nil {
		return b, true, nil
	}

	cards, ok := r.loadCards(ctx, p)

	b, err := r.render(p, cards)
	if err != nil {
		return nil, false, err
	}

	if ok {
		r.mu.Lock()
		r.cache.add(p.ID, b)
		r.mu.Unlock()
	}

	return b, ok, nil
}

func (r *Renderer) cached(id string) []byte {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.cache.get(id)
}

// loadCards fetches and decodes the picked card images at once. ok is false
// if any image failed.
func (r *Renderer) loadCards(ctx context.Context, p *puzzle.Puzzle) ([]image.Image, bool) {
	pick := Pick(p.ID)
	out := make([]image.Image, Cards)
	errs := make([]error, Cards)

	var wg sync.WaitGroup

	for i, pos := range pick {
		wg.Go(func() {
			out[i], errs[i] = r.loadCard(ctx, p.Cards[pos].Image)
		})
	}

	wg.Wait()

	return out, errors.Join(errs...) == nil
}

func (r *Renderer) loadCard(ctx context.Context, path string) (image.Image, error) {
	if path == "" {
		return nil, errors.New("the card has no image")
	}

	b, err := r.fetch(ctx, catalog.ImageURL(path))
	if err != nil {
		return nil, err
	}

	return preview.Decode(b)
}

// render draws the image. A nil card leaves out all the cards, so the image
// never shows missing art.
func (r *Renderer) render(p *puzzle.Puzzle, cards []image.Image) ([]byte, error) {
	s := r.base
	s.Subtitle = "Random puzzle"

	if p.Daily() {
		s.Subtitle = fmt.Sprintf("#%d · %s", p.Number(), p.Day.Format("Jan 2, 2006"))
	}

	s.Cards = cards
	for _, c := range cards {
		if c == nil {
			s.Cards = nil

			break
		}
	}

	img, err := preview.Render(s, preview.OG)
	if err != nil {
		return nil, err
	}

	return preview.JPEG(img, Limit)
}

// lru is a cache of JPEGs by puzzle ID that drops the least recently used.
type lru struct {
	size  int
	order *list.List
	items map[string]*list.Element
}

type entry struct {
	key string
	img []byte
}

func newLRU(size int) *lru {
	return &lru{size: max(size, 1), order: list.New(), items: map[string]*list.Element{}}
}

func (l *lru) get(key string) []byte {
	e, ok := l.items[key]
	if !ok {
		return nil
	}

	l.order.MoveToFront(e)

	en, _ := e.Value.(entry)

	return en.img
}

func (l *lru) add(key string, b []byte) {
	if e, ok := l.items[key]; ok {
		l.order.MoveToFront(e)
		e.Value = entry{key, b}

		return
	}

	l.items[key] = l.order.PushFront(entry{key, b})

	for l.order.Len() > l.size {
		last := l.order.Back()
		l.order.Remove(last)

		en, _ := last.Value.(entry)
		delete(l.items, en.key)
	}
}
