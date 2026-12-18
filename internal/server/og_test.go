package server

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/gen2brain/webp"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/fixture"
	"github.com/dmikalova/keyforge-chains/internal/og"
)

// testOG returns a renderer whose card images are plain PNGs, or fail with
// err.
func testOG(t *testing.T, err error) *og.Renderer {
	t.Helper()

	var b bytes.Buffer
	if e := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 30, 42))); e != nil {
		t.Fatal(e)
	}

	r, e := og.New(func(context.Context, string) ([]byte, error) {
		if err != nil {
			return nil, err
		}

		return b.Bytes(), nil
	}, 8)
	if e != nil {
		t.Fatal(e)
	}

	return r
}

// fetched is a response with its body read.
type fetched struct {
	StatusCode int
	Header     http.Header
	Body       *bytes.Reader
}

func head(t *testing.T, ts *httptest.Server, path string) fetched {
	t.Helper()

	resp, err := ts.Client().Get(ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = resp.Body.Close() }()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	return fetched{resp.StatusCode, resp.Header, bytes.NewReader(b)}
}

func TestOGImage(t *testing.T) {
	ts, fs := newTestServer(t)

	resp := head(t, ts, "/og/d/2018-11-15.webp")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/webp" ||
		resp.Header.Get("Cache-Control") != cacheImmutable {
		t.Fatalf("GET og = %d %q %q", resp.StatusCode, resp.Header.Get("Content-Type"),
			resp.Header.Get("Cache-Control"))
	}

	cfg, err := webp.DecodeConfig(resp.Body)
	if err != nil || cfg.Width != og.Width || cfg.Height != og.Height {
		t.Errorf("og image %dx%d, %v", cfg.Width, cfg.Height, err)
	}

	if _, ok := fs.puzzles["2018-11-15"]; !ok {
		t.Error("the image did not make the day's puzzle")
	}

	for _, path := range []string{
		"/og/d/2018-11-14.webp", "/og/d/2026-12-02.webp", "/og/d/2018-11-15.gif",
		"/og/p/zzzzzzzz.webp", "/og/p/bad.webp",
	} {
		if code := head(t, ts, path).StatusCode; code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, code)
		}
	}

	// An old PNG or JPEG link goes to the WebP.
	noFollow := ts.Client()
	noFollow.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	for path, want := range map[string]string{
		"/og/d/2018-11-15.png": "/og/d/2018-11-15.webp",
		"/og/p/abcdefgh.png":   "/og/p/abcdefgh.webp",
		"/og/d/2018-11-15.jpg": "/og/d/2018-11-15.webp",
		"/og/p/abcdefgh.jpg":   "/og/p/abcdefgh.webp",
	} {
		r, err := noFollow.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}

		_ = r.Body.Close()

		if r.StatusCode != http.StatusMovedPermanently || r.Header.Get("Location") != want {
			t.Errorf("GET %s = %d %q, want 301 to %s", path, r.StatusCode,
				r.Header.Get("Location"), want)
		}
	}
}

func TestOGMetaTags(t *testing.T) {
	ts, _ := newTestServer(t)

	// The image URL uses the production host, never the request host.
	for path, img := range map[string]string{
		"/":             "/og/d/2026-11-30.webp",
		"/d/2018-11-15": "/og/d/2018-11-15.webp",
	} {
		_, body := get(t, ts, path)
		for _, want := range []string{
			`<meta property="og:image" content="https://chains.keyforge.cards` + img + `"`,
			`<meta property="og:image:type" content="image/webp"`,
			`<meta name="twitter:image" content="https://chains.keyforge.cards` + img + `"`,
			`<meta name="twitter:card" content="summary_large_image"`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("GET %s has no %s", path, want)
			}
		}
	}
}

func TestOGFallback(t *testing.T) {
	// The card images do not load: a text image with a short cache.
	s := New(Options{
		Store:   newFakeStore(),
		Catalog: catalog.NewStatic(fixture.Dataset(1)),
		OG:      testOG(t, errors.New("down")),
		Now:     func() time.Time { return now },
	})
	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)

	resp := head(t, ts, "/og/d/2018-11-15.webp")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/webp" ||
		resp.Header.Get("Cache-Control") != cacheShort {
		t.Errorf("text fallback = %d %q %q", resp.StatusCode, resp.Header.Get("Content-Type"),
			resp.Header.Get("Cache-Control"))
	}

	// No card data, so no puzzle: the keyforge.cards image, never a 500.
	s = New(
		Options{
			Store:   newFakeStore(),
			Catalog: emptySource{},
			OG:      testOG(t, nil),
			Now:     func() time.Time { return now },
		},
	)
	ts = httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)

	// The fallback is the keyforge-ui preview, which is WebP.
	resp = head(t, ts, "/og/d/2018-11-15.webp")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/webp" ||
		resp.Header.Get("Cache-Control") != cacheShort {
		t.Errorf("image fallback = %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
}

// TestLiveTile checks the live tile of the landing page: the board of today
// and its mask, WebP at the new and the old paths, with CORS for the mask.
func TestLiveTile(t *testing.T) {
	ts, _ := newTestServer(t)

	for _, path := range kfui.LiveTilePaths {
		resp := head(t, ts, path)
		if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/webp" ||
			resp.Header.Get("Access-Control-Allow-Origin") != "*" || resp.Body.Len() < 100 {
			t.Errorf(
				"%s: %d %s %q %d bytes",
				path,
				resp.StatusCode,
				resp.Header.Get("Content-Type"),
				resp.Header.Get("Access-Control-Allow-Origin"),
				resp.Body.Len(),
			)
		}
	}
}
