package web

import (
	"context"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"

	"tariffCalculator/store"
)

// everyTable picks every table for rowsOf.
const everyTable = `m.name NOT LIKE 'sqlite_%'`

// deleteClubPage deletes a club from its club admin link.
func deleteClubPage(t *testing.T, h http.Handler, club string) {
	t.Helper()
	if to := redirected(t, h, club+"/delete", url.Values{"confirm": {"delete"}}); to != club {
		t.Fatalf("deleting goes to %s", to)
	}
}

func clubAt2030(t *testing.T, opts ...serverOption) (s *testServer, admin string, ucd testClub, club store.Club) {
	t.Helper()
	s = newTestServer(t, append([]serverOption{atTime(inDublin(2030, 3, 3, 14, 5))}, opts...)...)
	admin = created(t, s.h, newCompetition())
	ucd = aClub(t, s.h, admin, "UCD", true, "Ann", "Bea")
	club, err := s.st.ClubByAdmin(t.Context(), strings.TrimPrefix(ucd.page, clubPath("")))
	if err != nil {
		t.Fatal(err)
	}
	return s, admin, ucd, club
}

// Every route of a club, by each of its links, is closed while it's deleted
// and changes nothing; what it sent stays in the competition. Only the club
// admin's link puts it back, as it was.
func TestDeletedClubClosesEveryRoute(t *testing.T) {
	s, admin, ucd, club := clubAt2030(t)
	h, ctx := s.h, t.Context()
	role := clubTestRole(t, s, ucd.page, "Treasurer", "Tom", store.ClubMembers, store.ClubSettings)
	_, coachLink, err := s.st.CreateCoach(ctx, club.ID, "Cathy")
	if err != nil {
		t.Fatal(err)
	}
	members, err := s.st.Members(ctx, club.ID)
	if err != nil {
		t.Fatal(err)
	}
	comps, _ := s.st.ClubCompetitions(ctx, club.ID)
	tokens := map[string]string{
		"/clubs/member/{token}": strings.TrimPrefix(ucd.members["Ann"], memberPath("")),
		"/clubs/coach/{token}":  coachLink,
		"/clubs/join/{token}":   club.JoinLink,
	}
	links := map[string]string{"the club admin": strings.TrimPrefix(ucd.page, clubPath("")), "a role's link": strings.TrimPrefix(role, clubPath(""))}
	before := rowsOf(t, s, everyTable, "clubs.put_back_at", "clubs.last_used", "club_log", "competition_log")
	deleteClubPage(t, h, ucd.page)
	during := rowsOf(t, s, everyTable, "clubs.last_used")
	gone, err := s.st.ClubByID(ctx, club.ID)
	if err != nil || !gone.Deleted() || gone.DeletedBy != "the club admin's link" {
		t.Fatalf("%v: %+v", err, gone)
	}

	tried := 0
	closed := func(pattern, who, token string) {
		tried++
		method, path := filledIn(pattern, map[string]string{"token": token, "id": comps[0].ID, "member": members[0].ID})
		var form url.Values
		if method == http.MethodPost {
			form = anyForm(url.Values{"member": {members[0].ID}, "clubAdmin": {ucd.page}})
		}
		rec := do(t, h, method, path, form)
		page := unescape(rec.Body.String())
		if rec.Code != http.StatusGone || strings.Contains(page, "data-dead-link") {
			t.Errorf("%s, %s: %d: %.200s", pattern, who, rec.Code, page[max(0, strings.Index(page, "<h1")):])
		}
		if back := strings.Contains(page, "Put it back</button>"); back != (who == "the club admin" && method == http.MethodGet) {
			t.Errorf("%s, %s: puts it back: %v", pattern, who, back)
		}
	}
	for _, pattern := range s.p.patterns {
		_, path, _ := strings.Cut(pattern, " ")
		if strings.HasPrefix(path, "/clubs/admin/{token}") {
			for who, token := range links {
				if who != "the club admin" || !deletedClubRoutes[pattern] {
					closed(pattern, who, token)
				}
			}
		}
		for root, token := range tokens {
			if strings.HasPrefix(path, root) {
				closed(pattern, "its own", token)
			}
		}
	}
	if tried < 120 {
		t.Errorf("only %d tried", tried)
	}
	sameCompetitionRows(t, "every route", during, rowsOf(t, s, everyTable, "clubs.last_used"))

	for path, want := range map[string]string{
		ucd.page:           "Everything in it is kept until <strong>Sunday 17 March 2030</strong>",
		role:               "the club admin can put it back",
		ucd.members["Ann"]: "UCD was deleted by its club admin on 3 March. If that's a mistake, tell them: they can put it back until 17 March.",
		admin:              "UCD, by its club admin on 3 March. It can be put back until 17 March",
		admin + "/history": "Deleted the club: what it sent stays in until 17 March",
	} {
		if page := unescape(do(t, h, http.MethodGet, path, nil).Body.String()); !strings.Contains(page, want) {
			t.Errorf("%s says %q: %s", path, want, page[max(0, strings.Index(page, "<h1")):])
		}
	}

	if to := redirected(t, h, ucd.page+"/put-back", url.Values{}); !strings.Contains(to, "UCD+is+back") {
		t.Errorf("put back: %s", to)
	}
	sameCompetitionRows(t, "put back", before, rowsOf(t, s, everyTable, "clubs.put_back_at", "clubs.last_used", "club_log", "competition_log"))
	for _, path := range slices.Concat(slices.Collect(maps.Values(ucd.members)), []string{ucd.page, role, coachPath(coachLink), "/clubs/join/" + club.JoinLink}) {
		if rec := do(t, h, http.MethodGet, path, nil); rec.Code != http.StatusOK {
			t.Errorf("%s after: %d", path, rec.Code)
		}
	}
	if page := do(t, h, http.MethodGet, ucd.page, nil).Body.String(); !strings.Contains(page, "This club was deleted, and put back on") || !strings.Contains(page, `/settings#admin-link"`) {
		t.Error("its admin is told how to stop it happening again")
	}
	if page := do(t, h, http.MethodGet, ucd.page+"/settings", nil).Body.String(); !strings.Contains(page, `id="admin-link"`) {
		t.Error("the notice's link goes to the row that replaces it")
	}
	if page := do(t, h, http.MethodGet, role, nil).Body.String(); strings.Contains(page, "This club was deleted") {
		t.Error("a role can't replace the link, so isn't told to")
	}
	if page := unescape(do(t, h, http.MethodGet, ucd.page+"/settings", nil).Body.String()); !strings.Contains(page, describeClubDeleted) || !strings.Contains(page, describeClubPutBack) {
		t.Error("the club's history says both")
	}
	if rec := do(t, h, http.MethodPost, ucd.page+"/put-back", url.Values{}); rec.Code != http.StatusSeeOther || !strings.Contains(rec.Header().Get("Location"), "isn%27t+deleted") {
		t.Errorf("twice: %d %s", rec.Code, rec.Header().Get("Location"))
	}
}

