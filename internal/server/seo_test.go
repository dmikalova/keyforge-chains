package server

import (
	"context"
	"encoding/xml"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

var (
	canonicalRE = regexp.MustCompile(`<link rel="canonical" href="([^"]*)">`)
	ogURLRE     = regexp.MustCompile(`<meta property="og:url" content="([^"]*)">`)
)

// TestCanonical checks the canonical link of each page type. The link is on
// the production host, and it has no query.
func TestCanonical(t *testing.T) {
	ts, fs := newTestServer(t)
	get(t, ts, "/d/2018-11-15")

	randomID := puzzle.NewID()
	if err := fs.CreateRandom(
		context.Background(),
		randomID,
		"v1",
		fs.puzzles["2018-11-15"].Content,
	); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		path string
		want string
	}{
		{"/", "https://chains.keyforge.cards/"},
		{"/?utm_source=x", "https://chains.keyforge.cards/"},
		{"/d/2018-11-15", "https://chains.keyforge.cards/d/2018-11-15"},
		{"/d/2018-11-15?utm_source=x&fbclid=y", "https://chains.keyforge.cards/d/2018-11-15"},
		{"/p/" + randomID, "https://chains.keyforge.cards/p/" + randomID},
		{"/p/" + randomID + "?utm_source=x", "https://chains.keyforge.cards/p/" + randomID},
	}

	for _, tt := range tests {
		code, body := get(t, ts, tt.path)
		if code != http.StatusOK {
			t.Fatalf("GET %s = %d", tt.path, code)
		}

		links := canonicalRE.FindAllStringSubmatch(body, -1)
		if len(links) != 1 || links[0][1] != tt.want {
			t.Errorf("GET %s canonical = %v, want one %q", tt.path, links, tt.want)
		}

		og := ogURLRE.FindStringSubmatch(body)
		if og == nil || og[1] != tt.want {
			t.Errorf("GET %s og:url = %v, want %q", tt.path, og, tt.want)
		}
	}
}

// TestNotFoundHasNoCanonical checks that an error page has no canonical link.
func TestNotFoundHasNoCanonical(t *testing.T) {
	ts, _ := newTestServer(t)

	code, body := get(t, ts, "/d/nonsense")
	if code != http.StatusNotFound || strings.Contains(body, `rel="canonical"`) {
		t.Errorf("GET /d/nonsense = %d with a canonical link: %q", code, body)
	}
}

func TestSitemap(t *testing.T) {
	ts, _ := newTestServer(t)

	resp, err := ts.Client().Get(ts.URL + "/sitemap.xml")
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /sitemap.xml = %d", resp.StatusCode)
	}

	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/xml") {
		t.Errorf("Content-Type = %q, want application/xml", ct)
	}

	var set struct {
		URLs []struct {
			Loc     string `xml:"loc"`
			LastMod string `xml:"lastmod"`
		} `xml:"url"`
	}

	if err := xml.NewDecoder(resp.Body).Decode(&set); err != nil {
		t.Fatalf("parse the sitemap: %v", err)
	}

	var locs []string

	for _, u := range set.URLs {
		locs = append(locs, u.Loc)

		if u.LastMod != "" {
			t.Errorf("%s has a lastmod %q", u.Loc, u.LastMod)
		}
	}

	if want := []string{"https://chains.keyforge.cards/"}; !slices.Equal(locs, want) {
		t.Errorf("sitemap URLs = %v, want %v", locs, want)
	}
}

func TestRobotsSitemap(t *testing.T) {
	ts, _ := newTestServer(t)

	code, body := get(t, ts, "/robots.txt")
	if code != http.StatusOK {
		t.Fatalf("GET /robots.txt = %d", code)
	}

	for _, want := range []string{
		"Sitemap: https://chains.keyforge.cards/sitemap.xml\n",
		"User-agent: GPTBot\n",
		"Disallow: /*?\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("robots.txt has no %q", want)
		}
	}
}

// TestJSONLD checks that the home page has the WebSite structured data.
func TestJSONLD(t *testing.T) {
	ts, _ := newTestServer(t)
	_, body := get(t, ts, "/")
	if !strings.Contains(body, `<script type="application/ld+json">`) ||
		!strings.Contains(body, `"@type":"WebSite"`) ||
		!strings.Contains(body, `"url":"https://chains.keyforge.cards/"`) {
		t.Errorf("no WebSite JSON-LD in the home page")
	}
}
