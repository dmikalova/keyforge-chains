package server

import (
	"net/http"
	"net/url"
	"time"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// The day changes at the player's local midnight. The browser keeps its
// IANA time zone in the tz cookie on keyforge.cards, which every
// *.keyforge.cards site shares.
const (
	// TZCookie is the name of the time zone cookie.
	TZCookie = "tz"
	// maxTZ bounds the length of a time zone name.
	maxTZ = 64
)

// earliestZone is the time zone that starts each day first: UTC+14. A day is
// playable when it started somewhere on Earth.
var earliestZone = time.FixedZone("UTC+14", 14*60*60)

// zoneOf returns the time zone of the tz cookie, or UTC when the cookie is
// missing, too long or not a known zone.
func zoneOf(r *http.Request) *time.Location {
	c, err := r.Cookie(TZCookie)
	if err != nil {
		return time.UTC
	}

	// The name is written as it is, but a site that escapes it ("%2F" for
	// "/") still works. PathUnescape keeps a "+", as in "Etc/GMT+5".
	name := c.Value
	if u, err := url.PathUnescape(name); err == nil {
		name = u
	}

	if name == "" || len(name) > maxTZ || name == "Local" {
		return time.UTC
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}

	return loc
}

// localToday returns the day of the player: the date now in the zone of the
// tz cookie.
func (s *Server) localToday(r *http.Request) time.Time {
	y, m, d := s.now().In(zoneOf(r)).Date()

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// latestDay returns the last playable day: the date now at UTC+14. A later
// day stays hidden from every player.
func (s *Server) latestDay() time.Time {
	y, m, d := s.now().In(earliestZone).Date()

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// playable reports whether a day can be shown: from puzzle #1 to the last
// day that started somewhere.
func (s *Server) playable(d time.Time) bool {
	return !d.Before(puzzle.Epoch) && !d.After(s.latestDay())
}