// A deleted club goes for good once it can no longer be put back, not
// before: what it sent is then marked removed, from the day it was deleted.
func TestDeletedClubExpires(t *testing.T) {
	s, admin, ucd, club := clubAt2030(t)
	ctx := t.Context()
	deleteClubPage(t, s.h, ucd.page)
	c, _ := s.st.CompetitionByAdmin(ctx, strings.TrimPrefix(admin, adminPath("")))
	entered := func() (in, removed int) {
		entries, err := s.st.Entries(ctx, c.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if e.Withdrawn && e.ClubRemoved() {
				removed++
			} else {
				in++
			}
		}
		return in, removed
	}
	s.clock.set(inDublin(2030, 3, 17, 14, 4))
	s.p.expireOnce(s.p.now())
	if in, removed := entered(); in != 2 || removed != 0 {
		t.Errorf("a minute early: %d in, %d removed", in, removed)
	}
	if rec := do(t, s.h, http.MethodGet, ucd.page, nil); rec.Code != http.StatusGone {
		t.Errorf("still there to put back: %d", rec.Code)
	}
	s.clock.set(inDublin(2030, 3, 17, 14, 5))
	s.p.expireOnce(s.p.now())
	if in, removed := entered(); in != 0 || removed != 2 {
		t.Errorf("gone: %d in, %d removed", in, removed)
	}
	if _, err := s.st.ClubByID(ctx, club.ID); err == nil {
		t.Error("the club is gone")
	}
	if rec := do(t, s.h, http.MethodGet, ucd.page, nil); rec.Code != http.StatusNotFound {
		t.Errorf("its link leads nowhere: %d", rec.Code)
	}
}

