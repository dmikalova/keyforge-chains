package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dmikalova/mklv-ui/feedback"
)

// TestLimit checks that one IP gets 429 after the burst, and that the exempt
// paths and other IPs still get through.
func TestLimit(t *testing.T) {
	h := limit(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	send := func(path, ip string) int {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("X-Forwarded-For", ip)

		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		return w.Code
	}

	for range limits.Burst {
		send("/", "203.0.113.1")
	}

	if got := send("/", "203.0.113.1"); got != http.StatusTooManyRequests {
		t.Errorf("over the burst: %d, want 429", got)
	}

	for _, p := range limits.Exempt {
		if got := send(p, "203.0.113.1"); got != http.StatusOK {
			t.Errorf("exempt %s: %d", p, got)
		}
	}

	if got := send("/", "203.0.113.2"); got != http.StatusOK {
		t.Errorf("another IP: %d", got)
	}
}

// TestDescribePuzzle checks the puzzle field of a feedback message.
func TestDescribePuzzle(t *testing.T) {
	d := describePuzzle(func() time.Time { return now })
	r := httptest.NewRequest(http.MethodPost, "/api/feedback", nil)

	for in, want := range map[string]string{
		"2018-11-20": "2018-11-20",
		"abcdefgh":   "random abcdefgh",
		"":           now.UTC().Format("2006-01-02"),
	} {
		got := d(r, feedback.Submission{Values: map[string]string{"puzzle": in}})
		if len(got) != 1 || got[0].Name != "Puzzle" || got[0].Value != want {
			t.Errorf("puzzle %q = %+v, want %s", in, got, want)
		}
	}
}
