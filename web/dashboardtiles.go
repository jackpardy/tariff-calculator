package web

import (
	"strconv"
	"time"

	"tariffCalculator/store"
	"tariffCalculator/views"
)

// What needs doing on the entries page: a tile for each thing with something
// to do, opening what it counts, then the days until entries close. A link
// sees those it can do something with. With nothing to do there are none.

// dashboardTiles are d's tiles: waitingCoach is how many entries wait for a
// coach's sign-off.
func dashboardTiles(c store.Competition, d views.Dashboard, waitingCoach int, now time.Time) []views.Tile {
	var out []views.Tile
	add := func(n int, one, many, href string, attention bool) {
		if n == 0 {
			return
		}
		label := many
		if n == 1 {
			label = one
		}
		out = append(out, views.Tile{Value: strconv.Itoa(n), Label: label, Href: href, Attention: attention})
	}
	if d.Access.Resolve {
		add(d.OpenConcerns, "message or concern", "messages and concerns", "#concerns", true)
	}
	add(d.WithProblems, "card with problems", "cards with problems", d.Base+"?problems=1", true)
	if c.Signoff {
		add(waitingCoach, "waiting for a coach", "waiting for a coach", d.Base+"?signedoff=waiting", false)
	}
	if d.Access.Check {
		add(d.Unchecked, "not checked", "not checked", d.Base+"?checked=no", false)
	}
	if d.Access.Settings {
		add(waitingTotal(d.Waiting), "on a waiting list", "on waiting lists", "#waiting-lists", false)
	}
	if len(out) == 0 || c.Deadline.IsZero() {
		return out
	}
	return append(out, closingTile(c.Deadline, now))
}

func waitingTotal(lists []views.WaitingList) int {
	n := 0
	for _, l := range lists {
		n += len(l.Rows)
	}
	return n
}

// closingTile says how long until entries close, by the calendar, or that
// they have.
func closingTile(deadline, now time.Time) views.Tile {
	at, today := deadline.In(local), now.In(local)
	if !now.Before(deadline) {
		return views.Tile{Value: "Entries closed", Label: at.Format("2 Jan")}
	}
	day := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	days := int(day(at).Sub(day(today)).Hours() / 24)
	if days == 0 {
		return views.Tile{Value: "Today", Label: "entries close at " + at.Format("15:04")}
	}
	return views.Tile{Value: views.Count(days, "day", "days"), Label: "until entries close, " + at.Format("2 Jan")}
}
