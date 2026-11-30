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

	resp := head(t, ts, "/og/d/2018-11-15.png")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/png" ||
		resp.Header.Get("Cache-Control") != cacheImmutable {
		t.Fatalf("GET og = %d %q %q", resp.StatusCode, resp.Header.Get("Content-Type"),
			resp.Header.Get("Cache-Control"))
	}

	cfg, err := png.DecodeConfig(resp.Body)
	if err != nil || cfg.Width != og.Width || cfg.Height != og.Height {
		t.Errorf("og image %dx%d, %v", cfg.Width, cfg.Height, err)
	}

	if _, ok := fs.puzzles["2018-11-15"]; !ok {
		t.Error("the image did not make the day's puzzle")
	}

	for _, path := range []string{
		"/og/d/2018-11-14.png", "/og/d/2026-12-01.png", "/og/d/2018-11-15.jpg",
		"/og/p/zzzzzzzz.png", "/og/p/bad.png",
	} {
		if code := head(t, ts, path).StatusCode; code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, code)
		}
	}
}

func TestOGMetaTags(t *testing.T) {
	ts, _ := newTestServer(t)

	for path, img := range map[string]string{
		"/":             "/og/d/2026-11-30.png",
		"/d/2018-11-15": "/og/d/2018-11-15.png",
	} {
		_, body := get(t, ts, path)
		for _, want := range []string{
			`<meta property="og:image" content="` + ts.URL + img + `"`,
			`<meta name="twitter:image" content="` + ts.URL + img + `"`,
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

	resp := head(t, ts, "/og/d/2018-11-15.png")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/png" ||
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

	resp = head(t, ts, "/og/d/2018-11-15.png")
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/jpeg" ||
		resp.Header.Get("Cache-Control") != cacheShort {
		t.Errorf("image fallback = %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
}
