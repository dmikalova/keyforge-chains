package server

import (
	"net/http"
	"time"

	"github.com/dmikalova/mklv-ui/localday"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// The day changes at the player's local midnight. tz.js of mklv-ui keeps the
// IANA time zone of the browser in the tz cookie on keyforge.cards, which
// every *.keyforge.cards site shares. localday reads it.

// TZCookie is the name of the time zone cookie.
const TZCookie = "tz"

// localToday returns the day of the player: the date now in the zone of the
// tz cookie, UTC without it.
func (s *Server) localToday(r *http.Request) time.Time {
	return localday.Today(s.now(), localday.Zone(r))
}

// playable reports whether a day can be shown: from puzzle #1 to the last
// day that started somewhere.
func (s *Server) playable(d time.Time) bool {
	return localday.Playable(d, puzzle.Epoch, s.now())
}
