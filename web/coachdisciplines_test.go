package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// A coach's approval covers the disciplines they've sent a qualification in,
// and never their own entries: signing off, going through those waiting, and
// what a member is told all go by it. Approved with no qualification, they
// sign off anything, as the organiser chose.
func TestApprovalByDiscipline(t *testing.T) {
	h := competitionServer(t)
	form := eventsCompetition()
	form.Set("signoff", "1")
	admin := created(t, h, form)
	redirected(t, h, admin+"/approve-coaches", url.Values{"on": {"1"}, "level-trampoline": {"3"}})
	club := aClub(t, h, admin, "UCD", false, "Ann", "Bea")
	redirected(t, h, club.page+"/coaches-see-all", url.Values{"on": {"1"}})

	// Ann coaches too, qualified in trampoline; both enter trampoline and tumbling.
	members := do(t, h, http.MethodGet, club.page+"/members", nil).Body.String()
	annID := regexp.MustCompile(`(?s)name="member" value="([^"]+)"`).FindStringSubmatch(members)[1]
	redirected(t, h, club.page+"/coaches/from-member", url.Values{"member": {annID}})
	coaches := do(t, h, http.MethodGet, club.page+"/coaches", nil).Body.String()
	coachID := regexp.MustCompile(regexp.QuoteMeta(club.page) + `/coaches/([^/"]+)/signs-off`).FindStringSubmatch(coaches)[1]
	redirected(t, h, club.page+"/coaches/"+coachID+"/signs-off", url.Values{"on": {"1"}})
	upload(t, h, club.page+"/coaches/"+coachID+"/qualifications", map[string]string{"qualification": "bg-trampoline-3"}, "certificate", []byte("%PDF-1.4 Ann"))
	for _, m := range club.members {
		save := formAction(t, memberCompetitionPage(t, h, m), m+"/competitions/")
		redirected(t, h, save, bucsEntry(""))
		redirected(t, h, save, url.Values{"discipline": {"tumbling"}, "level": {"Novice"}})
	}
	comp := regexp.MustCompile(regexp.QuoteMeta(club.page) + `/competitions/([^/"]+)/coaches`).FindStringSubmatch(clubCompetitionTab(t, h, club.page, "/coaches"))[1]
	redirected(t, h, club.page+"/competitions/"+comp+"/coaches", url.Values{"coach": {coachID}})
	redirected(t, h, admin+"/coaches/"+coachID, url.Values{"action": {"approve"}, "anyway": {"1"}})

	coach := strings.Replace(club.members["Ann"], "/clubs/member/", "/clubs/coach/", 1) + "~" + coachID // through her member link
	const own, tumbling = "This is your own entry, so another coach has to sign it off.", "You're approved for Trampoline here, not Tumbling, so another coach has to sign this off"
	entries := map[string]string{} // whose and which: its page
	home := unescape(do(t, h, http.MethodGet, coach, nil).Body.String())
	for _, m := range regexp.MustCompile(`href="(`+regexp.QuoteMeta(coach)+`/members/[^"#]+)"`).FindAllStringSubmatch(home, -1) {
		page := unescape(do(t, h, http.MethodGet, m[1], nil).Body.String())
		name := "Bea"
		if strings.Contains(page, own) {
			name = "Ann"
		}
		if strings.Contains(m[1], "tumbling") {
			name += " tumbling"
		}
		entries[name] = m[1]
	}
	if len(entries) != 4 || strings.Count(home, own) < 2 || !strings.Contains(home, tumbling) {
		t.Fatalf("the coach's page says which they can't sign off: %v %s", entries, home)
	}
	for name, why := range map[string]string{"Ann": own, "Ann tumbling": own, "Bea tumbling": tumbling} {
		if page := unescape(do(t, h, http.MethodGet, entries[name], nil).Body.String()); !strings.Contains(page, why) || strings.Contains(page, `name="signed"`) {
			t.Errorf("%s: not theirs to sign off: %s", name, page)
		}
		if notice := noticeOf(t, redirected(t, h, entries[name], url.Values{"signed": {"1"}})); !strings.Contains(notice, why) {
			t.Errorf("%s: refused: %q", name, notice)
		}
	}
	if page := unescape(do(t, h, http.MethodGet, entries["Bea"], nil).Body.String()); !strings.Contains(page, `name="signed"`) {
		t.Errorf("Bea's trampoline is: %s", page)
	}
	if notice := noticeOf(t, redirected(t, h, entries["Bea"], url.Values{"signed": {"1"}})); strings.Contains(notice, "another coach") || strings.Contains(notice, "Nothing was changed") {
		t.Errorf("signed off: %q", notice)
	}

	// Bea is told no coach can sign off her tumbling.
	if page := unescape(memberCompetitionPage(t, h, club.members["Bea"])); !strings.Contains(page, "It needs another coach to sign it off: one approved for its discipline, who isn't the gymnast.") {
		t.Errorf("Bea is told who it needs: %s", page)
	}

	// Cal has sent no qualification: approved anyway, for anything.
	cal := pathIn(t, do(t, h, http.MethodPost, club.page+"/coaches", url.Values{"name": {"Cal"}}).Body.String(), "/clubs/coach/")
	ids := regexp.MustCompile(regexp.QuoteMeta(club.page)+`/coaches/([^/"]+)/signs-off`).FindAllStringSubmatch(do(t, h, http.MethodGet, club.page+"/coaches", nil).Body.String(), -1)
	calID := ids[0][1]
	if calID == coachID {
		calID = ids[len(ids)-1][1]
	}
	redirected(t, h, club.page+"/competitions/"+comp+"/coaches", url.Values{"coach": {coachID, calID}})
	redirected(t, h, admin+"/coaches/"+calID, url.Values{"action": {"approve"}, "anyway": {"1"}})
	if notice := noticeOf(t, redirected(t, h, strings.Replace(entries["Bea tumbling"], coach, cal, 1), url.Values{"signed": {"1"}})); strings.Contains(notice, "Nothing was changed") {
		t.Errorf("Cal signs off Bea's tumbling: %q", notice)
	}
	if page := unescape(memberCompetitionPage(t, h, club.members["Bea"])); strings.Contains(page, "It needs another coach") {
		t.Error("Bea's entries are both signed off")
	}
}
