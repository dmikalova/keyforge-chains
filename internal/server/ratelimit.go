package server

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/dmikalova/mklv-ui/feedback"
	"github.com/dmikalova/mklv-ui/ratelimit"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// limits are the per-IP request limits of mklv-ui, with the shared exempt
// paths.
var limits = ratelimit.Config()

// limit puts h behind the per-IP request limits of mklv-ui: the
// project-standards limits, with the shared exempt paths, such as the
// favicon and the link preview images under /og/.
func limit(h http.Handler) http.Handler { return ratelimit.Wrap(h) }

// Feedback returns the handler of the feedback form. On Cloud Run it sends
// each message to the admin inbox, with the Discord webhook as the fallback
// (feedback.NewSender). Elsewhere it posts to the Discord webhook, and an
// empty webhook turns the form off. The message
// has the puzzle on the page.
func Feedback(webhook string, log *slog.Logger) *feedback.Handler {
	return feedback.New(feedback.Config{
		Site:     "chains.keyforge.cards",
		Identify: signedIn(),
		Sender:   feedback.NewSender(webhook),
		Describe: describePuzzle(time.Now),
		Logger:   log,
	})
}

// describePuzzle adds the puzzle that the page shows: the day if the form
// sends a YYYY-MM-DD day, "random <id>" for a random puzzle, else today in
// the zone of the player.
func describePuzzle(
	now func() time.Time,
) func(*http.Request, feedback.Submission) []feedback.Field {
	day := feedback.Day("Puzzle", "puzzle", now)

	return func(r *http.Request, s feedback.Submission) []feedback.Field {
		if p := strings.TrimSpace(s.Values["puzzle"]); puzzle.ValidRandomID(p) {
			return []feedback.Field{{Name: "Puzzle", Value: "random " + p}}
		}

		return day(r, s)
	}
}
