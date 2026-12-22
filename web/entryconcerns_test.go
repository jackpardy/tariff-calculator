package web

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// An open concern shows at the top of the entry it's about, for every link
// that sees the entry, answered from there and back to there.
func TestEntryPageConcerns(t *testing.T) {
	h := competitionServer(t)
	admin := created(t, h, newCompetition())
	enter := pathIn(t, do(t, h, http.MethodGet, admin+"/settings", nil).Body.String(), "/competitions/enter/")
	redirected(t, h, enter, url.Values{
		"gymnast": {"C. Ryan"}, "level": {"BUCS L3"}, "ex1Option": {"builtin:bucs-l3-option-1"},
		"ex2Option": {"builtin:bucs-l3-second"}, "ex2Skills": {voluntary},
	})
	entry := func(link string) string {
		page := do(t, h, http.MethodGet, link, nil).Body.String()
		m := regexp.MustCompile(`href="(` + regexp.QuoteMeta(link) + `/entries/[^"?#]+)">C\. Ryan</a>`).FindStringSubmatch(page)
		if m == nil {
			t.Fatalf("no entry on %s", link)
		}
		return m[1]
	}
	own := entry(admin)
	id := own[strings.LastIndex(own, "/")+1:]
	redirected(t, h, admin+"/concerns", url.Values{"text": {"SEVENTH-SKILL-WRONG"}, "entry": {id}})

	dash := do(t, h, http.MethodGet, admin, nil).Body.String()
	if !strings.Contains(rowOf(t, dash, "C. Ryan")[1], "Concern") {
		t.Errorf("the row says there's one open: %q", rowOf(t, dash, "C. Ryan"))
	}
	for _, kind := range []string{"everything", "cards", "chair", "timetable"} {
		link := madeLink(t, h, admin, kind, kind)
		page := unescape(do(t, h, http.MethodGet, entry(link), nil).Body.String())
		if !strings.Contains(page, "Open concern") || !strings.Contains(page, "SEVENTH-SKILL-WRONG") {
			t.Errorf("%s sees the concern on the entry", kind)
		}
		if resolves := strings.Contains(page, "/resolve"); resolves != (kind == "everything") {
			t.Errorf("%s offered to resolve: %v", kind, resolves)
		}
	}

	page := do(t, h, http.MethodGet, own+"?club=individual", nil).Body.String()
	action := regexp.MustCompile(`action="(` + regexp.QuoteMeta(admin) + `/concerns/[^"]+/resolve\?club=individual)"><input type="hidden" name="back" value="` + id + `">`).FindStringSubmatch(page)
	if action == nil {
		t.Fatal("Resolve on the entry's page, coming back to it")
	}
	to := redirected(t, h, action[1], url.Values{"back": {id}})
	if !strings.HasPrefix(to, own+"?") || !strings.Contains(to, "club=individual") || !strings.HasSuffix(to, "#concerns") {
		t.Errorf("back to the entry, filters kept: %s", to)
	}
	after := unescape(do(t, h, http.MethodGet, strings.Split(to, "#")[0], nil).Body.String())
	if strings.Contains(after, "SEVENTH-SKILL-WRONG") || !strings.Contains(after, "Marked resolved.") || !strings.Contains(after, "1 resolved concern or message about this entry") {
		t.Error("resolved, it's one quiet line")
	}
}
