package web

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"tariffCalculator/competitions"
	"tariffCalculator/requirements"
	"tariffCalculator/store"
	"tariffCalculator/views"
)

// The organiser's dashboard (ADR 0004 step 3): every entry, judged and
// filtered, each entry's page and check, the printed cards and the CSV,
// and removing and restoring entries.

// videoStatus is an entry's video for the dashboard: "" when none is needed or
// sent, else missing, provided, OK or need more.
func videoStatus(c competitions.Competition, j judged) string {
	if j.err != nil || c.Video.Need == competitions.VideoNone {
		return ""
	}
	needs := c.VideoNeeds(j.card)
	switch {
	case competitions.VideoMissing(j.Entry.Entry, needs):
		return "missing"
	case j.VideoReview == store.VideoOK:
		return "OK"
	case j.VideoReview == store.VideoMore:
		return "need more"
	case needs[0].Needed || needs[1].Needed || j.Entry.Entry.Exercises[0].Video != "" || j.Entry.Entry.Exercises[1].Video != "":
		return "provided"
	}
	return ""
}

// reviewVideo records the organiser's review of an entry's videos (review:
// "ok", "more" or "" to clear) with a note of what more is needed.
func (p *competitionPages) reviewVideo(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	note := limitNote(r.FormValue("note"))
	// OK says it of a video: with none linked, there's nothing to say it of.
	if r.FormValue("review") == "ok" {
		e, err := p.st.CompetitionEntry(r.Context(), c.ID, r.PathValue("id"))
		if err != nil {
			failed(w, r, err)
			return
		}
		if !slices.ContainsFunc(e.Entry.Exercises[:], func(ex competitions.Exercise) bool { return ex.Video != "" }) {
			noteRefused(w)
			seeOther(w, r, adminPath(r.PathValue("token"))+"/entries/"+r.PathValue("id")+"#video", "There's no video yet to say OK to; nothing was changed.")
			return
		}
	}
	if c.Video.Need == competitions.VideoNone {
		noteRefused(w)
		seeOther(w, r, adminPath(r.PathValue("token"))+"/entries/"+r.PathValue("id"), "This competition doesn't ask for video; nothing was changed.")
		return
	}
	if err := p.st.ReviewVideo(r.Context(), c.ID, r.PathValue("id"), r.FormValue("review"), note); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			failed(w, r, err)
		} else {
			badRequest(w, err)
		}
		return
	}
	// Back to the video box, where it says how it was reviewed.
	http.Redirect(w, r, adminPath(r.PathValue("token"))+"/entries/"+r.PathValue("id")+listQuery(r.URL.Query())+"#video", http.StatusSeeOther)
}

// judged is a stored entry checked, with who sent it ("individual" for an
// individual) and its problems.
type judged struct {
	store.Entry
	club     string
	card     competitions.Card
	err      error // the entry couldn't be checked (its level is gone)
	problems []string
	words    string // the problems in a few words (competitions.Summary)
	more     int    // how many the words leave out
	waiting  bool   // waiting for a coach's sign-off (signoffWaiting)
	video    string // videoStatus
}

// judge checks every entry.
func judge(c competitions.Competition, entries []store.Entry) []judged {
	all := enteredAll(entries)
	out := make([]judged, len(entries))
	for i, e := range entries {
		j := judged{Entry: e, club: e.ClubName}
		if e.Individual {
			j.club = "individual"
		}
		j.card, j.err = c.Check(e.Entry)
		list := entryProblemList(c, e, all)
		j.words, j.more = competitions.Summary(list)
		for _, problem := range list {
			j.problems = append(j.problems, problem.Long)
		}
		j.video = videoStatus(c, j)
		j.waiting = signoffWaiting(storedSignoff(c, e)) && !e.Withdrawn
		out[i] = j
	}
	return out
}

// signoffWaiting says whether an entry waits for a coach: one is needed, and
// none who counts has signed it or asked for changes. It isn't a problem with
// the entry, so it's counted and filtered by itself.
func signoffWaiting(s views.SignoffView) bool {
	return s.Required && !s.Signed && (s.By == "" || s.Unapproved)
}

// entered is an entry as competitions.EntryProblems works out its problems.
func entered(e store.Entry) competitions.Entered {
	return competitions.Entered{Entry: e.Entry, People: e.People()}
}

// enteredAll are a competition's entries that count for a synchro pair's
// individual levels: those not withdrawn.
func enteredAll(entries []store.Entry) []competitions.Entered {
	var out []competitions.Entered
	for _, e := range entries {
		if !e.Withdrawn {
			out = append(out, entered(e))
		}
	}
	return out
}

// entryProblemList are an entry's problems, as the organiser, its club and
// its coach all see them (competitions.EntryProblems); all are enteredAll. A
// withdrawn entry's pair isn't checked.
func entryProblemList(c competitions.Competition, e store.Entry, all []competitions.Entered) []competitions.Problem {
	if e.Withdrawn {
		all = nil
	}
	out := c.EntryProblemList(entered(e), all)
	if line := partnerGoneLine(e); line != "" {
		out = append(out, competitions.Problem{Long: line, Short: "needs a new partner"})
	}
	return out
}

