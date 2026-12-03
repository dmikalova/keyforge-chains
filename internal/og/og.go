// Package og renders the link-preview image of a puzzle: 3 cards of its
// board, fanned, with the puzzle name and day.
//
// The cards come from the board, but the pick does not look at the groups,
// and the image never shows a label, so the image gives nothing away. The
// pick depends only on the puzzle ID, so one URL always gives the same image.
package og

import (
	"bytes"
	"container/list"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"math"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/f64"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/webp"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// The image size that link previews expect.
const (
	Width  = 1200
	Height = 630
)

// Cards is how many cards the image shows.
const Cards = 3

// Quality is the JPEG quality of the image. At 82 an image with cards is
// about 100 to 110 KB. The PNG was about 500 KB.
const Quality = 82

// The limits of a card image fetch.
const (
	fetchTimeout = 10 * time.Second
	maxImage     = 8 << 20
)

// The colors of the default keyforge.cards theme (theme.css, "default").
var (
	surfaceTop    = color.RGBA{0x26, 0x1b, 0x2d, 0xff} // --surface-container
	surfaceBottom = color.RGBA{0x14, 0x0a, 0x1a, 0xff} // --surface-container-lowest
	primary       = color.RGBA{0xff, 0xc8, 0x80, 0xff} // --primary
	onSurface     = color.RGBA{0xef, 0xdc, 0xf5, 0xff} // --on-surface
	muted         = color.RGBA{0xd5, 0xbf, 0xde, 0xff} // --on-surface-variant
)

// tierColors are the 4 Connections colors, as a strip under the title.
var tierColors = []color.RGBA{
	{0xf9, 0xdf, 0x6d, 0xff},
	{0xa0, 0xc3, 0x5a, 0xff},
	{0xb0, 0xc4, 0xef, 0xff},
	{0xba, 0x81, 0xc5, 0xff},
}

// Fetcher returns the bytes of an image URL.
type Fetcher func(ctx context.Context, url string) ([]byte, error)

// Renderer renders and caches preview images.
type Renderer struct {
	fetch Fetcher

	titleFace, numberFace, dayFace font.Face

	mu    sync.Mutex
	cache *lru
}

// New returns a Renderer that keeps up to size images. A nil fetch gets the
// images over HTTP from the public bucket.
func New(fetch Fetcher, size int) (*Renderer, error) {
	if fetch == nil {
		fetch = HTTPFetcher(&http.Client{Timeout: fetchTimeout})
	}

	bold, err := opentype.Parse(gobold.TTF)
	if err != nil {
		return nil, err
	}

	regular, err := opentype.Parse(goregular.TTF)
	if err != nil {
		return nil, err
	}

	r := &Renderer{fetch: fetch, cache: newLRU(size)}

	if r.titleFace, err = newFace(bold, 64); err != nil {
		return nil, err
	}

	if r.numberFace, err = newFace(bold, 88); err != nil {
		return nil, err
	}

	if r.dayFace, err = newFace(regular, 40); err != nil {
		return nil, err
	}

	return r, nil
}

func newFace(f *opentype.Font, size float64) (font.Face, error) {
	return opentype.NewFace(
		f,
		&opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull},
	)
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

	img, err := webp.Decode(bytes.NewReader(b))
	if err != nil {
		img, _, err = image.Decode(bytes.NewReader(b))
	}

	return img, err
}

// render draws the image. A nil card leaves out all the cards.
func (r *Renderer) render(p *puzzle.Puzzle, cards []image.Image) ([]byte, error) {
	dst := image.NewRGBA(image.Rect(0, 0, Width, Height))

	for y := range Height {
		t := float64(y) / float64(Height-1)
		c := mix(surfaceTop, surfaceBottom, t)
		draw.Draw(dst, image.Rect(0, y, Width, y+1), image.NewUniform(c), image.Point{}, draw.Src)
	}

	withCards := len(cards) == Cards && cards[0] != nil && cards[1] != nil && cards[2] != nil

	textX := 70
	if !withCards {
		textX = 120
	}

	r.text(dst, r.titleFace, "KeyForge", textX, 170, primary)
	r.text(dst, r.titleFace, "Chains", textX, 245, primary)

	for i, c := range tierColors {
		x := textX + i*62
		draw.Draw(dst, image.Rect(x, 285, x+52, 297), image.NewUniform(c), image.Point{}, draw.Src)
	}

	if p.Daily() {
		r.text(dst, r.numberFace, fmt.Sprintf("#%d", p.Number()), textX, 410, onSurface)
		r.text(dst, r.dayFace, p.Day.Format("Jan 2, 2006"), textX, 470, muted)
	} else {
		r.text(dst, r.dayFace, "Random puzzle", textX, 400, onSurface)
	}

	r.text(dst, r.dayFace, "chains.keyforge.cards", textX, 570, muted)

	if withCards {
		drawFan(dst, cards)
	}

	var buf bytes.Buffer

	// A JPEG of the card art is about a quarter of the size of a PNG, and
	// every link preview reads it.
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: Quality}); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// drawFan draws the cards fanned out on the right half, the middle card on
// top.
func drawFan(dst *image.RGBA, cards []image.Image) {
	const (
		cardH  = 430.0
		cx     = 845.0
		cy     = 330.0
		spread = 160.0
	)

	angles := []float64{-12, 12, 0}
	offsets := []float64{-spread, spread, 0}
	lifts := []float64{16, 16, 0}

	// Draw the outer cards first, so the middle card is on top.
	for _, i := range []int{0, 1, 2} {
		src := cards[[]int{0, 2, 1}[i]]
		b := src.Bounds()
		scale := cardH / float64(b.Dy())
		w := float64(b.Dx()) * scale

		shadow(dst, cx+offsets[i]+8, cy+lifts[i]+12, w, cardH, angles[i])

		aff := transform(b, scale, angles[i], cx+offsets[i], cy+lifts[i])
		draw.BiLinear.Transform(dst, aff, src, b, draw.Over, nil)
	}
}

// transform maps the source rectangle, scaled and turned by deg degrees,
// onto the center (x, y).
func transform(b image.Rectangle, scale, deg, x, y float64) f64.Aff3 {
	rad := deg * math.Pi / 180
	sin, cos := math.Sin(rad), math.Cos(rad)
	hw := float64(b.Dx()) / 2
	hh := float64(b.Dy()) / 2

	// dst = T(x,y) · R · S · T(-center).
	a, bb := scale*cos, -scale*sin
	c, d := scale*sin, scale*cos
	tx := x - (a*(hw+float64(b.Min.X)) + bb*(hh+float64(b.Min.Y)))
	ty := y - (c*(hw+float64(b.Min.X)) + d*(hh+float64(b.Min.Y)))

	return f64.Aff3{a, bb, tx, c, d, ty}
}

// shadow draws a soft dark card shape under a card.
func shadow(dst *image.RGBA, x, y, w, h, deg float64) {
	shape := image.NewUniform(color.RGBA{0, 0, 0, 90})
	r := image.Rect(0, 0, int(w), int(h))
	aff := transform(r, 1, deg, x, y)
	draw.NearestNeighbor.Transform(dst, aff, shape, r, draw.Over, nil)
}

func (r *Renderer) text(dst *image.RGBA, face font.Face, s string, x, y int, c color.Color) {
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: face, Dot: fixed.P(x, y)}
	d.DrawString(s)
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }

	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xff}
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
