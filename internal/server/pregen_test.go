package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/api/idtoken"

	"github.com/dmikalova/keyforge-chains/internal/catalog"
	"github.com/dmikalova/keyforge-chains/internal/fixture"
	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

const scheduler = "keyforge-chains-scheduler@mklv-infrastructure.iam.gserviceaccount.com"

// fakeTokens accepts the token "good" as the scheduler, "other" as another
// account, and refuses the rest.
func fakeTokens(_ context.Context, token, _ string) (*idtoken.Payload, error) {
	switch token {
	case "good":
		return &idtoken.Payload{
			Claims: map[string]any{"email": scheduler, "email_verified": true},
		}, nil
	case "other":
		return &idtoken.Payload{
			Claims: map[string]any{"email": "someone@example.com", "email_verified": true},
		}, nil
	}

	return nil, errors.New("bad token")
}

func newPregenServer(t *testing.T) (*httptest.Server, *fakeStore) {
	t.Helper()

	fs := newFakeStore()
	s := New(Options{
		Store:         fs,
		Catalog:       catalog.NewStatic(fixture.Dataset(1)),
		OG:            testOG(t, nil),
		Now:           func() time.Time { return now },
		PregenAccount: scheduler,
		ValidateToken: fakeTokens,
	})

	ts := httptest.NewServer(s.Handler())
	t.Cleanup(ts.Close)

	return ts, fs
}

func pregenCall(t *testing.T, ts *httptest.Server, token string) (int, string) {
	t.Helper()

	req, _ := http.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		ts.URL+"/internal/pregen",
		nil,
	)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = resp.Body.Close() }()

	var b strings.Builder

	buf := make([]byte, 512)
	for {
		n, err := resp.Body.Read(buf)
		b.Write(buf[:n])

		if err != nil {
			break
		}
	}

	return resp.StatusCode, b.String()
}

func TestPregenNeedsTheScheduler(t *testing.T) {
	ts, fs := newPregenServer(t)

	for _, token := range []string{"", "bad", "other"} {
		if code, _ := pregenCall(t, ts, token); code != http.StatusForbidden {
			t.Errorf("token %q: %d, want 403", token, code)
		}
	}

	if len(fs.puzzles) != 0 {
		t.Errorf("a refused call stored %d puzzles", len(fs.puzzles))
	}

	// Without a configured account the route is off.
	s := New(
		Options{
			Store:         fs,
			Catalog:       catalog.NewStatic(fixture.Dataset(1)),
			ValidateToken: fakeTokens,
		},
	)
	off := httptest.NewServer(s.Handler())
	t.Cleanup(off.Close)

	if code, _ := pregenCall(t, off, "good"); code != http.StatusForbidden {
		t.Errorf("no account: %d, want 403", code)
	}
}

func TestPregenStoresTodayAndFiveDaysAhead(t *testing.T) {
	ts, fs := newPregenServer(t)

	code, body := pregenCall(t, ts, "good")
	if code != http.StatusOK || !strings.Contains(body, `"made":6`) {
		t.Fatalf("pregen = %d %s", code, body)
	}

	today := puzzle.Today(now)

	for i := 0; i <= AheadDays; i++ {
		id := today.AddDate(0, 0, i).Format(puzzle.DateLayout)
		if _, ok := fs.puzzles[id]; !ok {
			t.Errorf("day %s is not stored", id)
		}

		if i >= len(fs.order) || fs.order[i] != id {
			t.Errorf("stored order %v, want day %s at %d", fs.order, id, i)
		}
	}

	// A second call makes nothing new.
	if _, body := pregenCall(t, ts, "good"); !strings.Contains(body, `"made":0`) {
		t.Errorf("second pregen = %s", body)
	}

	// The future days stay hidden.
	tomorrow := today.AddDate(0, 0, 1).Format(puzzle.DateLayout)

	for _, path := range []string{"/d/" + tomorrow, "/og/d/" + tomorrow + ".png"} {
		if code, _ := get(t, ts, path); code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, code)
		}
	}

	if code, _ := post(t, ts, map[string]any{"puzzle": tomorrow}); code != http.StatusBadRequest {
		t.Errorf("a guess on tomorrow = %d, want 400", code)
	}
}
