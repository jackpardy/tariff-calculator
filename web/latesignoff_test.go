package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// acceptFirst accepts the first late request waiting, and returns the notice.
func acceptFirst(t *testing.T, h http.Handler, admin string) string {
	t.Helper()
	id := regexp.MustCompile(`/late/([^/"]+)/accept`).FindStringSubmatch(do(t, h, http.MethodGet, admin+"/late", nil).Body.String())
	if id == nil {
		t.Fatal("nothing to accept")
	}
	return noticeOf(t, redirected(t, h, admin+"/late/"+id[1]+"/accept", url.Values{}))
}

// A late change accepted once sign-offs have closed needs signing off, so the
// coach can: it's the one waiting for them, until it's signed off. Entries
// that weren't changed late stay closed.
func TestCoachSignsOffAnAcceptedLateChange(t *testing.T) {
	ls := lateCompetition(t)
	h := ls.s.h
	ls.s.clock.set(dayBefore)
	dee := pathIn(t, do(t, h, http.MethodPost, ls.ucd.page+"/coaches", url.Values{"name": {"Dee"}}).Body.String(), "/clubs/coach/")
	join := pathIn(t, do(t, h, http.MethodGet, ls.ucd.page+"/members", nil).Body.String(), "/clubs/join/")
	una := withoutQuery(redirected(t, h, join, url.Values{"name": {"Una"}}))
	redirected(t, h, formAction(t, memberCompetitionPage(t, h, una), una+"/competitions/"), bucsEntry(""))
	redirected(t, h, formAction(t, clubEntriesPage(t, h, ls.ucd.page), ls.ucd.page+"/competitions/"), url.Values{"which": {"all"}})
	setLimit(t, h, ls.admin, "BUCS L4", "5")
	ls.s.clock.set(onTheDay(8, 0))

	home := func() string { return do(t, h, http.MethodGet, dee, nil).Body.String() }
	entryPage := func(name string) string {
		t.Helper()
		m := regexp.MustCompile(`href="(` + regexp.QuoteMeta(dee) + `/members/[^"]+)">` + name + `<`).FindStringSubmatch(home())
		if m == nil {
			t.Fatalf("Dee sees %s's entry", name)
		}
		return unescape(m[1])
	}
	form := func(path string) bool {
		return strings.Contains(do(t, h, http.MethodGet, path, nil).Body.String(), `name="signed"`)
	}
	if strings.Contains(home(), "waiting →") || form(entryPage("Ann")) {
		t.Error("sign-offs have closed: nothing for Dee to sign")
	}

	ask := regexp.MustCompile(regexp.QuoteMeta(ls.ucd.page) + `/members/[^"]+/late\?discipline=`).FindString(clubEntriesPage(t, h, ls.ucd.page))
	redirected(t, h, unescape(ask), l4Entry("")) // for Ann, the first
	acceptFirst(t, h, ls.admin)

	// Ann's is Dee's to sign off; Una's, not changed late, stays closed.
	if page := home(); !said(page, "Sign off the 1 waiting →") {
		t.Errorf("Ann's changed entry waits for Dee: %s", page)
	}
	ann, unas := entryPage("Ann"), entryPage("Una")
	if page := do(t, h, http.MethodGet, ann, nil).Body.String(); !strings.Contains(page, `name="signed"`) || !said(page, "Sign-offs have closed, but the organiser accepted this late, so it can still be signed off.") {
		t.Errorf("Dee can sign Ann's off, and sees why: %s", page)
	}
	if rec := do(t, h, http.MethodPost, unas, url.Values{"signed": {"1"}}); form(unas) || rec.Code != http.StatusConflict {
		t.Errorf("Una's sign-off is closed: %d", rec.Code)
	}

	// Not yet leaves it open; signed off, it's done, and closed as the rest are.
	redirected(t, h, ann, url.Values{"signed": {"0"}, "note": {"Once more on Friday"}})
	if !form(ann) {
		t.Error("not yet: Dee can still sign it off")
	}
	to := redirected(t, h, ann, url.Values{"signed": {"1"}})
	if notice := noticeOf(t, to); notice != "Signed off Ann's BUCS L4 entry for Student Open. Nothing else is waiting for you there." {
		t.Errorf("signed off, and Una's isn't offered next: %q", notice)
	}
	if rec := do(t, h, http.MethodPost, ann, url.Values{"signed": {"0"}}); form(ann) || rec.Code != http.StatusConflict {
		t.Errorf("signed off, it's closed: %d", rec.Code)
	}
	if page := memberCompetitionPage(t, h, ls.ucd.members["Ann"]); !signedOffBy(t, page, "Dee") {
		t.Errorf("Ann sees it signed off: %s", page)
	}
	if dash := do(t, h, http.MethodGet, ls.admin+"?signedoff=yes", nil).Body.String(); !strings.Contains(dash, "Dee") {
		t.Error("the organiser sees it signed off")
	}
}

