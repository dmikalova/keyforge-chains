package og

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// cardPNG is a plain card-sized image.
func cardPNG(t *testing.T) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, 300, 420))
	for y := range 420 {
		for x := range 300 {
			img.Set(x, y, color.RGBA{200, uint8(x), uint8(y), 255})
		}
	}

	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}

	return b.Bytes()
}

func testPuzzle(id string) *puzzle.Puzzle {
	p := &puzzle.Puzzle{ID: id}
	if d, ok := puzzle.ParseDay(id); ok {
		p.Day = d
	}

	for i := range p.Cards {
		p.Cards[i] = puzzle.Card{Title: "Card", Image: "set/card.webp"}
	}

	return p
}

func TestPick(t *testing.T) {
	a := Pick("2018-11-15")
	if a != Pick("2018-11-15") {
		t.Fatal("Pick is not the same for one ID")
	}

	seen := map[int]bool{}

	for _, p := range a {
		if p < 0 || p >= puzzle.Size || seen[p] {
			t.Fatalf("Pick = %v", a)
		}

		seen[p] = true
	}

	differ := 0

	for _, id := range []string{"2018-11-16", "2018-11-17", "abcdefgh", "zzzzzzzz"} {
		if Pick(id) != a {
			differ++
		}
	}

	if differ < 3 {
		t.Errorf("Pick gives the same cards for most IDs")
	}
}

func TestImageRendersAndCaches(t *testing.T) {
	var calls atomic.Int32

	img := cardPNG(t)
	r, err := New(func(context.Context, string) ([]byte, error) {
		calls.Add(1)

		return img, nil
	}, 2)
	if err != nil {
		t.Fatal(err)
	}

	for _, id := range []string{"2018-11-15", "abcdefgh"} {
		b, ok, err := r.Image(context.Background(), testPuzzle(id))
		if err != nil || !ok {
			t.Fatalf("%s: ok %v, err %v", id, ok, err)
		}

		cfg, err := jpeg.DecodeConfig(bytes.NewReader(b))
		if err != nil || cfg.Width != Width || cfg.Height != Height {
			t.Fatalf("%s: %dx%d, %v", id, cfg.Width, cfg.Height, err)
		}
	}

	if calls.Load() != 2*Cards {
		t.Fatalf("fetches = %d", calls.Load())
	}

	if _, _, err := r.Image(context.Background(), testPuzzle("2018-11-15")); err != nil {
		t.Fatal(err)
	}

	if calls.Load() != 2*Cards {
		t.Errorf("a cached image fetched again: %d", calls.Load())
	}

	// A third puzzle pushes the oldest out of a cache of 2.
	_, _, _ = r.Image(context.Background(), testPuzzle("zzzzzzzz"))
	_, _, _ = r.Image(context.Background(), testPuzzle("2018-11-15"))

	if calls.Load() != 3*Cards {
		t.Errorf("fetches = %d, want the least recently used dropped", calls.Load())
	}
}

func TestImageFallsBackToText(t *testing.T) {
	var calls atomic.Int32

	r, err := New(func(context.Context, string) ([]byte, error) {
		calls.Add(1)

		return nil, errors.New("down")
	}, 4)
	if err != nil {
		t.Fatal(err)
	}

	b, ok, err := r.Image(context.Background(), testPuzzle("2018-11-15"))
	if err != nil || ok {
		t.Fatalf("ok %v, err %v", ok, err)
	}

	if _, err := jpeg.Decode(bytes.NewReader(b)); err != nil {
		t.Fatalf("the text image is not a JPEG: %v", err)
	}

	_, _, _ = r.Image(context.Background(), testPuzzle("2018-11-15"))

	if calls.Load() != 2*Cards {
		t.Errorf("a text image was cached: fetches = %d", calls.Load())
	}
}

// TestRenderLive renders a puzzle with the real card images and writes it
// to CHAINS_OG_OUT. It logs the cold render time.
func TestRenderLive(t *testing.T) {
	out := os.Getenv("CHAINS_OG_OUT")
	if out == "" {
		t.Skip("CHAINS_OG_OUT is not set")
	}

	r, err := New(nil, 4)
	if err != nil {
		t.Fatal(err)
	}

	p := testPuzzle("2026-11-30")
	images := []string{"aemberskies/008.webp", "callofthearchons/001.webp", "massmutation/100.webp"}

	for i, pos := range Pick(p.ID) {
		p.Cards[pos].Image = images[i]
	}

	start := time.Now()

	b, ok, err := r.Image(context.Background(), p)
	if err != nil || !ok {
		t.Fatalf("ok %v, err %v", ok, err)
	}

	t.Logf("cold render %v, %d bytes", time.Since(start), len(b))

	if err := os.WriteFile(out, b, 0o600); err != nil {
		t.Fatal(err)
	}
}