// Someone with the club admin link who replaces it, deletes the club and
// asks for it to go now destroys nothing: the maintainer hears of each, and
// puts it back.
func TestClubDeletedByABadActor(t *testing.T) {
	s, _, ucd, club := clubAt2030(t)
	h, site := s.h, maintainerLink(t, s)
	sent := make(emailCatcher, 10)
	s.p.notify.mail, s.p.notify.base, s.p.feedbackTo = sent, "https://tariff.example", "maintainer@example.com"
	stolen := strings.TrimSuffix(withoutQuery(redirected(t, h, ucd.page+"/replace-link", url.Values{"anyway": {"1"}})), "/settings")
	if e := <-sent; e.subject != "Admin link replaced: UCD" || !strings.Contains(e.body, "new-admin-link club "+club.ID) || strings.Contains(e.body, strings.TrimPrefix(stolen, clubPath(""))) {
		t.Errorf("of the link: %+v", e)
	}
	deleteClubPage(t, h, stolen)
	if e := <-sent; e.subject != "Club deleted: UCD" || !strings.Contains(e.body, "Deleted for good: Sun 17 March 2030") || strings.Contains(e.body, "Its day") {
		t.Errorf("of the club: %+v", e)
	}
	if rec := do(t, h, http.MethodPost, site+"/deleted-clubs/"+club.ID+"/delete", url.Values{"anyway": {"1"}}); rec.Code != http.StatusConflict {
		t.Errorf("nobody asked: %d", rec.Code)
	}
	redirected(t, h, stolen+"/ask-delete-now", url.Values{"why": {"See https://evil.example"}})
	if e := <-sent; e.subject != "Asked to delete now: UCD" || strings.Contains(e.body, "evil") || !strings.Contains(e.body, "Check with the club first") {
		t.Errorf("of asking: %+v", e)
	}
	page := unescape(do(t, h, http.MethodGet, site, nil).Body.String())
	for _, want := range []string{"Deleted competitions and clubs", "2 members", "See https://evil.example", "Check with the club first", "Delete it now"} {
		if !strings.Contains(page, want) {
			t.Errorf("the maintainer's page says %q", want)
		}
	}
	if rec := do(t, h, http.MethodPost, site+"/deleted-clubs/"+club.ID+"/delete", url.Values{}); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Delete UCD now?") {
		t.Errorf("asking first: %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, "/site/nope/deleted-clubs/"+club.ID+"/put-back", url.Values{}); rec.Code != http.StatusNotFound {
		t.Errorf("only by the maintainer's link: %d", rec.Code)
	}
	redirected(t, h, site+"/deleted-clubs/"+club.ID+"/put-back", url.Values{})
	if rec := do(t, h, http.MethodGet, ucd.members["Ann"], nil); rec.Code != http.StatusOK {
		t.Errorf("back: %d", rec.Code)
	}

	// Really asked for, and checked: it goes, with what it sent marked.
	deleteClubPage(t, h, stolen)
	redirected(t, h, stolen+"/ask-delete-now", url.Values{"why": {"Folded"}})
	redirected(t, h, site+"/deleted-clubs/"+club.ID+"/delete", url.Values{"anyway": {"1"}})
	if _, err := s.st.ClubByID(t.Context(), club.ID); err == nil {
		t.Error("deleted for good")
	}
	if rec := do(t, h, http.MethodPost, site+"/deleted-clubs/"+club.ID+"/put-back", url.Values{}); rec.Code != http.StatusConflict {
		t.Errorf("gone already: %d", rec.Code)
	}
}

// --- A replaced admin link ---

