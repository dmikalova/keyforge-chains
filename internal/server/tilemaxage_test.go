package server

import (
	"testing"
	"time"
)

func TestTileMaxAge(t *testing.T) {
	cases := []struct {
		name string
		now  time.Time
		want string
	}{
		{"one hour left", time.Date(2026, 12, 16, 23, 0, 0, 0, time.UTC), "public, max-age=3600"},
		{"start of day", time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC), "public, max-age=86400"},
		{
			"just before midnight",
			time.Date(2026, 12, 16, 23, 59, 59, 0, time.UTC),
			"public, max-age=60",
		},
		{"month end", time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), "public, max-age=43200"},
		{
			"other zone",
			time.Date(2026, 12, 17, 1, 0, 0, 0, time.FixedZone("x", 3600*2)),
			"public, max-age=3600",
		},
	}

	for _, c := range cases {
		if got := tileMaxAge(c.now); got != c.want {
			t.Errorf("%s: tileMaxAge = %q, want %q", c.name, got, c.want)
		}
	}
}