// cardProblems are an entry's problems but for a partner the club removed:
// what the club's pages work out the same way, saying that in their own
// words.
func cardProblems(c competitions.Competition, e store.Entry, all []competitions.Entered) []string {
	if e.Withdrawn {
		all = nil
	}
	return c.EntryProblems(entered(e), all)
}

// partnerGoneLine is the organiser's line for a pair's entry whose partner
// the club removed, or took out of the competition, e.g. "Adam Brown was
// removed by UCD on 11 Nov: this pair may need a new partner"; "" for none,
// or an entry that's out.
func partnerGoneLine(e store.Entry) string {
	g := e.PartnerGone
	if g == nil || e.Withdrawn {
		return ""
	}
	how := "removed by " + g.Club
	if g.TakenOut {
		how = "taken out of this competition by " + g.Club
	}
	return fmt.Sprintf("%s was %s on %s: this pair may need a new partner", g.Name, how, g.At.In(local).Format("2 Jan"))
}

// partnerGoneForThem is the entrant's and their club's line for it, e.g.
// "Your partner Adam Brown is no longer a member of UCD: tell the organiser,
// or change your partner"; "" for none.
func partnerGoneForThem(g *store.PartnerGone) string {
	if g == nil {
		return ""
	}
	if g.TakenOut {
		return fmt.Sprintf("Your partner %s was taken out of this competition by %s: tell the organiser, or change your partner", g.Name, g.Club)
	}
	return fmt.Sprintf("Your partner %s is no longer a member of %s: tell the organiser, or change your partner", g.Name, g.Club)
}

// synchroLevels checks each synchro pair's level against their individual
// trampoline levels (by entry index; competitions.PairLevel).
func synchroLevels(c competitions.Competition, entries []store.Entry) map[int]string {
	all := enteredAll(entries)
	out := map[int]string{}
	for i, e := range entries {
		if e.Withdrawn {
			continue
		}
		if problem := c.PairLevel(entered(e), all); problem != "" {
			out[i] = problem
		}
	}
	return out
}

// matches says whether an entry passes the dashboard's filter: club (a
// club's name, or "individual"), problems=1, unchecked=1, level, entry (an
// id), q (a name, gymnast or synchro partner), coach (their name, or "none"),
// checked and signedoff (yes or no, and waiting for a coach), video (missing, provided, OK or need
// more) and category (Men or Women).
func (j judged) matches(q url.Values) bool {
	yesNo := func(key string, is bool) bool {
		return q.Get(key) == "" || (q.Get(key) == "yes") == is
	}
	coach := q.Get("coach")
	switch {
	case q.Get("club") != "" && q.Get("club") != j.club,
		q.Get("problems") == "1" && (len(j.problems) == 0 || j.Withdrawn),
		q.Get("unchecked") == "1" && (j.Checked() || j.Withdrawn),
		q.Get("level") != "" && q.Get("level") != j.Entry.Entry.Event(),
		q.Get("entry") != "" && q.Get("entry") != j.ID,
		!competitions.NameMatches(j.Entry.Entry.Gymnasts(), q.Get("q")),
		coach == "none" && j.CoachName() != "",
		coach != "" && coach != "none" && coach != j.CoachName(),
		!yesNo("checked", j.Checked()),
		q.Get("signedoff") == "waiting" && !j.waiting,
		q.Get("signedoff") != "waiting" && !yesNo("signedoff", j.SignedOff()),
		q.Get("video") != "" && q.Get("video") != j.video,
		q.Get("category") != "" && q.Get("category") != j.Entry.Entry.Category:
		return false
	}
	return true
}

// filterValues are an entry's values for each of the dashboard's filters, as
// matches reads them: choosing a filter's value shows the entries that have
// it. The page counts what each choice would leave by them (views.ListTools.All).
func (j judged) filterValues() map[string][]string {
	yesNo := func(is bool) []string {
		if is {
			return []string{"yes"}
		}
		return []string{"no"}
	}
	coach := cmp.Or(j.CoachName(), "none")
	v := map[string][]string{"club": {j.club}, "coach": {coach}, "checked": yesNo(j.Checked()), "signedoff": yesNo(j.SignedOff())}
	if j.waiting {
		v["signedoff"] = append(v["signedoff"], "waiting")
	}
	if len(j.problems) > 0 && !j.Withdrawn {
		v["problems"] = []string{"1"}
	}
	if j.video != "" {
		v["video"] = []string{j.video}
	}
	if cat := j.Entry.Entry.Category; cat != "" {
		v["category"] = []string{cat}
	}
	return v
}

// filterKeys are the dashboard's filters, as matches reads them.
var filterKeys = []string{"club", "problems", "q", "coach", "checked", "signedoff", "video", "category"}

// dashboardFilter is the request's filters, without anything else.
func dashboardFilter(q url.Values) url.Values {
	out := url.Values{}
	for _, k := range filterKeys {
		if v := strings.TrimSpace(q.Get(k)); v != "" {
			out.Set(k, v)
		}
	}
	return out
}