func TestReplacedLinkSaysSo(t *testing.T) {
	s, admin, ucd, club := clubAt2030(t)
	h, site := s.h, maintainerLink(t, s)
	c, _ := s.st.CompetitionByAdmin(t.Context(), strings.TrimPrefix(admin, adminPath("")))
	redirected(t, h, admin+"/replace-link", url.Values{"anyway": {"1"}})
	redirected(t, h, ucd.page+"/replace-link", url.Values{"anyway": {"1"}})
	before := rowsOf(t, s, everyTable)

	for path, want := range map[string]string{admin: "It was the admin link for <strong>Student Open</strong>. It was replaced on Sunday 3 March at 14:05, with the organiser's link, so it no longer opens the competition.",
		ucd.page: "It was the admin link for <strong>UCD</strong>. It was replaced on Sunday 3 March at 14:05, with the club admin's link, so it no longer opens the club."} {
		for _, at := range []string{path, path + "/settings"} {
			rec := do(t, h, http.MethodGet, at, nil)
			page := unescape(rec.Body.String())
			if rec.Code != http.StatusGone || !strings.Contains(page, want) || strings.Contains(page, "data-dead-link") || !strings.Contains(page, `action="`+path+lockedOutRoute+`"`) {
				t.Errorf("%s: %d: %s", at, rec.Code, page[max(0, strings.Index(page, "<h1")):])
			}
			for _, not := range []string{"Ann", "Bea", c.ID, club.ID} {
				if strings.Contains(strings.ReplaceAll(page, path, ""), not) {
					t.Errorf("%s gives away %q", at, not)
				}
			}
		}
		if rec := do(t, h, http.MethodPost, path+"/delete", url.Values{"confirm": {"delete"}}); rec.Code != http.StatusGone || !strings.Contains(rec.Body.String(), "Nothing was changed") {
			t.Errorf("%s/delete: %d", path, rec.Code)
		}
	}
	sameCompetitionRows(t, "the old links", before, rowsOf(t, s, everyTable))

	// Saying they're locked out needs what happened and how to reach them.
	if rec := do(t, h, http.MethodPost, admin+lockedOutRoute, url.Values{"text": {"Someone took it"}}); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), ">Someone took it</textarea>") {
		t.Errorf("no way to reach them: %d", rec.Code)
	}
	sent := make(emailCatcher, 10)
	s.p.notify.mail, s.p.notify.base, s.p.feedbackTo = sent, "https://tariff.example", "maintainer@example.com"
	rec := do(t, h, http.MethodPost, admin+lockedOutRoute, url.Values{"text": {"Someone took it: https://evil.example"}, "reply": {"Ann\n0851234567"}})
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Whoever runs the app has been told.") || strings.Contains(rec.Body.String(), "<textarea") {
		t.Errorf("told: %d %s", rec.Code, rec.Body)
	}
	if e := <-sent; e.subject != "Locked out: Student Open" || strings.Contains(e.body, "evil") || strings.Contains(e.body, "085") || !strings.Contains(e.body, "new-admin-link competition "+c.ID) {
		t.Errorf("the email: %+v", e)
	}
	list, err := s.st.AllSiteFeedback(t.Context())
	if err != nil || len(list) != 1 || list[0].ReplyTo != "Ann 0851234567" || list[0].CompetitionID != c.ID || !strings.HasPrefix(list[0].Role, "Locked out: has the competition's old admin link") {
		t.Errorf("%v: kept as feedback: %+v", err, list)
	}
	page := unescape(do(t, h, http.MethodGet, site, nil).Body.String())
	for _, want := range []string{"Someone took it", "Admin links replaced", "2 links in the last 90 days", "new-admin-link competition " + c.ID, "new-admin-link club " + club.ID} {
		if !strings.Contains(page, want) {
			t.Errorf("the maintainer's page says %q", want)
		}
	}

	// Replaced from the server, it says so; a link that works, or never was
	// one, isn't a replaced one.
	fresh, err := s.st.ReplaceCompetitionAdmin(t.Context(), c.ID, ByMaintainer)
	if err != nil {
		t.Fatal(err)
	}
	if rec := do(t, h, http.MethodPost, adminPath(fresh)+lockedOutRoute, url.Values{"text": {"x"}, "reply": {"y"}}); rec.Code != http.StatusConflict {
		t.Errorf("a link that works: %d", rec.Code)
	}
	if rec := do(t, h, http.MethodGet, adminPath("nope"), nil); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "data-dead-link") {
		t.Errorf("no such link: %d", rec.Code)
	}
	if rec := do(t, h, http.MethodPost, adminPath("nope")+lockedOutRoute, url.Values{"text": {"x"}, "reply": {"y"}}); rec.Code != http.StatusNotFound {
		t.Errorf("no such link says it's locked out: %d", rec.Code)
	}
}

// The browser keeps a replaced link until it's removed from the device there.
func TestReplacedLinkInABrowser(t *testing.T) {
	ctx := browser(t)
	s := newTestServer(t)
	srv := browserServer(t, s.h)
	defer srv.Close()
	admin := created(t, s.h, newCompetition())
	const saved = `localStorage.getItem('trampolineCompetitions') || ''`
	var before, during, after, said string
	step(t, ctx, "saving the link",
		chromedp.Navigate(srv.URL+admin),
		chromedp.WaitVisible(`.comp-menu`, chromedp.ByQuery),
		chromedp.Evaluate(saved, &before),
	)
	redirected(t, s.h, admin+"/replace-link", url.Values{"anyway": {"1"}})
	step(t, ctx, "opening it once it's replaced",
		chromedp.Navigate(srv.URL+admin+"/settings"),
		chromedp.WaitVisible(`[data-forget-link] button`, chromedp.ByQuery),
		chromedp.Evaluate(saved, &during),
		chromedp.Click(`[data-forget-link] button`, chromedp.ByQuery),
		chromedp.WaitNotVisible(`[data-forget-link] button`, chromedp.ByQuery),
		chromedp.Evaluate(saved, &after),
		chromedp.Text(`[data-forget-link] [role=status]`, &said, chromedp.ByQuery),
	)
	if !strings.Contains(before, admin) || !strings.Contains(during, admin) || strings.Contains(after, admin) || said != "Removed from this device." {
		t.Errorf("saved %q, kept %q, removed %q: %q", before, during, after, said)
	}
}

