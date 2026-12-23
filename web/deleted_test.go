package web

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"tariffCalculator/store"
)

// competitionRows are every row about any competition, as text by table, to
// see that nothing changed; without leaves out tables, or columns as
// "table.column".
func competitionRows(t *testing.T, s *testServer, without ...string) map[string][]string {
	t.Helper()
	return rowsOf(t, s, `m.name IN ('competitions', 'shared_ties') OR EXISTS (SELECT 1 FROM pragma_table_info(m.name) WHERE name = 'competition_id')`, without...)
}

// rowsOf are every row of the tables which (a condition on sqlite_master,
// m) picks, as competitionRows gives them.
func rowsOf(t *testing.T, s *testServer, which string, without ...string) map[string][]string {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+filepath.Join(s.dir, "tariff.db")+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT m.name FROM sqlite_master m WHERE m.type = 'table' AND (` + which + `)`)
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		tables = append(tables, n)
	}
	rows.Close()
	if len(tables) < 15 {
		t.Fatalf("too few tables: %v", tables)
	}
	out := map[string][]string{}
	for _, table := range tables {
		if slices.Contains(without, table) {
			continue
		}
		rows, err := db.Query(`SELECT * FROM ` + table)
		if err != nil {
			t.Fatal(err)
		}
		cols, _ := rows.Columns()
		for rows.Next() {
			vals, ptrs := make([]any, len(cols)), make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			line := ""
			for i, c := range cols {
				if !slices.Contains(without, table+"."+c) {
					line += fmt.Sprintf("%s=%v|", c, vals[i])
				}
			}
			out[table] = append(out[table], line)
		}
		rows.Close()
		slices.Sort(out[table])
	}
	return out
}

func sameCompetitionRows(t *testing.T, what string, before, after map[string][]string) {
	t.Helper()
	for table := range before {
		if !slices.Equal(before[table], after[table]) {
			t.Errorf("%s: %s changed", what, table)
			for i, line := range after[table] {
				if !slices.Contains(before[table], line) {
					t.Logf("now %d: %.600s", i, line)
				}
			}
		}
	}
	for table := range after {
		if _, ok := before[table]; !ok && len(after[table]) > 0 {
			t.Errorf("%s: %s has rows: %v", what, table, after[table])
		}
	}
}

// deleteIt deletes a competition from its organiser's link.
func deleteIt(t *testing.T, h http.Handler, admin string) {
	t.Helper()
	if to := redirected(t, h, admin+"/delete", url.Values{"confirm": {"delete"}}); to != admin {
		t.Fatalf("deleting goes to %s", to)
	}
}

// filledIn is a route's pattern with its {token} and other parts filled in.
func filledIn(pattern string, parts map[string]string) (method, path string) {
	method, path, _ = strings.Cut(pattern, " ")
	for k, v := range parts {
		path = strings.ReplaceAll(path, "{"+k+"}", v)
	}
	for strings.Contains(path, "{") { // any other id: there's no such thing
		a, b, _ := strings.Cut(path, "{")
		_, b, _ = strings.Cut(b, "}")
		path = a + "none" + b
	}
	return method, path
}

// anyForm answers most forms: what it's posted to would do something, if it
// were let.
func anyForm(more url.Values) url.Values {
	v := bucsEntry("Zoe New")
	for k, x := range map[string]string{"anyway": "1", "confirm": "delete", "on": "1", "name": "Zed", "kind": "cards", "text": "Hello", "which": "all", "signed": "1", "coach": "Ann",
		"what": "both", "why": "x", "opens": "now", "close": "1", "action": "publish", "channel": "email", "address": "ann@example.com", "topics": "cards", "note": "x", "to": "everyone"} {
		v.Set(k, x)
	}
	for k, x := range more {
		v[k] = x
	}
	return v
}

// Every admin route, for each kind of link, is closed while the competition
// is deleted: a page opened says so, a change is refused and changes
// nothing. Only the organiser's link puts it back.
func TestDeletedClosesEveryAdminRoute(t *testing.T) {
	s := newTestServer(t, atTime(inDublin(2030, 3, 3, 14, 5)))
	h := s.h
	admin := created(t, h, newCompetition())
	aClub(t, h, admin, "UCD", true, "Ann")
	c, err := s.st.CompetitionByAdmin(t.Context(), strings.TrimPrefix(admin, adminPath("")))
	if err != nil {
		t.Fatal(err)
	}
	club := aClub(t, h, admin, "Trinity", true, "Bea")
	member := club.members["Bea"]
	redirected(t, h, member+"/links", url.Values{"link": {"https://x" + admin}, "kind": {"organiser"}})
	links := map[string]string{store.LinkOrganiser: strings.TrimPrefix(admin, adminPath("")), "their own page": store.Via(strings.TrimPrefix(member, "/clubs/member/"), c.ID)}
	for kind := range linkKinds {
		_, token, err := s.st.AddLink(t.Context(), c.ID, "Helper "+kind, kind)
		if err != nil {
			t.Fatal(err)
		}
		links[kind] = token
	}
	deleteIt(t, h, admin)
	entries, err := s.st.Entries(t.Context(), c.ID)
	if err != nil || len(entries) != 2 {
		t.Fatalf("its entries are kept: %v %v", entries, err)
	}

	before := competitionRows(t, s)
	routes := 0
	for kind, token := range links {
		for _, pattern := range s.p.patterns {
			if !strings.Contains(pattern, " "+adminPrefix) {
				continue
			}
			organiser := kind == store.LinkOrganiser || kind == "their own page"
			if organiser && deletedRoutes[pattern] {
				continue // the two that work: below
			}
			routes++
			method, path := filledIn(pattern, map[string]string{"token": token, "id": entries[0].ID})
			var form url.Values
			if method == http.MethodPost {
				form = anyForm(url.Values{"entry": {entries[0].ID}})
			}
			rec := do(t, h, method, path, form)
			page := unescape(rec.Body.String())
			switch {
			case strings.Contains(page, "data-dead-link"):
				t.Errorf("%s, %s: the browser would forget the link", kind, pattern)
			case strings.Contains(page, "Zoe") || strings.Contains(page, "Bea"):
				t.Errorf("%s, %s: shows its people", kind, pattern)
			case kind == store.LinkScreen && method == http.MethodGet:
				if rec.Code != http.StatusOK || !strings.Contains(page, "This competition isn't showing") || !strings.Contains(page, "data-screen") || strings.Contains(page, "Student Open") {
					t.Errorf("the screen's link at %s: %d %s", pattern, rec.Code, page)
				}
			case rec.Code != http.StatusGone:
				t.Errorf("%s, %s: %d", kind, pattern, rec.Code)
			case method == http.MethodGet && (!strings.Contains(page, "Student Open is deleted") || !strings.Contains(page, "Sunday 3 March at 14:05") || !strings.Contains(page, "Sunday 17 March 2030")):
				t.Errorf("%s, %s: the page: %s", kind, pattern, page)
			case method == http.MethodGet && strings.Contains(page, ">Put it back</button>") != organiser:
				t.Errorf("%s, %s: only the organiser can put it back", kind, pattern)
			case method == http.MethodGet && strings.Contains(page, `action="`+adminPath(token)+`/ask-delete-now"`) != organiser:
				t.Errorf("%s, %s: only the organiser can ask for it to be deleted now", kind, pattern)
			}
		}
	}
	if routes < 300 {
		t.Errorf("only %d routes tried", routes)
	}
	sameCompetitionRows(t, "every admin route", before, competitionRows(t, s))

	// The organiser's tie, on a member's page, puts it back.
	via := adminPath(links["their own page"])
	if page := do(t, h, http.MethodGet, member, nil).Body.String(); !strings.Contains(page, "Organiser · Student Open (deleted)") {
		t.Error("the member's tabs mark it")
	}
	redirected(t, h, via+"/put-back", url.Values{})
	if rec := do(t, h, http.MethodGet, admin, nil); rec.Code != http.StatusOK {
		t.Errorf("back: %d", rec.Code)
	}
}

// Every page and change of everyone else's links about a deleted
// competition says it was deleted, and changes nothing; put back,
// everything is as it was.
func TestDeletedForEveryoneElse(t *testing.T) {
	s := newTestServer(t, inSandbox())
	ctx := context.Background()
	l, c, day := sandboxCopy(t, s)
	coachToken := strings.TrimPrefix(l.Coach.Link, "/clubs/coach/")
	coach, err := s.st.CoachByLink(ctx, coachToken)
	if err != nil {
		t.Fatal(err)
	}
	theirs, err := s.st.CoachEntries(ctx, coach)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(theirs, func(e store.MemberEntry) bool { return e.CompetitionID == c.ID })
	if i < 0 {
		t.Fatal("the coach sees no entry for it")
	}
	m, err := s.st.MemberByLink(ctx, strings.TrimPrefix(l.Member.Link, "/clubs/member/"))
	if err != nil {
		t.Fatal(err)
	}
	ownToken := strings.TrimPrefix(l.Own.Link, "/competitions/gymnast/")
	ind, err := s.st.IndividualByLink(ctx, ownToken)
	if err != nil {
		t.Fatal(err)
	}
	own, err := s.st.IndividualEntries(ctx, ind.PersonID)
	if err != nil {
		t.Fatal(err)
	}
	i2 := slices.IndexFunc(own, func(e store.Entry) bool { return e.CompetitionID == c.ID })
	if i2 < 0 {
		t.Fatal("the gymnast on their own isn't in it")
	}
	entryToken := store.Via(ownToken, own[i2].ID)
	tokens := map[string]string{
		"/competitions/club/{token}": c.ClubLink, "/competitions/enter/{token}": c.IndividualLink, "/competitions/entry/{token}": entryToken,
		"/competitions/gymnast/{token}/competitions/{id}": ownToken,
		"/clubs/admin/{token}":                            strings.TrimPrefix(l.CompSec.Link, "/clubs/admin/"),
		"/clubs/coach/{token}":                            coachToken, "/clubs/member/{token}": strings.TrimPrefix(l.Member.Link, "/clubs/member/"),
	}
	before := competitionRows(t, s, "competitions.put_back_at", "competition_log")
	deleteIt(t, s.h, l.Open.Organiser)
	gone, err := s.st.CompetitionEvenDeleted(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	during := competitionRows(t, s)
	tried := 0
	for _, pattern := range s.p.patterns {
		var token string
		for root, tok := range tokens {
			if _, path, _ := strings.Cut(pattern, " "); strings.HasPrefix(path, root) && (!strings.HasPrefix(root, "/clubs/") || strings.Contains(path, "/competitions/{id}")) {
				token = tok
			}
		}
		// A new club is still made from a deleted competition's club link, and
		// its page says it wasn't entered (TestNewClubFromACompetition).
		if token == "" || pattern == "POST /competitions/club/{token}/new" {
			continue
		}
		member := m.ID
		if strings.Contains(pattern, "/clubs/coach/") {
			member = theirs[i].MemberID
		}
		tried++
		method, path := filledIn(pattern, map[string]string{"token": token, "id": c.ID, "member": member})
		var form url.Values
		if method == http.MethodPost {
			form = anyForm(url.Values{"member": {member}, "coach": {coach.ID}, "discipline": {theirs[i].Discipline}, "clubAdmin": {l.CompSec.Link}})
			if !strings.Contains(pattern, "/clubs/coach/") {
				form.Set("discipline", "")
			}
		} else if strings.Contains(pattern, "/clubs/coach/") {
			path += "?discipline=" + theirs[i].Discipline
		}
		rec := do(t, s.h, method, path, form)
		page := unescape(rec.Body.String())
		if strings.HasSuffix(pattern, ".ics") {
			if rec.Code != http.StatusOK || !strings.Contains(page, "SUMMARY:Deleted: ") || strings.Count(page, "BEGIN:VEVENT") != 1 {
				t.Errorf("%s: %d %s", pattern, rec.Code, page)
			}
			continue
		}
		if (strings.HasSuffix(pattern, "/enter-member") || strings.HasSuffix(pattern, "/add-offer")) && rec.Code == http.StatusSeeOther {
			continue // they only go on to another page, which says so
		}
		want := deletedText(gone)
		if rec.Code != http.StatusGone || !strings.Contains(page, want) || strings.Contains(page, "data-dead-link") || strings.Contains(page, "Put it back") {
			t.Errorf("%s: %d, want %q: %.300s", pattern, rec.Code, want, page[max(0, strings.Index(page, "<h1")):])
		}
	}
	if tried < 40 {
		t.Errorf("only %d routes tried", tried)
	}
	sameCompetitionRows(t, "every other route", during, competitionRows(t, s))

	// A sign-off link is by an entry.
	signoff := l.OwnSignoff
	if e, err := s.st.EntryBySignoffLink(ctx, strings.TrimPrefix(signoff, "/competitions/signoff/")); err == nil && e.CompetitionID == c.ID {
		if rec := do(t, s.h, http.MethodPost, signoff, url.Values{"coach": {"Ann"}, "signed": {"1"}}); rec.Code != http.StatusGone {
			t.Errorf("signing off: %d", rec.Code)
		}
	} else {
		t.Errorf("the sign-off link is for it: %v", err)
	}
	sameCompetitionRows(t, "signing off", during, competitionRows(t, s))

	// The lists keep its line, marked; pages that sum up a person's
	// competitions still work.
	for _, path := range []string{l.CompSec.Link, l.Member.Link, l.Coach.Link, l.Own.Link} {
		rec := do(t, s.h, http.MethodGet, path, nil)
		page := unescape(rec.Body.String())
		if rec.Code != http.StatusOK || !strings.Contains(page, c.Name) || !strings.Contains(page, "by its organiser, who can put it back until "+deletedDay(gone.GoneAt())) {
			t.Errorf("%s: %d: its line, marked deleted", path, rec.Code)
		}
	}
	for _, path := range []string{l.CompSec.Link + "/members", l.CompSec.Link + "/coaches", l.CompSec.Link + "/settings", l.Coach.Link + "/gymnasts/" + theirs[i].MemberID,
		l.Member.Link + "/details", l.CompSec.Link + "/competitions/" + day.ID} {
		if rec := do(t, s.h, http.MethodGet, path, nil); rec.Code != http.StatusOK {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
	members, _ := s.st.Members(ctx, m.ClubID)
	other := members[slices.IndexFunc(members, func(o store.Member) bool { return o.ID != m.ID })] // the start page's own can't be removed
	if rec := do(t, s.h, http.MethodPost, l.CompSec.Link+"/members/"+other.ID+"/remove", url.Values{}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Remove ") {
		t.Errorf("removing a member asks as usual: %d", rec.Code)
	}

	redirected(t, s.h, l.Open.Organiser+"/put-back", url.Values{})
	sameCompetitionRows(t, "putting back", before, competitionRows(t, s, "competitions.put_back_at", "competition_log"))
	if rec := do(t, s.h, http.MethodGet, l.Member.Link+"/competitions/"+c.ID, nil); rec.Code != http.StatusOK {
		t.Errorf("the member's page is back: %d", rec.Code)
	}
}

// Someone with a grudge and the organiser's link replaces it, deletes the
// competition and asks for it to be deleted now. Nothing is lost: the
// maintainer hears, and gives the organiser a new link, which puts it back.
func TestDeletedByABadActor(t *testing.T) {
	s := newTestServer(t, atTime(inDublin(2030, 3, 3, 14, 5)))
	sent := make(emailCatcher, 10)
	h, site := s.h, maintainerLink(t, s)
	admin := created(t, h, newCompetition())
	aClub(t, h, admin, "UCD", true, "Ann")
	c, _ := s.st.CompetitionByAdmin(t.Context(), strings.TrimPrefix(admin, adminPath("")))
	quiet := []string{"replaced_links", "competitions.admin_hash", "competitions.put_back_at", "competition_log"}
	before := competitionRows(t, s, quiet...)
	s.p.notify.mail, s.p.notify.base, s.p.feedbackTo = sent, "https://tariff.example", "maintainer@example.com"

	stolen := withoutQuery(redirected(t, h, admin+"/replace-link", url.Values{"anyway": {"1"}}))
	stolen = strings.TrimSuffix(stolen, "/settings")
	if e := <-sent; e.subject != "Admin link replaced: Student Open" || strings.Contains(e.body, "/competitions/admin/") {
		t.Errorf("told of the link first: %+v", e)
	}
	deleteIt(t, h, stolen)
	e := <-sent
	for _, want := range []string{"Someone deleted a competition on the live site.", "Competition: Student Open", "Deleted: Sun 3 March 2030, 14:05, with the organiser's link", "Deleted for good: Sun 17 March 2030"} {
		if !strings.Contains(e.body, want) {
			t.Errorf("the email says %q: %s", want, e.body)
		}
	}
	if e.to != "maintainer@example.com" || e.subject != "Competition deleted: Student Open" || strings.Contains(e.body, strings.TrimPrefix(stolen, adminPath(""))) {
		t.Errorf("the email: %+v", e)
	}
	if to := redirected(t, h, stolen+"/ask-delete-now", url.Values{"why": {"  "}}); !strings.Contains(to, "Say+why") {
		t.Errorf("a reason is needed: %s", to)
	}
	if to := redirected(t, h, stolen+"/ask-delete-now", url.Values{"why": {strings.Repeat("a", maxWhyDelete+1)}}); !strings.Contains(to, "Say+why") {
		t.Errorf("up to %d characters: %s", maxWhyDelete, to)
	}
	site1 := do(t, h, http.MethodGet, site, nil).Body.String()
	if !strings.Contains(site1, "Deleted competitions") || strings.Contains(site1, "Delete it now") {
		t.Error("listed, with no Delete it now before it's asked for")
	}
	if rec := do(t, h, http.MethodPost, site+"/deleted/"+c.ID+"/delete", url.Values{"anyway": {"1"}}); rec.Code != http.StatusConflict {
		t.Errorf("nobody asked: %d", rec.Code)
	}
	redirected(t, h, stolen+"/ask-delete-now", url.Values{"why": {"See https://evil.example <b>now</b>"}})
	if e := <-sent; e.subject != "Asked to delete now: Student Open" || strings.Contains(e.body, "evil") || !strings.Contains(e.body, "Check with the organiser first") {
		t.Errorf("the email: %+v", e)
	}
	if page := do(t, h, http.MethodGet, stolen, nil).Body.String(); !strings.Contains(page, "Asked for it to be deleted now</strong> on Sunday 3 March at 14:05") || strings.Contains(page, "<textarea") {
		t.Errorf("the page says it's been asked: %s", page)
	}
	page := unescape(do(t, h, http.MethodGet, site, nil).Body.String())
	for _, want := range []string{"See https://evil.example", "Check with the organiser first, using contact details you already have", "Delete it now", "1 entry", "Goes for good Sun 17 Mar"} {
		if !strings.Contains(page, want) {
			t.Errorf("the maintainer's page says %q", want)
		}
	}
	if rec := do(t, h, http.MethodPost, site+"/deleted/"+c.ID+"/delete", url.Values{}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Delete Student Open now?") {
		t.Errorf("asking first: %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, "/site/nope/deleted/"+c.ID+"/put-back", url.Values{}); rec.Code != http.StatusNotFound {
		t.Errorf("only by the maintainer's link: %d", rec.Code)
	}

	// The maintainer makes the organiser a new link (new-admin-link).
	fresh, err := s.st.ReplaceCompetitionAdmin(t.Context(), c.ID, "with the organiser's link")
	if err != nil {
		t.Fatal(err)
	}
	if rec := do(t, h, http.MethodPost, stolen+"/put-back", url.Values{}); rec.Code != http.StatusGone || !strings.Contains(rec.Body.String(), "This link was replaced") {
		t.Errorf("the stolen link is dead: %d", rec.Code)
	}
	redirected(t, h, adminPath(fresh)+"/put-back", url.Values{})
	sameCompetitionRows(t, "after it all", before, competitionRows(t, s, quiet...))
	if page := unescape(do(t, h, http.MethodGet, adminPath(fresh), nil).Body.String()); !strings.Contains(page, "This competition was deleted, and put back on 3 March. If you didn't delete it yourself") || !strings.Contains(page, `href="`+adminPath(fresh)+`/settings#admin-link"`) {
		t.Error("the organiser is told to replace the link")
	}
	for _, what := range []string{"Deleted the competition", "Asked for it to be deleted now", "Put the competition back"} {
		if !historyHas(t, h, adminPath(fresh), "Organiser", what) {
			t.Errorf("the history has %q", what)
		}
	}
	if page := do(t, h, http.MethodGet, site, nil).Body.String(); strings.Contains(page, "Deleted competitions") {
		t.Error("the maintainer's part goes when there are none")
	}
	if rec := do(t, h, http.MethodPost, site+"/deleted/"+c.ID+"/delete", url.Values{"anyway": {"1"}}); rec.Code != http.StatusConflict {
		t.Errorf("put back, it can't be deleted: %d", rec.Code)
	}
	s.clock.set(inDublin(2030, 3, 18, 0, 0))
	if page := do(t, h, http.MethodGet, adminPath(fresh), nil).Body.String(); strings.Contains(page, "put back on") {
		t.Error("the notice goes in the end")
	}
}

// The maintainer puts a competition back, or deletes one for good that was
// asked for.
func TestMaintainerAndDeleted(t *testing.T) {
	s := newTestServer(t, atTime(inDublin(2030, 3, 3, 14, 5)))
	h, site := s.h, maintainerLink(t, s)
	admin := created(t, h, newCompetition())
	c, _ := s.st.CompetitionByAdmin(t.Context(), strings.TrimPrefix(admin, adminPath("")))
	deleteIt(t, h, admin)
	redirected(t, h, site+"/deleted/"+c.ID+"/put-back", url.Values{})
	if !historyHas(t, h, admin, "Maintainer", "Put the competition back") {
		t.Error("the history says the maintainer did")
	}
	if rec := do(t, h, http.MethodPost, site+"/deleted/"+c.ID+"/put-back", url.Values{}); rec.Code != http.StatusConflict {
		t.Errorf("once: %d", rec.Code)
	}
	// Tapped again once it's back, or asked about: nothing.
	if to := redirected(t, h, admin+"/put-back", url.Values{}); !strings.Contains(to, "isn%27t+deleted") {
		t.Errorf("not deleted: %s", to)
	}
	if to := redirected(t, h, admin+"/ask-delete-now", url.Values{"why": {"x"}}); !strings.Contains(to, "isn%27t+deleted") {
		t.Errorf("not deleted: %s", to)
	}

	deleteIt(t, h, admin)
	redirected(t, h, admin+"/ask-delete-now", url.Values{"why": {"A test"}})
	redirected(t, h, site+"/deleted/"+c.ID+"/delete", url.Values{"anyway": {"1"}})
	if rec := do(t, h, http.MethodGet, admin, nil); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "data-dead-link") {
		t.Errorf("gone, and the browser forgets the link: %d", rec.Code)
	}
}

// Deleting and putting back over and over can't fill the maintainer's inbox.
func TestDeletedEmailsLimited(t *testing.T) {
	s := newTestServer(t, atTime(inDublin(2030, 3, 3, 14, 5)), withMail())
	admin := created(t, s.h, newCompetition())
	s.p.feedbackTo = "maintainer@example.com"
	for range maxDeletedEmails + 3 {
		deleteIt(t, s.h, admin)
		redirected(t, s.h, admin+"/put-back", url.Values{})
	}
	if len(s.mail.sent) != maxDeletedEmails {
		t.Errorf("%d emails, want %d", len(s.mail.sent), maxDeletedEmails)
	}
}

// Changes waiting to be told, and emails waiting to go, stay unsent while
// it's deleted; the page's kept facts aren't shown either.
func TestDeletedTellsNobody(t *testing.T) {
	s := newTestServer(t, atTime(inDublin(2030, 3, 3, 9, 0)), withMail())
	admin, cID, clubID := deskCompetition(t, s)
	subscribe(t, s.st, cID, clubID, store.ByEmail, []string{"a@example.com"})
	do(t, s.h, http.MethodGet, admin+"/day", nil) // kept facts
	s.mail.sent = nil
	if err := s.st.AddDeliveries(t.Context(), store.Round{CompetitionID: cID, Kind: store.RoundChanges}, []store.Delivery{{Kind: store.DeliverEmail, CompetitionID: cID, Address: "a@example.com", Subject: "Late", Body: "x"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.st.MarkDeleted(t.Context(), cID, "x"); err != nil {
		t.Fatal(err)
	}
	s.p.notify.send.kick()
	tellDue(s.p)
	if len(s.mail.sent) != 0 {
		t.Errorf("sent while deleted: %+v", s.mail.sent)
	}
	if _, err := s.p.factsOf(t.Context(), cID); err == nil {
		t.Error("the kept facts of a deleted competition are given")
	}
	redirected(t, s.h, admin+"/put-back", url.Values{})
	if len(s.mail.sent) != 1 || s.mail.sent[0].subject != "Late" {
		t.Errorf("put back at once, it goes: %+v", s.mail.sent)
	}
}

// In the sandbox a deleted competition emails nobody, and the day starting
// again, a reset and expiry work as they do.
func TestSandboxDeleted(t *testing.T) {
	s := newTestServer(t, inSandbox())
	l, _, day := sandboxCopy(t, s)
	mail := &fakeMailer{}
	s.p.notify.mail, s.p.feedbackTo = mail, "maintainer@example.com"
	deleteIt(t, s.h, l.Day.Organiser)
	deleteIt(t, s.h, l.Open.Organiser)
	s.p.notify.send.flush()
	if len(mail.sent) > 0 {
		t.Errorf("the sandbox emailed: %+v", mail.sent)
	}
	if rec := do(t, s.h, http.MethodGet, maintainerLink(t, s), nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Deleted competitions") {
		t.Errorf("listed on its own maintainer's page: %d", rec.Code)
	}
	now := s.p.now()
	if did, err := s.p.restartDay(t.Context(), now, false); did || err != nil {
		t.Errorf("its days aren't over: %v %v", did, err)
	}
	if did, err := s.p.restartDay(t.Context(), now, true); !did || err != nil {
		t.Errorf("starting the day again: %v %v", did, err)
	}
	if _, err := s.st.Competition(t.Context(), day.ID); err != nil {
		t.Errorf("it's back: %v", err)
	}
	if _, err := s.p.resetSandbox(t.Context()); err != nil {
		t.Errorf("resetting: %v", err)
	}
	if left, err := s.st.DeletedCompetitions(t.Context()); err != nil || len(left) != 0 {
		t.Errorf("a reset takes them: %v %v", left, err)
	}
}

// A pair's partner is told by the partner link; their own pages, which show
// the pairs they're in, leave a deleted competition's out and still open.
func TestDeletedPair(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, eventsCompetition())
	ucd := aClub(t, h, admin, "UCD", false, "A")
	dcu := aClub(t, h, admin, "DCU", false, "B")
	a, b := ucd.members["A"], dcu.members["B"]
	redirected(t, h, formAction(t, memberCompetitionPage(t, h, a), a+"/competitions/"), url.Values{"discipline": {"synchro"}, "level": {"BUCS L3"}, "partnerName": {"B"}, "partnerClub": {"DCU"},
		"ex1Option": {"builtin:bucs-l3-option-1"}, "ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary}})
	partner := pathIn(t, memberCompetitionPage(t, h, a), "/competitions/partner/")
	deleteIt(t, h, admin)
	for _, form := range []url.Values{nil, {"link": {"http://example.com" + b}}} {
		method := http.MethodGet
		if form != nil {
			method = http.MethodPost
		}
		if rec := do(t, h, method, partner, form); rec.Code != http.StatusGone || !strings.Contains(rec.Body.String(), "was deleted by its organiser") {
			t.Errorf("%s the partner link: %d", method, rec.Code)
		}
	}
	redirected(t, h, admin+"/put-back", url.Values{})
	redirected(t, h, partner, url.Values{"link": {"http://example.com" + b}})
	deleteIt(t, h, admin)
	for who, path := range map[string]string{"B": b, "B's club": dcu.page + "/members"} {
		if rec := do(t, h, http.MethodGet, path, nil); rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "Synchro as a partner") {
			t.Errorf("%s's page: %d", who, rec.Code)
		}
	}
	redirected(t, h, admin+"/put-back", url.Values{})
	if page := do(t, h, http.MethodGet, b, nil).Body.String(); !strings.Contains(page, "Synchro as a partner") {
		t.Error("the pair is back")
	}
}

// An email's own link stops it whatever happened to the competition.
func TestDeletedEmailsCanBeStopped(t *testing.T) {
	s := newTestServer(t, atTime(inDublin(2030, 3, 3, 9, 0)), withMail())
	admin, cID, _ := deskCompetition(t, s)
	_, token, err := s.st.Subscribe(t.Context(), store.Subscription{CompetitionID: cID, Kind: store.NotifyMember, OwnerID: "m1", Channel: store.ByEmail, Address: "ann@example.com", Topics: []string{store.AboutCards}})
	if err != nil {
		t.Fatal(err)
	}
	deleteIt(t, s.h, admin)
	if rec := do(t, s.h, http.MethodGet, "/notify/confirm/"+token, nil); rec.Code != http.StatusGone {
		t.Errorf("confirming: %d", rec.Code)
	}
	if rec := do(t, s.h, http.MethodPost, "/notify/off/"+token, url.Values{}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "No more emails") {
		t.Errorf("stopping: %d", rec.Code)
	}
}
