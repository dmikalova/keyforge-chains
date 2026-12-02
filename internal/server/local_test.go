package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/fixture"
)

// serverAt returns a test server whose clock is at.
func serverAt(t *testing.T, at time.Time) *httptest.Server {
	t.Helper()

	s := New(Options{
		Store:   newFakeStore(),
		Catalog: catalog.NewStatic(fixture.Dataset(1)),
		OG:      testOG(t, nil),
		Now:     func() time.Time { return at },
	})

	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)

	return ts
}

// getTZ gets a page with the tz cookie, or with no cookie when tz is "".
// It returns a copy of the response without its body, which it reads and
// closes.
func getTZ(t *testing.T, ts *httptest.Server, path, tz string) (fetched, string) {
	t.Helper()

	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, ts.URL+path, nil)
	if tz != "" {
		req.AddCookie(&http.Cookie{Name: TZCookie, Value: tz})
	}

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = resp.Body.Close() }()

	b, _ := io.ReadAll(resp.Body)

	return fetched{StatusCode: resp.StatusCode, Header: resp.Header}, string(b)
}

func TestTodayIsLocal(t *testing.T) {
	// 05:00 UTC on 2026-11-30: the evening of 2026-11-29 in Pago Pago (UTC-11),
	// the evening of 2026-11-30 in Kiritimati (UTC+14).
	ts := serverAt(t, time.Date(2026, 11, 30, 5, 0, 0, 0, time.UTC))

	tests := []struct {
		tz, day string
	}{
		{"", "2026-11-30"},
		{"Pacific/Kiritimati", "2026-11-30"},
		{"Pacific/Pago_Pago", "2026-11-29"},
		{"Pacific%2FPago_Pago", "2026-11-29"},
		// Etc/GMT+5 is UTC-5 (the sign is the other way): 2026-11-30 00:00.
		{"Etc/GMT+5", "2026-11-30"},
		{"Etc%2FGMT%2B5", "2026-11-30"},
		// Etc/GMT+6 is UTC-6: 2026-11-29 23:00.
		{"Etc/GMT+6", "2026-11-29"},
		{"Not/AZone", "2026-11-30"},
		{"Local", "2026-11-30"},
		{strings.Repeat("A", 65), "2026-11-30"},
	}

	for _, tt := range tests {
		resp, body := getTZ(t, ts, "/", tt.tz)
		if resp.StatusCode != http.StatusOK || !strings.Contains(body, `data-today="`+tt.day+`"`) {
			t.Errorf("tz %.20q: today is not %s", tt.tz, tt.day)
		}

		if !strings.Contains(resp.Header.Get("Vary"), "Cookie") {
			t.Errorf("tz %.20q: Vary = %q", tt.tz, resp.Header.Get("Vary"))
		}
	}

	// 12:00 UTC: already 2026-12-01 in Kiritimati.
	ts = serverAt(t, time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))

	if _, body := getTZ(
		t,
		ts,
		"/",
		"Pacific/Kiritimati",
	); !strings.Contains(
		body,
		`data-today="2026-12-01"`,
	) {
		t.Error("Kiritimati is not on 2026-12-01")
	}
}

// TestFutureDayBoundary checks that a day is playable once it started at
// UTC+14, and not before.
func TestFutureDayBoundary(t *testing.T) {
	// 09:59 UTC is 23:59 at UTC+14, 10:00 UTC is 00:00 of the next day there.
	before := serverAt(t, time.Date(2026, 11, 30, 9, 59, 0, 0, time.UTC))
	after := serverAt(t, time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC))

	for _, path := range []string{"/d/2026-12-01", "/og/d/2026-12-01.png"} {
		if resp, _ := getTZ(t, before, path, ""); resp.StatusCode != http.StatusNotFound {
			t.Errorf("before the start, GET %s = %d, want 404", path, resp.StatusCode)
		}

		if resp, _ := getTZ(t, after, path, ""); resp.StatusCode != http.StatusOK {
			t.Errorf("after the start, GET %s = %d, want 200", path, resp.StatusCode)
		}
	}

	if code, _ := post(
		t,
		before,
		map[string]any{"puzzle": "2026-12-01"},
	); code != http.StatusBadRequest {
		t.Errorf("a guess before the start = %d, want 400", code)
	}

	// A specific day never moves to the local day.
	if resp, body := getTZ(
		t,
		after,
		"/d/2026-11-29",
		"Pacific/Kiritimati",
	); resp.StatusCode != http.StatusOK ||
		!strings.Contains(body, "Puzzle #2937") {
		t.Errorf("GET /d/2026-11-29 = %d", resp.StatusCode)
	}

	if _, body := getTZ(
		t,
		after,
		"/d/2026-12-01",
		"Pacific/Pago_Pago",
	); strings.Contains(
		body,
		`href="/d/2026-12-02"`,
	) {
		t.Error("the next-day arrow points past the last playable day")
	}
}

func TestRandomStaysInTheLocalRange(t *testing.T) {
	// 05:00 UTC: still 2026-11-29 in Pago Pago.
	ts := serverAt(t, time.Date(2026, 11, 30, 5, 0, 0, 0, time.UTC))

	client := ts.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	for range 200 {
		req, _ := http.NewRequestWithContext(
			context.Background(),
			http.MethodPost,
			ts.URL+"/random",
			nil,
		)
		req.AddCookie(&http.Cookie{Name: TZCookie, Value: "Pacific/Pago_Pago"})

		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}

		_ = resp.Body.Close()

		if loc := resp.Header.Get("Location"); loc > "/d/2026-11-29" {
			t.Fatalf("Random gave %s, after the local day", loc)
		}
	}
}