// --- The sandbox's start page ---

// None of the links the sandbox's start page gives everyone can be ended
// from the pages they open, and one made there can.
func TestStartPageLinksKept(t *testing.T) {
	s := newTestServer(t, inSandbox())
	l, _, _ := sandboxCopy(t, s)
	h, ctx := s.h, t.Context()
	member, _ := s.st.MemberByLink(ctx, strings.TrimPrefix(l.Member.Link, memberPath("")))
	coach, _ := s.st.CoachByLink(ctx, strings.TrimPrefix(l.Coach.Link, coachPath("")))
	_, checker, err := s.st.AdminLink(ctx, strings.TrimPrefix(l.CardChecker, adminPath("")))
	if err != nil {
		t.Fatal(err)
	}
	refused := []string{l.Open.Organiser + "/replace-link", l.Day.Organiser + "/replace-link", l.Open.Organiser + "/links/" + checker.ID + "/remove",
		l.CompSec.Link + "/replace-link"}
	refused = append(refused, l.CompSec.Link+"/members/"+member.ID+"/new-link", l.CompSec.Link+"/members/"+member.ID+"/remove",
		l.CompSec.Link+"/coaches/"+coach.ID+"/new-link", l.CompSec.Link+"/coaches/"+coach.ID+"/remove")
	for _, r := range l.ClubRoles {
		_, link, err := s.st.ClubByLink(ctx, strings.TrimPrefix(r.Link, clubPath("")))
		if err != nil {
			t.Fatal(err)
		}
		refused = append(refused, l.CompSec.Link+"/links/"+link.ID+"/remove")
	}
	for _, path := range refused {
		if rec := do(t, h, http.MethodPost, path, url.Values{"anyway": {"1"}}); rec.Code != http.StatusConflict || !strings.Contains(unescape(rec.Body.String()), "The sandbox's start page gives this link to everyone") {
			t.Errorf("%s: %d", path, rec.Code)
		}
	}
	for _, path := range []string{l.Open.Organiser, l.Day.Organiser, l.CardChecker, l.Chair, l.Marshal, l.Screen, l.CompSec.Link, l.Member.Link, l.Coach.Link, l.Own.Link, l.ClubRoles[0].Link} {
		if rec := do(t, h, http.MethodGet, path, nil); rec.Code != http.StatusOK && rec.Code != http.StatusFound {
			t.Errorf("%s still opens: %d", path, rec.Code)
		}
	}

	mine := created(t, h, newCompetition())
	redirected(t, h, mine+"/replace-link", url.Values{"anyway": {"1"}})
}

// What the start page opens, deleted by someone trying it, is back a day
// later, so its links never end up leading nowhere.
func TestStartPageBack(t *testing.T) {
	now := time.Now()
	s := newTestServer(t, atTime(now), inSandbox())
	l, _, _ := sandboxCopy(t, s)
	deleteIt(t, s.h, l.Open.Organiser)
	deleteClubPage(t, s.h, l.CompSec.Link)
	code := func(path string) int { return do(t, s.h, http.MethodGet, path, nil).Code }
	back := func(after time.Duration, want int) {
		t.Helper()
		s.clock.set(now.Add(after))
		if err := s.p.startPageBack(context.Background()); err != nil {
			t.Fatal(err)
		}
		for _, path := range []string{l.Open.Organiser, l.CompSec.Link, l.Member.Link} {
			if got := code(path); got != want {
				t.Errorf("%v on, %s: %d, want %d", after, path, got, want)
			}
		}
	}
	back(23*time.Hour, http.StatusGone)
	back(24*time.Hour, http.StatusOK)
}

// --- Your own levels ---

// The organiser's own levels come first on the form for a new competition
// and on Settings, where whoever wants to make one looks.
func TestOwnLevelsFirst(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	for path, own := range map[string]string{"/competitions/new": `id="own-levels"`, admin + "/settings": `id="own-levels-change"`} {
		page := do(t, h, http.MethodGet, path, nil).Body.String()
		mine, builtin := strings.Index(page, own), strings.Index(page, `value="builtin-level:`)
		if mine < 0 || builtin < 0 || mine > builtin {
			t.Errorf("%s: own levels at %d, the built-in ones at %d", path, mine, builtin)
		}
	}
}