// listQuery is the request's filters and sort, as a query to carry from the
// entries page to an entry and back ("?club=UCD&sort=gymnast"); "" for none.
func listQuery(q url.Values) string {
	list := dashboardFilter(q)
	if sort := q.Get("sort"); sort != "" {
		list.Set("sort", sort)
	}
	if len(list) == 0 {
		return ""
	}
	return "?" + list.Encode()
}

// sortRows orders a level's rows by gymnast, club, sent (latest first) or
// coach; otherwise as they came (by club, then gymnast).
func sortRows(rows []views.DashboardRow, sentAt map[string]time.Time, by string) {
	compare := map[string]func(a, b views.DashboardRow) int{
		"gymnast": func(a, b views.DashboardRow) int { return competitions.CompareNames(a.Gymnast, b.Gymnast) },
		"club":    func(a, b views.DashboardRow) int { return competitions.CompareNames(a.Club, b.Club) },
		"coach": func(a, b views.DashboardRow) int {
			return cmp.Or(competitions.CompareNames(a.Signoff.By, b.Signoff.By), competitions.CompareNames(a.Coach, b.Coach))
		},
	}[by]
	switch {
	case by == "sent":
		slices.SortStableFunc(rows, func(a, b views.DashboardRow) int { return sentAt[b.ID].Compare(sentAt[a.ID]) })
	case compare != nil:
		slices.SortStableFunc(rows, compare)
	}
}

