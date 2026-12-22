package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"tariffCalculator/competitions"
	"tariffCalculator/store"
	"tariffCalculator/views"
)

// On the day (roadmap 2026-10-08): the marshal or chair of judges taps when
// each flight of the published timetable starts and finishes, so planned and
// actual times sit side by side, everyone can see how late each area is
// running, and the delay "what if" can be filled in from it.

func (p *competitionPages) registerDay(handle func(string, http.HandlerFunc)) {
	handle("GET /competitions/admin/{token}/day", p.day)
	handle("POST /competitions/admin/{token}/day/flight", p.markFlight)
	handle("POST /competitions/admin/{token}/day/checkin", p.markCheckin)
	handle("POST /competitions/admin/{token}/day/clear", p.clearScratch)
	handle("POST /competitions/admin/{token}/day/officials", p.markOfficial)
	handle("POST /competitions/admin/{token}/day/notify", p.notifyOne)
	handle("POST /competitions/admin/{token}/day/up", p.markUp)
	handle("POST /competitions/admin/{token}/day/times", p.correctTimes)
}

// idPart makes text safe to use in an id (and so in a link's #fragment):
// letters, digits and "-" stay, and every other byte becomes "_" and its two
// hex digits, so different text never gives the same id.
func idPart(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "_%02x", c)
		}
	}
	return b.String()
}

// areaID is the id of an area's block on the day page.
func areaID(name string) string { return "area-" + idPart(name) }

// flightID is the id of a flight's box on the day page, from its key.
func flightID(key string) string { return "flight-" + idPart(key) }

// warningsID is the id of the day page's block of scratch warnings, which is
// always there, though it may be empty.
const warningsID = "day-warnings"

// backToDay is where a button on the day page sends the person afterwards: the
// day, the notice if there is one, and the #fragment that puts the page back
// where they were (a flight's box, or the warnings).
func backToDay(r *http.Request, notice, anchor string) string {
	to := adminPath(r.PathValue("token")) + "/day?day=" + url.QueryEscape(r.FormValue("day"))
	if area := r.FormValue("area"); area != "" {
		to += "&area=" + url.QueryEscape(area) // back to the area's own page
	}
	if notice != "" {
		to += "&notice=" + url.QueryEscape(notice)
	}
	return to + "#" + anchor
}

// lateEnough is how many minutes late or early an area has to run before
// attendees are told.
const lateEnough = 5

// todayIndex is which of the timetable's days is today, in local time; false
// if none is.
func todayIndex(c store.Competition, s *competitions.Schedule, now time.Time) (int, bool) {
	first, err := c.Day()
	if err != nil || s == nil {
		return 0, false
	}
	today := now.In(local)
	for i := range s.Setup.Days {
		d := first.AddDate(0, 0, i)
		if d.Year() == today.Year() && d.Month() == today.Month() && d.Day() == today.Day() {
			return i, true
		}
	}
	return 0, false
}

// warmUpStarted says whether a flight's warm-up has begun by now: it has
// started, or the planned time of its warm-up on its day has come.
func warmUpStarted(c competitions.Competition, f competitions.ScheduledFlight, started bool, now time.Time) bool {
	if started {
		return true
	}
	first, err := c.Day()
	if err != nil {
		return false
	}
	at := time.Date(first.Year(), first.Month(), first.Day()+f.Day, 0, f.Start, 0, 0, local)
	return !now.Before(at)
}

// actualOf turns the times stored into those Lateness reads.
func actualOf(times map[string]store.FlightTime) map[string]competitions.Actual {
	out := make(map[string]competitions.Actual, len(times))
	for k, t := range times {
		out[k] = competitions.Actual{Started: t.Started, WarmUpOver: t.WarmUpOver, Finished: t.Finished}
	}
	return out
}