// A gymnast on their own, let in late where coaches must be approved, can
// still name their coach, who signs them off once approved.
func TestLateEntrantNamesTheirCoach(t *testing.T) {
	s := newTestServer(t, atTime(dayBefore))
	h := s.h
	f := newCompetition()
	f.Set("signoff", "1")
	admin := created(t, h, f)
	redirected(t, h, admin+"/approve-coaches", url.Values{"on": {"1"}, "level-trampoline": {"2"}})
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	bea := withoutQuery(redirected(t, h, enter, bucsEntry("Bea"))) // in time, and never signed off
	s.clock.set(onTheDay(8, 0))
	ivy := withoutQuery(redirected(t, h, enter, bucsEntry("Ivy")))

	name := func(entry, coach string) string {
		t.Helper()
		rec := upload(t, h, entry+"/coach", map[string]string{"name": coach, "qualification": "bg-trampoline-3"}, "certificate", []byte("%PDF-1.4 "+coach))
		if rec.Code != http.StatusSeeOther {
			return http.StatusText(rec.Code)
		}
		return noticeOf(t, rec.Header().Get("Location"))
	}
	if page := do(t, h, http.MethodGet, bea, nil).Body.String(); strings.Contains(page, `action="`+bea+`/coach"`) {
		t.Error("Bea isn't late: naming a coach has closed")
	}
	if got := name(bea, "Cat"); got != http.StatusText(http.StatusConflict) {
		t.Errorf("nor can she send one: %s", got)
	}

	// Ivy names Cat while the organiser decides; let in, Cat is approved and
	// signs her off.
	if page := do(t, h, http.MethodGet, ivy, nil).Body.String(); !strings.Contains(page, `action="`+ivy+`/coach"`) {
		t.Fatalf("Ivy can name her coach: %s", page)
	}
	if got := name(ivy, "Cat"); got != "Sent Cat to the organiser to approve." {
		t.Fatalf("naming Cat: %s", got)
	}
	acceptFirst(t, h, admin)
	decide := regexp.MustCompile(`action="(` + regexp.QuoteMeta(admin) + `/entry-coaches/[^"/]+)"`).FindStringSubmatch(do(t, h, http.MethodGet, admin+"/coaches", nil).Body.String())
	if decide == nil {
		t.Fatal("the organiser has Cat to approve")
	}
	redirected(t, h, decide[1], url.Values{"action": {"approve"}})
	link := pathIn(t, do(t, h, http.MethodGet, ivy, nil).Body.String(), "/competitions/signoff/")
	if page := do(t, h, http.MethodGet, link, nil).Body.String(); !strings.Contains(page, `name="signed"`) {
		t.Fatalf("Cat can sign Ivy off: %s", page)
	}
	redirected(t, h, link, url.Values{"signed": {"1"}})
	page := do(t, h, http.MethodGet, ivy, nil).Body.String()
	if !signedOffBy(t, page, "Cat") || strings.Contains(page, `action="`+ivy+`/coach"`) {
		t.Errorf("signed off, and closed: %s", page)
	}

	// Withdrawing Cat now says who can still be signed off: Ivy, let in late,
	// can name another coach.
	if to := redirected(t, h, decide[1], url.Values{"action": {"withdraw"}}); !strings.Contains(noticeOf(t, to), "Sign-offs have closed, so another coach can sign only those you accepted late, unless you let sign-offs in later") {
		t.Errorf("withdrawing after the close says so: %s", noticeOf(t, to))
	}
	if page := do(t, h, http.MethodGet, ivy, nil).Body.String(); signedOffBy(t, page, "Cat") || !strings.Contains(page, `action="`+ivy+`/coach"`) {
		t.Errorf("Ivy can name another coach: %s", page)
	}
}