// dashboard lists every entry by level, filtered by club (club: a club's name,
// or "individual") and to entries with problems (problems=1).
func (p *competitionPages) dashboard(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	if c.SetupKept() {
		p.keptSetup(w, r, c)
		return
	}
	all, err := p.entriesOf(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	entries, waiting := splitWaiting(all)
	clubs, err := p.st.CompetitionClubs(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	q := r.URL.Query()
	liveDate, liveTime := p.liveFields(c)
	d := views.Dashboard{
		Base: adminPath(r.PathValue("token")), Competition: summary(c, p.now()), Menu: p.menuFor(r, c, menuEntries),
		Club: q.Get("club"), ProblemsOnly: q.Get("problems") == "1",
		Entries: len(entries), Made: len(all), Rehearsal: c.Rehearsal(), New: q.Get("new"), Notice: q.Get("notice"),
		LiveDate: liveDate, LiveTime: liveTime, List: listQuery(q),
	}
	if !c.NotifyDue.IsZero() {
		d.NotifyAt = c.NotifyDue.In(local).Format("15:04")
	}
	d.ClubsDeleted = deletedClubLines(clubs, all)
	d.Waiting = waitingLists(c, waiting, d.Base)
	d.Access = access(r)
	if d.Access.Organiser {
		d.PutBack = putBackLine(c.PutBackAt, p.now())
	}
	if d.Access.NotifyNow {
		if d.Told, err = p.toldRound(r.Context(), c.ID); err != nil {
			failed(w, r, err)
			return
		}
	}
	// With no entries yet, the next step: the links to send.
	if len(all) == 0 && d.Access.Settings {
		d.Links.Club = origin(r) + "/competitions/club/" + c.ClubLink
		if c.Individuals {
			d.Links.Individual = origin(r) + "/competitions/enter/" + c.IndividualLink
		}
	}
	if d.Concerns, d.OpenConcerns, err = p.concernViews(r.Context(), r, c, d.Base); err != nil {
		failed(w, r, err)
		return
	}
	about := map[string]bool{} // the entries an open concern or message names
	for _, k := range d.Concerns {
		if k.Open {
			for _, id := range k.Entries {
				about[id] = true
			}
		}
	}
	if d.Access.Timetable && c.Timetable != nil && c.Timetable.Planned {
		f, err := p.liveRota(r.Context(), c)
		if err != nil {
			failed(w, r, err)
			return
		}
		for _, b := range c.Timetable.HolderBreaks(f.officials, f.names) {
			d.SeatProblems = append(d.SeatProblems, b.Line)
		}
		d.SeatsHint = "Give the seat to someone else"
		if len(d.SeatProblems) > 1 {
			d.SeatsHint = "Give the seats to someone else"
		}
		if c.Published != nil {
			d.SeatsHint += ", then publish again"
		}
		d.SeatsHint += "."
	}
	removed, err := p.st.RemovedEntries(r.Context(), c.ID)
	if err != nil {
		failed(w, r, err)
		return
	}
	for _, e := range removed {
		d.Removed = append(d.Removed, views.RemovedRow{ID: e.ID, Gymnast: e.Entry.Gymnasts(), Club: clubOf(e), Level: e.Entry.Event(),
			Held: e.Removal == store.Held, Withdrawn: e.Removal == store.Withdrew, Resent: e.Resent, Note: e.RemovalNote, To: reasonTo(e)})
	}
	if d.New != "" && !store.IsVia(r.PathValue("token")) {
		d.Links.Admin = origin(r) + adminPath(r.PathValue("token"))
	}
	seen := map[string]bool{}
	for _, club := range clubs {
		d.Clubs, seen[club.Name] = append(d.Clubs, club.Name), true
	}
	// A section a level, or one a category where men and women rank apart
	// ("ISTO Novice · Men"), keyed by sectionKey.
	byLevel := map[string]int{}
	section := func(level, category string) int {
		k := sectionKey(level, category)
		if n, ok := byLevel[k]; ok {
			return n
		}
		byLevel[k] = len(d.Levels)
		name := level
		if category != "" {
			name += " · " + category
		}
		d.Levels = append(d.Levels, views.DashboardLevel{Name: name, Level: level, Category: category})
		return byLevel[k]
	}
	for _, name := range c.EventNames() {
		if c.Split.Splits(name) {
			for _, category := range competitions.Categories {
				section(name, category)
			}
		} else {
			section(name, "")
		}
	}
	filter := dashboardFilter(q)
	d.Filter, d.Search, d.Coach, d.CheckedFilter, d.SignedFilter, d.VideoFilter, d.Category, d.Sort =
		filter, filter.Get("q"), filter.Get("coach"), filter.Get("checked"), filter.Get("signedoff"), filter.Get("video"), filter.Get("category"), q.Get("sort")
	d.CanSplit = c.Split.Any()
	coaches := map[string]bool{}
	sentAt := map[string]time.Time{}
	waitingCoach := 0
	people := personKeys(live(entries)) // whose page each live entry links to
	judgedIn, err := p.judgedOf(r.Context(), c.ID, false)
	if err != nil {
		failed(w, r, err)
		return
	}
	for _, j := range judgedIn {
		if name := j.CoachName(); name != "" && !coaches[name] {
			coaches[name] = true
			d.Coaches = append(d.Coaches, name)
		}

		if !j.Individual && !seen[j.club] {
			d.Clubs, seen[j.club] = append(d.Clubs, j.club), true // a club deleted since it sent
		}
		// A withdrawn entry isn't live: it's listed, marked, but not counted.
		switch {
		case j.ClubRemoved():
			d.Entries--
			d.ClubRemoved++
			if j.ClubRemovedLate {
				d.RemovedLate = append(d.RemovedLate, views.LinkedLine{
					Text: j.Entry.Entry.Gymnasts() + " · " + j.Entry.Entry.Event() + ", removed by " + j.club + " on " + clubRemovedText(j.Entry),
					Href: d.Base + "/entries/" + j.ID})
			}
		case j.Withdrawn:
			d.Entries--
			d.Withdrawn++
		case len(j.problems) > 0:
			d.WithProblems++
		}
		if line := partnerGoneLine(j.Entry); line != "" {
			d.PartnerGone = append(d.PartnerGone, views.LinkedLine{Text: j.Entry.Entry.Gymnasts() + " · " + j.Entry.Entry.Event() + ": " + line, Href: d.Base + "/entries/" + j.ID})
		}
		if !j.Checked() && !j.Withdrawn {
			d.Unchecked++
		}
		if j.waiting {
			waitingCoach++
		}
		if !j.Withdrawn { // listed, but not counted: nor are what each filter choice would leave
			d.All = append(d.All, views.ListRow{Name: j.Entry.Entry.Gymnasts(), Values: j.filterValues()})
		}
		if !j.matches(filter) {
			continue
		}
		if !j.Withdrawn {
			d.Shown++
		}
		sentAt[j.ID] = j.SentAt
		row := dashboardRow(c.Competition, d.Base, j, people)
		row.Concern = about[j.ID]
		n := section(j.Entry.Entry.Event(), categoryOf(c.Competition, j.Entry.Entry))
		d.Levels[n].Rows = append(d.Levels[n].Rows, row)
	}
	slices.SortFunc(d.Coaches, competitions.CompareNames)
	slices.SortFunc(d.Clubs, competitions.CompareNames)
	finishDashboardLevels(c, &d, entries, sentAt)
	d.Tiles = dashboardTiles(c, d, waitingCoach, p.now())
	render(w, r, views.CompetitionDashboard(d))
}

// dashboardRow builds one entries-table row for a judged competition entry.
func dashboardRow(c competitions.Competition, base string, j judged, people map[string][]string) views.DashboardRow {
	row := views.DashboardRow{
		ID: j.ID, Gymnast: j.Entry.Entry.Gymnasts(), Club: j.club, Problems: j.problems, Words: j.words, More: j.more, Coach: j.CoachName(),
		Sent: j.SentAt.In(local).Format("2 Jan, 15:04"), Checked: j.Checked(), Note: j.Note, Withdrawn: j.Withdrawn, ClubRemoved: clubRemovedText(j.Entry),
		Video: videoStatus(c, j), Signoff: storedSignoff(c, j.Entry), Category: j.Entry.Entry.Category,
	}
	if k := j.Entry.SignerKey(); k != "" {
		row.Signoff.Link = personPath(base, k)
	}
	if j.ClubRemoved() {
		row.Person = personPath(base, j.Entry.Key()) // their page says what the club removed
	} else if ks := people[j.ID]; len(ks) > 0 {
		row.Person = personPath(base, ks[0])
		if len(ks) > 1 {
			row.Partner = personPath(base, ks[1])
		}
	}
	if j.err == nil && !j.card.Unchecked {
		for i, ex := range []requirements.Checked{j.card.First, j.card.Second} {
			if !j.card.Does(i) {
				continue
			}
			row.Met, row.Rules = row.Met+ex.Met(), row.Rules+len(ex.Results)
			// "option 2", not "BUCS L7 · option 2": the table is the level's.
			row.Exercises[i] = strings.TrimPrefix(exerciseSummary(j.Entry.Entry.Exercises[i], ex), j.Entry.Entry.Event()+" · ")
		}
	}
	return row
}

// finishDashboardLevels populates empty-column flags, section anchors, totals,
// capacity labels, and row ordering across every dashboard level section.
func finishDashboardLevels(c store.Competition, d *views.Dashboard, entries []store.Entry, sentAt map[string]time.Time) {
	totals, inLevel := map[string]int{}, map[string]int{}
	for _, e := range entries {
		if !e.Withdrawn {
			totals[sectionKey(e.Entry.Event(), categoryOf(c.Competition, e.Entry))]++
			inLevel[e.Entry.Event()]++
		}
	}
	for i := range d.Levels {
		l := &d.Levels[i]
		l.NoFirst, l.NoSecond, l.NoRules = len(l.Rows) > 0, len(l.Rows) > 0, len(l.Rows) > 0
		for _, row := range l.Rows {
			l.NoFirst = l.NoFirst && row.Exercises[0] == ""
			l.NoSecond = l.NoSecond && row.Exercises[1] == ""
			l.NoRules = l.NoRules && row.Rules == 0
		}
		l.Anchor, l.Total = "level-"+strconv.Itoa(i), totals[sectionKey(l.Level, l.Category)]
		if limit := c.Limits[l.Level]; limit > 0 {
			l.Places = fmt.Sprintf("%d of %s", inLevel[l.Level], views.Count(limit, "place", "places"))
			if l.Category != "" {
				l.Places = l.Level + ": " + l.Places // a limit is the level's, men and women together
			}
		}
		sortRows(l.Rows, sentAt, d.Sort)
	}
}

// sectionKey is an entries page section's key: a level, and its category
// where men and women rank apart.
func sectionKey(level, category string) string { return level + "\x00" + category }

// categoryOf is the category an entry's section is under: its own where its
// level ranks men and women apart, else none.
func categoryOf(c competitions.Competition, e competitions.Entry) string {
	if c.Split.Splits(e.Event()) {
		return e.Category
	}
	return ""
}

// cardsAtOnce is the most cards the cards page shows without being asked: a
// selection of more, over several levels, lists its levels to print one at a
// time instead, as every card on one page was megabytes that froze a phone.
var cardsAtOnce = 100

// cards prints the competition cards of the entries the dashboard's filter
// selects (club, problems, unchecked, level, entry), one exercise per page, by
// level then as listed. More than cardsAtOnce over more than one level lists
// the levels instead, each to print on its own, with all of them on one page
// a link away (all=1).
func (p *competitionPages) cards(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	page := views.CardsPage{Title: "Cards · " + c.Name, Of: c.Name, Back: adminPath(r.PathValue("token"))}
	q := r.URL.Query()
	all, err := p.judgedOf(r.Context(), c.ID, false)
	if err != nil {
		failed(w, r, err)
		return
	}
	// The selection's levels with their cards, whichever level was asked for,
	// so a level's page can go on to the next. A level with more than
	// cardsAtOnce is in parts, a category each (part=Men), where it has more
	// than one.
	selection := url.Values{}
	for k, v := range q {
		if k != "level" && k != "part" && k != "all" {
			selection[k] = v
		}
	}
	for _, level := range levelOrder(c.Competition, all) {
		var parts []string
		count := map[string]int{}
		for _, j := range all {
			if j.Entry.Entry.Event() != level || !printsCard(j, selection) {
				continue
			}
			category := j.Entry.Entry.Category
			if _, ok := count[category]; !ok {
				parts = append(parts, category)
			}
			for i := range 2 {
				if j.card.Does(i) {
					count[category]++
				}
			}
		}
		n := 0
		for _, k := range count {
			n += k
		}
		page.Total += n
		at := maps.Clone(selection)
		at.Set("level", level)
		if n <= cardsAtOnce || len(parts) < 2 {
			if n > 0 {
				page.Levels = append(page.Levels, views.CardsLevel{Name: level, Cards: n, Href: "?" + at.Encode()})
			}
			continue
		}
		slices.SortFunc(parts, competitions.CompareNames)
		for _, part := range parts {
			at.Set("part", part)
			name := level + " · " + part
			if part == "" {
				name = level + " · no category"
			}
			page.Levels = append(page.Levels, views.CardsLevel{Name: name, Cards: count[part], Href: "?" + at.Encode(), Level: level, Part: part, Parted: true})
		}
	}
	if len(page.Levels) > 1 && page.Total > cardsAtOnce {
		every := maps.Clone(selection)
		every.Set("all", "1")
		page.LevelsHref, page.AllHref = "?"+selection.Encode(), "?"+every.Encode()
		if q.Get("level") == "" && q.Get("entry") == "" && q.Get("all") == "" {
			page.Choose = true
			render(w, r, views.CompetitionCards(page))
			return
		}
		for i, l := range page.Levels {
			this := l.Name == q.Get("level") || (l.Parted && l.Level == q.Get("level") && q.Has("part") && l.Part == q.Get("part"))
			if this && i+1 < len(page.Levels) {
				page.Next = &page.Levels[i+1]
			}
		}
	}
	for _, level := range levelOrder(c.Competition, all) {
		for _, j := range all {
			// A part is a category of the level.
			if j.Entry.Entry.Event() == level && printsCard(j, q) && (!q.Has("part") || j.Entry.Entry.Category == q.Get("part")) {
				page.Cards = append(page.Cards, cardsOf(c.Name, j)...)
			}
		}
	}
	render(w, r, views.CompetitionCards(page))
}

// printsCard says whether an entry's cards print for the cards page's
// selection: checked, chosen by the filters, and not withdrawn unless asked
// for by itself.
func printsCard(j judged, q url.Values) bool {
	return j.matches(q) && j.err == nil && !j.card.Unchecked && (!j.Withdrawn || q.Get("entry") != "")
}

// cardsOf is an entry's competition cards, one for each exercise it does.
func cardsOf(competition string, j judged) []views.PrintedCard {
	club := j.ClubName
	if j.Individual {
		club = ""
	}
	var out []views.PrintedCard
	for i, ex := range []requirements.Checked{j.card.First, j.card.Second} {
		if !j.card.Does(i) {
			continue
		}
		round := [...]string{"1st exercise", "2nd exercise"}[i]
		if j.card.Only > 0 {
			round = "Routine"
		}
		// Its set's name, less what the card says already (the level,
		// "first exercise"): "1st exercise · option 2".
		set := strings.TrimPrefix(ex.SetName, j.Entry.Entry.Event()+" · ")
		if set != "" && !strings.Contains(strings.ToLower(set), "exercise") && set != j.Entry.Entry.Event() {
			round += " · " + set
		}
		out = append(out, views.PrintedCard{
			Validation: ex.Validation, Required: ex.Required, Checks: ex.Checks,
			Details: views.SheetDetails{
				"gymnast": j.Entry.Entry.Gymnasts(), "club": club, "category": strings.TrimSpace(j.Entry.Entry.Event() + " " + j.Entry.Entry.Category),
				"competition": competition, "round": round,
				"coach": j.CoachName(),
			},
		})
	}
	return out
}

// levelOrder is the competition's levels in order, then any level entries
// name that it no longer offers.
func levelOrder(c competitions.Competition, entries []judged) []string {
	var out []string
	seen := map[string]bool{}
	for _, name := range c.EventNames() {
		if !seen[name] {
			out, seen[name] = append(out, name), true
		}
	}
	for _, j := range entries {
		if name := j.Entry.Entry.Event(); !seen[name] {
			out, seen[name] = append(out, name), true
		}
	}
	return out
}

// csvExport is every entry as CSV, for a scoring system or a spreadsheet: one
// row per gymnast, with each exercise's requirements and difficulty.
func (p *competitionPages) csvExport(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	all, err := p.judgedOf(r.Context(), c.ID, false)
	if err != nil {
		failed(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", fileName(c.Name)+".csv"))
	out := newCSV(w)
	// Each exercise is what it's checked against (a set routine's name, or
	// the level's voluntary), with its difficulty; one a discipline doesn't
	// do (synchro's first) says so. Problems is how many, the last column
	// what they are; yes-or-no columns say no, not nothing.
	out.Write([]string{"Gymnast", "Club", "Level", "1st exercise", "1st difficulty", "2nd exercise", "2nd difficulty", "Problems", "Checked", "Note", "Sent", "Video", "Withdrawn", "Signed off by", "Category", "Problem details"})
	q := r.URL.Query()
	for _, level := range levelOrder(c.Competition, all) {
		for _, j := range all {
			if j.Entry.Entry.Event() != level || !j.matches(q) {
				continue
			}
			club := j.ClubName
			if j.Individual {
				club = onTheirOwn
			}
			row := []string{j.Entry.Entry.Gymnasts(), club, level, "", "", "", "", strconv.Itoa(len(j.problems)), "no", j.Note, j.SentAt.In(local).Format("2006-01-02 15:04"), videoStatus(c.Competition, j), "no", "", j.Entry.Entry.Category, strings.Join(j.problems, "; ")}
			if j.err == nil && j.card.Unchecked {
				row[3], row[5] = "level only", "level only"
			}
			if j.err == nil && !j.card.Unchecked {
				for i, ex := range []requirements.Checked{j.card.First, j.card.Second} {
					if !j.card.Does(i) {
						row[3+2*i] = "not done in " + strings.ToLower(competitions.DisciplineName(j.Entry.Entry.Discipline))
						continue
					}
					row[3+2*i] = ex.SetName
					if ex.Checks.ScoreDifficulty {
						row[4+2*i] = fmt.Sprintf("%.1f", ex.Validation.TotalTariff)
					}
				}
			}
			if j.Checked() {
				row[8] = "yes"
			}
			if j.ClubRemoved() {
				row[12] = "removed by the club"
			} else if j.Withdrawn {
				row[12] = "yes"
			}
			if j.SignedOff() {
				row[13] = j.SignedBy
			}
			for i := range row {
				row[i] = csvSafe(row[i])
			}
			out.Write(row)
		}
	}
	out.Flush()
}

// check marks an entry checked (checked=1) or not, with a note for the club
// or gymnast.
func (p *competitionPages) check(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	note := trimRunes(r.FormValue("note"), 500)
	p.notify.changing(r.Context(), c)
	// The posted checked, not the list's filter of the same name.
	if err := p.st.MarkChecked(r.Context(), c.ID, r.PathValue("id"), r.PostFormValue("checked") == "1", note); err != nil {
		failed(w, r, err)
		return
	}
	base := adminPath(r.PathValue("token"))
	// The entries page's filters and sort, which the entry was opened with,
	// carry on: to the next entry, and back to the list.
	list := listQuery(r.URL.Query())
	// Mark checked and next: the next entry still to check that the filters
	// show, in the same level first, as the entries list has them.
	if r.PostFormValue("next") == "1" {
		all, err := p.judgedOf(r.Context(), c.ID, false)
		if err != nil {
			failed(w, r, err)
			return
		}
		if next := nextToCheck(listed(c.Competition, all, r.URL.Query(), r.PathValue("id")), r.PathValue("id")); next != "" {
			seeOther(w, r, base+"/entries/"+next+list+"#check", "Checked. This is the next to check.")
			return
		}
		notice := "Checked: that was the last to check."
		if list != "" {
			notice = "Checked: that was the last to check of those shown."
		}
		seeOther(w, r, base+list, notice)
		return
	}
	// Back to the check box, where it says Checked.
	http.Redirect(w, r, base+"/entries/"+r.PathValue("id")+list+"#check", http.StatusSeeOther)
}

// listed are the entries the entries page shows with the filters and sort q,
// in its order: by level, then as sorted. The entry with id is listed too,
// where it would be, though the filters may no longer show it (once checked,
// it isn't "not checked").
func listed(c competitions.Competition, all []judged, q url.Values, id string) []judged {
	byID := map[string]judged{}
	byLevel := map[string][]views.DashboardRow{}
	sentAt := map[string]time.Time{}
	filter := dashboardFilter(q)
	for _, j := range all {
		if j.ID != id && !j.matches(filter) {
			continue
		}
		byID[j.ID], sentAt[j.ID] = j, j.SentAt
		byLevel[j.Entry.Entry.Event()] = append(byLevel[j.Entry.Entry.Event()], views.DashboardRow{
			ID: j.ID, Gymnast: j.Entry.Entry.Gymnasts(), Club: j.club, Coach: j.CoachName(), Signoff: storedSignoff(c, j.Entry),
		})
	}
	var out []judged
	for _, level := range levelOrder(c, all) {
		rows := byLevel[level]
		sortRows(rows, sentAt, q.Get("sort"))
		for _, row := range rows {
			out = append(out, byID[row.ID])
		}
	}
	return out
}

// nextToCheck is the entry to check after the one with id, of those listed
// (in the entries page's order): the next in its level not checked, else the
// first in any level; "" when none is left.
func nextToCheck(entries []judged, id string) string {
	i := slices.IndexFunc(entries, func(e judged) bool { return e.ID == id })
	if i < 0 {
		return ""
	}
	level := entries[i].Entry.Entry.Event()
	open := func(e judged) bool { return e.ID != id && !e.Checked() && !e.Withdrawn }
	for _, e := range slices.Concat(entries[i+1:], entries[:i]) {
		if e.Entry.Entry.Event() == level && open(e) {
			return e.ID
		}
	}
	for _, e := range entries {
		if open(e) {
			return e.ID
		}
	}
	return ""
}

// exerciseSummary is an exercise in a dashboard row: a set routine performed as
// written by its name, anything else by its difficulty.
func exerciseSummary(ex competitions.Exercise, c requirements.Checked) string {
	if len(ex.Skills) == 0 && !c.Checks.ScoreDifficulty {
		return c.SetName
	}
	if !c.Checks.ScoreDifficulty {
		return views.Count(len(c.Validation.Skills), "skill", "skills")
	}
	return fmt.Sprintf("%.1f", c.Validation.TotalTariff)
}

// entry shows one entry, checked.
func (p *competitionPages) entry(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	e, err := p.st.CompetitionEntry(r.Context(), c.ID, r.PathValue("id"))
	if err != nil {
		failed(w, r, err)
		return
	}
	shown, err := card(c.Competition, e.Entry, clubOf(e))
	if err != nil {
		failed(w, r, err)
		return
	}
	signoff := storedSignoff(c.Competition, e)
	if k := e.SignerKey(); k != "" {
		signoff.Link = personPath(adminPath(r.PathValue("token")), k)
	}
	shown.Signoff = signoff
	concerns, _, err := p.concernViews(r.Context(), r, c, adminPath(r.PathValue("token")))
	if err != nil {
		failed(w, r, err)
		return
	}
	var open []views.ConcernView
	resolved := 0
	for _, k := range concerns {
		switch {
		case !slices.Contains(k.Entries, e.ID):
		case !k.Open:
			resolved++
		default:
			k.Back, k.Query = e.ID, listQuery(r.URL.Query())
			open = append(open, k)
		}
	}
	// A concern answered at the top says so there.
	notice, said := r.URL.Query().Get("notice"), ""
	if r.URL.Query().Get("at") == "concerns" {
		notice, said = "", notice
	}
	render(w, r, views.CompetitionEntry(views.EntryDetail{
		Base: adminPath(r.PathValue("token")), Competition: summary(c, p.now()), Menu: p.menuFor(r, c, menuEntries),
		Card: shown, Sent: e.SentAt.In(local).Format("Monday 2 January, 15:04"),
		ID: e.ID, Checked: checkedText(e), Note: e.Note, VideoReview: e.VideoReview, VideoNote: e.VideoNote,
		Withdrawn: e.Withdrawn, ClubRemoved: clubRemovedText(e), PartnerGone: partnerGoneLine(e), Access: access(r), Notice: notice, LetIn: e.LetIn,
		Concerns: open, Resolved: resolved, Said: said,
		List: listQuery(r.URL.Query()),
	}))
}

// clubRemovedText says when the club removed an entry, by whom where its
// history knows, and whether after entries closed, e.g. "11 Nov, 14:02, by
// Club admin, after entries closed"; "" for one it hasn't.
func clubRemovedText(e store.Entry) string {
	if !e.ClubRemoved() {
		return ""
	}
	out := e.ClubRemovedAt.In(local).Format("2 Jan, 15:04")
	if e.ClubRemovedBy != "" {
		out += ", by " + e.ClubRemovedBy
	}
	if e.ClubRemovedLate {
		out += ", after entries closed"
	}
	return out
}

// takenBackText says when a club took an official's offer back, and by
// whom where its history knows, e.g. "11 Nov, 14:02, by Club admin".
func takenBackText(o store.Official) string {
	out := o.TakenBackAt.In(local).Format("2 Jan, 15:04")
	if o.TakenBackBy != "" {
		out += ", by " + o.TakenBackBy
	}
	return out
}

// checkedText says when an entry was marked checked, "" if it isn't.
func checkedText(e store.Entry) string {
	if !e.Checked() {
		return ""
	}
	return e.CheckedAt.In(local).Format("Monday 2 January, 15:04")
}

// reasonTo says who sees why an entry was removed or held.
func reasonTo(e store.Entry) string {
	switch {
	case e.Individual:
		return "the gymnast sees it"
	case e.RemovalTo == store.ToClub:
		return "the club sees it"
	case e.RemovalTo == store.ToMember:
		return "the gymnast sees it"
	}
	return "the club and gymnast see it"
}

// removeEntries removes (action=remove) or holds (action=hold) the entries
// ticked (entry: their ids), with a reason (note) for the club, the gymnast
// or both (to).
func (p *competitionPages) removeEntries(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil {
		badRequest(w, err)
		return
	}
	removal, done := store.Removed, "Removed %s."
	if r.FormValue("action") == "hold" {
		removal, done = store.Held, "Put %s on hold."
	}
	to := r.FormValue("to")
	if to != store.ToClub && to != store.ToMember {
		to = store.ToBoth
	}
	p.notify.changing(r.Context(), c)
	came := p.notify.watching(r.Context(), c, cameFree)
	n, err := p.st.RemoveEntries(r.Context(), c.ID, r.Form["entry"], removal, limitNote(r.FormValue("note")), to)
	if err != nil {
		failed(w, r, err)
		return
	}
	came(r.Context())
	notice := "Tick the entries to remove or hold first; nothing was changed."
	if n == 0 {
		noteRefused(w)
	} else {
		notice = fmt.Sprintf(done, views.Count(n, "entry", "entries")) + " They're listed at the end, to restore."
	}
	// Back to the list filtered as it was (the form carries its filters).
	seeOther(w, r, adminPath(r.PathValue("token"))+listQuery(r.URL.Query()), notice)
}

// restoreEntry puts a removed or held entry back in the competition.
func (p *competitionPages) restoreEntry(w http.ResponseWriter, r *http.Request) {
	c, ok := p.admin(w, r)
	if !ok {
		return
	}
	p.notify.changing(r.Context(), c)
	if err := p.st.RestoreEntry(r.Context(), c.ID, r.PathValue("id")); err != nil {
		failed(w, r, err)
		return
	}
	seeOther(w, r, adminPath(r.PathValue("token")), "Back in the competition.")
}