// latenessOf is how late each area of a day of the published timetable is
// running.
func (p *competitionPages) latenessOf(ctx context.Context, c store.Competition, day int) (map[string]competitions.AreaLateness, error) {
	first, err := c.Day()
	if err != nil || c.Published == nil {
		return nil, nil
	}
	times, err := p.st.FlightTimes(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	return competitions.Lateness(*c.Published, day, first, local, actualOf(times)), nil
}

// Where a flight is (roadmap 15), in the words every page uses for it.
const (
	stageWarmingUp = "Warming up"
	stageCompeting = "Competing"
)

// flightStage says where a flight that has started and not finished is:
// warming up until Warm-up over is tapped, then competing. If the marshal
// skipped Warm-up over, it's competing once who's up has reached a gymnast
// (upTapped). "" for a flight not started, or finished.
func flightStage(t store.FlightTime, upTapped bool) string {
	switch {
	case t.Started.IsZero() || !t.Finished.IsZero():
		return ""
	case !t.WarmUpOver.IsZero() || upTapped:
		return stageCompeting
	}
	return stageWarmingUp
}

// againstPlan says how a time ran against the plan, from minutes late
// (negative for early): "12 min late", "on time", "3 min early".
func againstPlan(minutes int) string {
	switch {
	case minutes > 0:
		return minutesText(minutes) + " late"
	case minutes < 0:
		return minutesText(-minutes) + " early"
	}
	return "on time"
}

// realTimesOf are a day's real warm-up and competing a competitor, a line for
// each discipline with any measured, beside the figures Setup plans with:
// "Trampoline: warm-up 1.2 min a competitor (set 1), competing 4.6 (set 5),
// from 6 flights".
func realTimesOf(s competitions.Schedule, day int, actual map[string]competitions.Actual) []string {
	figure := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	var out []string
	for _, m := range competitions.MeasuredTimes(s, day, actual) {
		set := s.Setup.TimingsFor(m.Discipline)
		flights := func(n int) string { return "from " + views.Count(n, "flight", "flights") }
		same := m.WarmUpFlights == m.CompetingFlights
		var parts []string
		if m.WarmUpFlights > 0 {
			part := fmt.Sprintf("warm-up %.1f min a competitor (set %s", m.WarmUp, figure(set.WarmUp))
			if set.LeastWarmUp > 0 {
				// The least, which a small flight's warm-up goes by.
				part += fmt.Sprintf(", at least %d min", set.LeastWarmUp)
			}
			if !same {
				part += ", " + flights(m.WarmUpFlights)
			}
			parts = append(parts, part+")")
		}
		if m.CompetingFlights > 0 {
			unit := ""
			if m.WarmUpFlights == 0 {
				unit = " min a competitor"
			}
			part := fmt.Sprintf("competing %.1f%s (set %s", m.Competing, unit, figure(set.PerCompetitor))
			if !same {
				part += ", " + flights(m.CompetingFlights)
			}
			parts = append(parts, part+")")
		}
		line := competitions.DisciplineName(m.Discipline) + ": " + strings.Join(parts, ", ")
		if same {
			line += ", " + flights(m.WarmUpFlights)
		}
		out = append(out, line)
	}
	return out
}

// lateText says how an area is running, e.g. "Running 15 min late",
// "Running 1 h 5 min late", "On time" or "5 min early".
func lateText(l competitions.AreaLateness) string {
	switch {
	case l.Minutes > 0:
		return "Running " + minutesText(l.Minutes) + " late"
	case l.Minutes < 0:
		return minutesText(-l.Minutes) + " early"
	}
	return "On time"
}

// minutesText is a number of minutes, in hours and minutes from an hour:
// "45 min", "1 h", "1 h 5 min".
func minutesText(m int) string {
	switch {
	case m < 60:
		return fmt.Sprintf("%d min", m)
	case m%60 == 0:
		return fmt.Sprintf("%d h", m/60)
	}
	return fmt.Sprintf("%d h %d min", m/60, m%60)
}

// day is the on-the-day page for a day (default: today, if it's one of the
// timetable's days, else the first).
func (p *competitionPages) day(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	s := c.Published
	if s == nil {
		title, text := "Publish the timetable first", "The on-the-day page works from the published timetable. Publish it, then come back."
		if !can(r, "GET", "/timetable") { // a link that can't publish it
			title, text = "Not published yet", "The organiser hasn't published the timetable yet. Come back once they have."
		}
		message(w, r, http.StatusConflict, title, text)
		return
	}
	today, _ := todayIndex(c, s, p.now())
	day, ok := dayAsked(r, len(s.Setup.Days), today)
	if !ok {
		noSuchDay(w, r, len(s.Setup.Days))
		return
	}
	times, err := p.st.FlightTimes(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	late, err := p.latenessOf(r.Context(), c, day)
	if err != nil {
		failed(w, r, err)
		return
	}
	all, err := p.entriesOf(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	entries := live(all)
	byID := map[string]store.Entry{}
	for _, e := range entries {
		byID[e.ID] = e
	}
	checkins, err := p.st.Checkins(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	scratched := map[string]bool{}
	for id, ch := range checkins {
		scratched[id] = ch.Status == store.Scratched
	}
	ups, err := p.st.UpNow(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	base := adminPath(r.PathValue("token"))
	page := views.DayPage{Base: base, Competition: summary(c, p.now()), Menu: p.menuFor(r, c, menuDay), Notice: r.URL.Query().Get("notice"), Day: day}
	page.Correct = can(r, "POST", "/day/times")
	if can(r, "GET", "/timetable") {
		page.RealTimes = realTimesOf(*s, day, actualOf(times))
	}
	page.People = can(r, "GET", "/people/{key}")
	if day < len(s.Setup.Days) {
		page.DayName = s.Setup.Days[day].Name
		if first, err := c.Competition.Day(); err == nil {
			page.DayDate = first.AddDate(0, 0, day).Format("Monday 2 January 2006")
		}
	}
	// The venue screen opens on the day shown.
	for i := range page.Menu {
		for j := range page.Menu[i].Items {
			if strings.HasSuffix(page.Menu[i].Items[j].Href, menuScreen) {
				page.Menu[i].Items[j].Href += "?day=" + strconv.Itoa(day)
			}
		}
	}
	whatIf := ""
	if can(r, "GET", "/timetable/leave") {
		whatIf = base + "/timetable/leave"
	}
	clears, err := p.st.ScratchClears(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	official, err := p.st.OfficialCheckins(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	page.Scratched = scratchWarnings(*s, day, entries, checkins, official, clears, whatIf)
	rota, err := p.rotaOf(r, c, entries)
	if err != nil {
		failed(w, r, err)
		return
	}
	_, names := peopleOf(entries)
	nameOf := officialNames(rota, names, false)
	inClub := map[string]bool{} // people who belong to a club, to offer "Their club"
	for _, o := range rota {
		inClub[o.Key] = o.Club != ""
	}
	notify := can(r, "POST", "/day/notify")
	keys := personKeys(entries)
	// An area's own page, or the overview of them all.
	focus := r.URL.Query().Get("area")
	if !slices.ContainsFunc(s.Setup.Areas, func(a competitions.Area) bool { return a.Name == focus }) {
		focus = ""
	}
	dayLink := func(day int, area string) string {
		link := base + "/day?day=" + strconv.Itoa(day)
		if area != "" {
			link += "&area=" + url.QueryEscape(area)
		}
		return link
	}
	page.Area, page.AllAreas = focus, dayLink(day, "")
	for i, d := range s.Setup.Days {
		tab := focus // the same area that day, if it's in use
		if len(d.Areas) > 0 && !slices.Contains(d.Areas, focus) {
			tab = ""
		}
		page.Days = append(page.Days, views.DayTab{Name: d.Name, Link: dayLink(i, tab), Active: i == day})
	}
	areaCtx := dayAreaCtx{
		c: c, s: s, day: day, base: base, whatIf: whatIf, now: p.now(),
		notify: notify, canDelay: can(r, "GET", "/timetable/delay"),
		times: times, late: late, byID: byID, checkins: checkins,
		scratched: scratched, ups: ups, official: official,
		nameOf: nameOf, inClub: inClub, keys: keys,
	}
	for _, a := range s.Setup.Areas {
		if focus != "" && a.Name != focus {
			continue
		}
		if area, ok := dayAreaView(areaCtx, a.Name, dayLink(day, a.Name)); ok {
			page.Areas = append(page.Areas, area)
		}
	}
	render(w, r, views.Day(page))
}

// dayAreaCtx carries the competition day's state shared across areas rendered
// on the on-the-day page.
type dayAreaCtx struct {
	c         store.Competition
	s         *competitions.Schedule
	day       int
	base      string
	whatIf    string
	now       time.Time
	notify    bool
	canDelay  bool
	times     map[string]store.FlightTime
	late      map[string]competitions.AreaLateness
	byID      map[string]store.Entry
	checkins  map[string]store.Checkin
	scratched map[string]bool
	ups       map[string]store.Up
	official  map[string]map[string]store.Checkin
	nameOf    func(string) string
	inClub    map[string]bool
	keys      map[string][]string
}

func flightClock(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(local).Format("15:04")
}

// dayAreaView builds one area's flights, lateness status, and breaks for the
// on-the-day page; ok is false when the area has no flights on that day.
func dayAreaView(d dayAreaCtx, areaName, link string) (views.DayArea, bool) {
	var flights []competitions.ScheduledFlight
	for _, f := range d.s.Flights {
		if f.Day == d.day && f.Area == areaName {
			flights = append(flights, f)
		}
	}
	if len(flights) == 0 {
		return views.DayArea{}, false
	}
	slices.SortStableFunc(flights, func(x, y competitions.ScheduledFlight) int { return x.Start - y.Start })
	area := views.DayArea{Name: areaName, ID: areaID(areaName), Link: link}
	for _, f := range flights {
		area.Flights = append(area.Flights, dayFlightView(d, f))
	}
	marked := slices.ContainsFunc(area.Flights, func(f views.DayFlight) bool { return f.Started != "" || f.Finished != "" })
	if _, ok := d.late[areaName]; !ok && marked {
		// Times marked on another date (trying the page out before
		// the day, say) say nothing about how late it's running.
		area.Status = "Not measured: times marked on another date than " + d.s.Setup.Days[d.day].Name + "'s"
	}
	if l, ok := d.late[areaName]; ok {
		area.Status = lateText(l)
		area.Late, area.Early = l.Minutes > 0, l.Minutes < 0
		area.Since = fmt.Sprintf("measured from %s %s at %s", l.Flight, l.As, flightClock(l.At))
		if !l.CompetingAt.IsZero() {
			area.Since += fmt.Sprintf(" · competing began %s, %s", flightClock(l.CompetingAt), againstPlan(l.Competing))
		}
		if l.Minutes > 0 && d.canDelay {
			// From when it was planned to happen, so a flight planned to
			// start after it, still waiting, moves later rather than
			// counting as under way.
			area.WhatIf = d.base + "/timetable/delay?" + url.Values{
				"day": {strconv.Itoa(d.day)}, "area": {areaName},
				"from": {flightClock(l.At.Add(-time.Duration(l.Minutes) * time.Minute))}, "minutes": {strconv.Itoa(l.Minutes)},
			}.Encode()
		}
	}
	// Its blocked time that day, and who's on an event's panel.
	for _, b := range d.s.Blocks {
		if b.Day != d.day || len(b.Areas) > 0 && !slices.Contains(b.Areas, areaName) {
			continue
		}
		br := views.DayBreak{Name: b.Name, Times: competitions.Clock(b.Start) + "–" + competitions.Clock(b.End)}
		for _, o := range b.Officials {
			if o.Person != "" {
				br.Officials = append(br.Officials, holderName(d.nameOf, o)+" ("+competitions.RoleWord(o.Role)+")")
			}
		}
		area.Breaks = append(area.Breaks, br)
	}
	return area, true
}

// dayFlightView builds one flight's live status, gymnast check-ins, up-now
// state, and panel seats for the on-the-day page.
func dayFlightView(d dayAreaCtx, f competitions.ScheduledFlight) views.DayFlight {
	key := competitions.FlightKey(f)
	t := d.times[key]
	df := views.DayFlight{
		Key: key, ID: flightID(key), Name: f.Name(),
		Planned: competitions.Clock(f.Start) + "–" + competitions.Clock(f.End), Times: views.FlightTimes(flightClocks(d.s.Setup, f)),
		Started: flightClock(t.Started), WarmUpOver: flightClock(t.WarmUpOver), Finished: flightClock(t.Finished), Who: t.Who,
		CanStart: t.Started.IsZero(), CanFinish: !t.Started.IsZero() && t.Finished.IsZero(),
	}
	_, upTapped := d.ups[df.Key]
	df.Stage = flightStage(t, upTapped)
	// Warm-up over is offered until it's tapped, or who's up has
	// reached a gymnast: skipped then, the warm-up is left unmeasured.
	df.CanWarmUp = df.CanFinish && t.WarmUpOver.IsZero() && !upTapped
	switch {
	case !t.Finished.IsZero():
		df.Undo = "undo-finish"
	case !t.WarmUpOver.IsZero():
		df.Undo = "undo-warm-up"
	case !t.Started.IsZero():
		df.Undo = "undo-start"
	}
	// Notify only once the flight's warm-up has begun: before then,
	// not being here yet isn't news.
	warming := d.notify && warmUpStarted(d.c.Competition, f, !t.Started.IsZero(), d.now)
	df.Gymnasts = checkinOf(f, d.byID, d.checkins, d.keys, warming)
	for i, g := range df.Gymnasts {
		df.Gymnasts[i].Routines = strings.Join(competitions.RoutineNames(d.c.Competition, d.byID[g.Entry].Entry), "|")
	}
	switch {
	case df.CanFinish:
		up, tapped := d.ups[df.Key]
		df.Up = dayUp(d.c.Competition, f, d.byID, d.scratched, up, tapped)
		// Who's on, not checked in: said, so the marshal looks for them.
		if df.Up.Entry != "" {
			df.Up.NotHere = d.checkins[df.Up.Entry].Status == ""
		}
	case df.CanStart:
		// Hidden, for the marshal to go on with if Started is tapped
		// without signal (static/js/taps.js).
		df.Up = dayUp(d.c.Competition, f, d.byID, d.scratched, store.Up{}, false)
		df.Up.Waiting = true
	}
	df.Seats = panelOf(f, d.day, d.nameOf, d.inClub, d.official[key], d.whatIf, warming)
	return df
}

// flightChange is what marking a flight would do.
type flightChange struct {
	flight  competitions.ScheduledFlight
	found   bool   // the flight is in the published timetable
	applies bool   // the mark changes something
	why     string // why a start or finish doesn't apply, for the notice
}

// flightAction finds a published flight by its key, and says whether marking
// it start, warm-up, finish, undo-finish, undo-warm-up or undo-start at the
// time at would change anything. Two phones may both have kept a tap for the
// same flight while without signal, so the earliest Started, Warm-up over and
// Finished win; a Warm-up over or Finished without a Started is refused, as
// is one out of order (before the start, a Warm-up over after the finish, a
// Finished before the warm-up was over). A tap sent as it's made is always
// the latest, so it changes nothing once someone has marked it.
func (p *competitionPages) flightAction(ctx context.Context, c store.Competition, key, what string, at time.Time) (ch flightChange, err error) {
	if c.Published == nil {
		return ch, nil
	}
	for _, g := range c.Published.Flights {
		if competitions.FlightKey(g) == key {
			ch.flight, ch.found = g, true
		}
	}
	if !ch.found {
		return ch, nil
	}
	times, err := p.st.FlightTimes(ctx, c.ID)
	if err != nil {
		return ch, err
	}
	t := times[key]
	name := ch.flight.Name()
	hhmm := func(t time.Time) string { return t.In(local).Format("15:04") }
	switch what {
	case "start":
		ch.applies = t.Started.IsZero() || at.Before(t.Started) && (t.Finished.IsZero() || !at.After(t.Finished))
	case "warm-up":
		switch {
		case t.Started.IsZero():
			ch.why = name + " hasn't started, so Warm-up over wasn't recorded."
		case at.Before(t.Started):
			ch.why = "Warm-up over for " + name + " wasn't recorded: it's earlier than the start (" + hhmm(t.Started) + ")."
		case !t.Finished.IsZero() && at.After(t.Finished):
			ch.why = "Warm-up over for " + name + " wasn't recorded: it's later than the finish (" + hhmm(t.Finished) + ")."
		default:
			ch.applies = t.WarmUpOver.IsZero() || at.Before(t.WarmUpOver)
		}
	case "finish":
		switch {
		case t.Started.IsZero():
			ch.why = name + " hasn't started, so Finished wasn't recorded."
		case at.Before(t.Started):
			ch.why = "Finished for " + name + " wasn't recorded: it's earlier than the start (" + hhmm(t.Started) + ")."
		case !t.WarmUpOver.IsZero() && at.Before(t.WarmUpOver):
			ch.why = "Finished for " + name + " wasn't recorded: it's earlier than the warm-up was over (" + hhmm(t.WarmUpOver) + ")."
		default:
			ch.applies = t.Finished.IsZero() || at.Before(t.Finished)
		}
	case "undo-finish":
		ch.applies = !t.Finished.IsZero()
	case "undo-warm-up":
		ch.applies = !t.WarmUpOver.IsZero() && t.Finished.IsZero()
	case "undo-start":
		ch.applies = !t.Started.IsZero() && t.WarmUpOver.IsZero() && t.Finished.IsZero()
	}
	if !ch.applies && ch.why == "" {
		ch.why = alreadyDone(name)
	}
	return ch, nil
}

// alreadyDone says a tap changed nothing, another having got there first.
func alreadyDone(name string) string {
	return "Someone has already done that for " + name + "."
}

// markFlight records that a flight started, its warm-up was over or it
// finished, or takes one back (flight: its key; what: start, warm-up,
// finish, undo-finish, undo-warm-up or undo-start; day: the
// page to go back to; tapped and sent: when a tap kept on the phone was made
// and sent, see tapAt). An undo with nothing to take back is the same tap
// sent again, so it quietly changes nothing.
func (p *competitionPages) markFlight(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	key, what := r.FormValue("flight"), r.FormValue("what")
	anchor := flightID(key)
	at, late := p.tapAt(r)
	ch, err := p.flightAction(r.Context(), c, key, what, at)
	switch {
	case err != nil:
		failed(w, r, err)
	case !ch.found || !slices.Contains([]string{"start", "warm-up", "finish", "undo-finish", "undo-warm-up", "undo-start"}, what):
		message(w, r, http.StatusBadRequest, "Not a flight", "That flight isn't in the published timetable. It may have been changed: go back and try again.")
	case late != "":
		noteRefused(w)
		http.Redirect(w, r, backToDay(r, late, anchor), http.StatusSeeOther)
	case !ch.applies && strings.HasPrefix(what, "undo-"):
		noteRefused(w)
		http.Redirect(w, r, backToDay(r, "", anchor), http.StatusSeeOther)
	case !ch.applies:
		noteRefused(w)
		http.Redirect(w, r, backToDay(r, ch.why, anchor), http.StatusSeeOther)
	default:
		err := p.st.MarkFlightAt(r.Context(), c.ID, key, what, linkOf(r).Name, at)
		if errors.Is(err, store.ErrMarkedEarlier) {
			// Another phone's mark got in since it was read.
			noteRefused(w)
			http.Redirect(w, r, backToDay(r, alreadyDone(ch.flight.Name()), anchor), http.StatusSeeOther)
			return
		}
		if err != nil {
			failed(w, r, err)
			return
		}
		if what == "undo-start" {
			// Undoing the start clears how far the marshal had got (uppages.go).
			if err := p.st.ClearUp(r.Context(), c.ID, key); err != nil {
				failed(w, r, err)
				return
			}
		}
		http.Redirect(w, r, backToDay(r, "", anchor), http.StatusSeeOther)
	}
}

// describeFlightMark says what marking a flight does, for the history; "" if
// it changes nothing.
func (p *competitionPages) describeFlightMark(r *http.Request, c store.Competition) string {
	key, what := r.Form.Get("flight"), r.Form.Get("what")
	at, late := p.tapAt(r)
	if late != "" {
		return ""
	}
	ch, err := p.flightAction(r.Context(), c, key, what, at)
	if err != nil || !ch.found || !ch.applies {
		return ""
	}
	f := ch.flight
	switch what {
	case "start":
		return "Marked a flight started: " + f.Name() + " (" + f.Area + ")" + p.tappedNote(at)
	case "warm-up":
		return "Marked a flight's warm-up over: " + f.Name() + " (" + f.Area + ")" + p.tappedNote(at)
	case "finish":
		return "Marked a flight finished: " + f.Name() + " (" + f.Area + ")" + p.tappedNote(at)
	}
	return "Undid a flight time: " + f.Name() + " (" + f.Area + ")"
}

// lateNotes say how late the areas that the flights run on are, for the day
// that's today: one line per area that's 5 or more minutes late or early,
// e.g. "Panel 2 is running about 15 min late (as of 10:40)" or "Panel 1 is
// running about 1 h 5 min early (as of 09:15)".
func (p *competitionPages) lateNotes(ctx context.Context, c store.Competition, flights []competitions.ScheduledFlight) ([]string, error) {
	day, today := todayIndex(c, c.Published, p.now())
	if !today || len(flights) == 0 {
		return nil, nil
	}
	late, err := p.latenessOf(ctx, c, day)
	if err != nil || len(late) == 0 {
		return nil, err
	}
	var out []string
	seen := map[string]bool{}
	for _, f := range flights {
		l, ok := late[f.Area]
		if !ok || f.Day != day || seen[f.Area] || l.Minutes < lateEnough && l.Minutes > -lateEnough {
			continue
		}
		seen[f.Area] = true
		// Worded as on the day page and the venue screen (minutesText).
		how := minutesText(l.Minutes) + " late"
		if l.Minutes < 0 {
			how = minutesText(-l.Minutes) + " early"
		}
		out = append(out, fmt.Sprintf("%s is running about %s (as of %s)", f.Area, how, l.At.In(local).Format("15:04")))
	}
	return out, nil
}
