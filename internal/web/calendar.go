package web

import (
	"fmt"
	"time"

	"github.com/dmikalova/mklv-ui/layout"

	"github.com/dmikalova/keyforge-chains/internal/puzzle"
)

// DayNav is the day navigation on the puzzle page. Day is zero for a random
// puzzle.
type DayNav struct {
	Day   time.Time
	Today time.Time
}

// Daily reports whether the page is a daily puzzle.
func (n DayNav) Daily() bool { return !n.Day.IsZero() }

// IsToday reports whether the page is today's puzzle.
func (n DayNav) IsToday() bool { return n.Daily() && n.Day.Equal(n.Today) }

// Label names the day, for example "#4399 · Nov 30, 2026". A random puzzle
// has "Archive".
func (n DayNav) Label() string {
	if !n.Daily() {
		return "Archive"
	}

	return fmt.Sprintf("#%d · %s", puzzle.Number(n.Day), n.Day.Format("Jan 2, 2006"))
}

// Prev is the previous day's URL, or empty on puzzle #1 and on a random
// puzzle.
func (n DayNav) Prev() string {
	if !n.Daily() || !n.Day.After(puzzle.Epoch) {
		return ""
	}

	return DayURL(n.Day.AddDate(0, 0, -1).Format(puzzle.DateLayout))
}

// Next is the next day's URL, or empty today and on a random puzzle.
func (n DayNav) Next() string {
	if !n.Daily() || !n.Day.Before(n.Today) {
		return ""
	}

	return DayURL(n.Day.AddDate(0, 0, 1).Format(puzzle.DateLayout))
}

// RandomURL is the route that goes to a random day.
const RandomURL = "/random"

// legend tells what the status colors of the calendar mean.
var legend = []layout.Legend{
	{Status: "won", Label: "Solved"},
	{Status: "lost", Label: "Missed"},
	{Status: "playing", Label: "In progress"},
}

// DateNav returns the date navigation of the header: the previous day, the
// calendar, the next day, Today and Random.
func (n DayNav) DateNav() layout.DateNav {
	return layout.DateNav{
		Label:       n.Label(),
		Prev:        n.Prev(),
		Next:        n.Next(),
		Today:       "/",
		IsToday:     n.IsToday(),
		Random:      RandomURL,
		RandomLabel: "Random day",
		Calendar:    CalendarFor(n.Day, n.Today),
		Legend:      legend,
	}
}

// Hooks are the parts of the calendar that are chains': the days from
// puzzle #1 to today, the day pages and the month route.
func Hooks(today time.Time) layout.CalendarHooks {
	return layout.CalendarHooks{
		First: puzzle.Epoch,
		Last:  today,
		DayURL: func(d time.Time) string {
			return DayURL(d.Format(puzzle.DateLayout))
		},
		MonthURL: CalendarURL,
	}
}

// CalendarFor returns the month of day, or of today when day is zero.
func CalendarFor(day, today time.Time) layout.Calendar {
	return layout.CalendarFor(day, today, Hooks(today))
}

// CalendarURL is the address that returns a month of the picker. month may be
// 0 or 13; it is normalized.
func CalendarURL(year int, month time.Month, selected time.Time) string {
	u := "/calendar?month=" + layout.MonthParam(year, month)

	if !selected.IsZero() {
		u += "&day=" + selected.Format(puzzle.DateLayout)
	}

	return u
}
