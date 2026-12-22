package web

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/log"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

// violations are what the browser turned down under a page's policy, as it
// says in the console and as the page hears it.
type violations struct {
	mu   sync.Mutex
	seen []string
}

func (v *violations) add(what string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.seen = append(v.seen, what)
}

// take is what's been seen since the last take.
func (v *violations) take() []string {
	v.mu.Lock()
	defer v.mu.Unlock()
	seen := v.seen
	v.seen = nil
	return seen
}

// watchPolicy collects the violations of every page the browser opens.
func watchPolicy(t *testing.T, ctx context.Context) *violations {
	t.Helper()
	v := &violations{}
	chromedp.ListenTarget(ctx, func(ev any) {
		switch e := ev.(type) {
		case *log.EventEntryAdded:
			if strings.Contains(e.Entry.Text, "Content Security Policy") {
				v.add(e.Entry.Text)
			}
		case *runtime.EventConsoleAPICalled:
			var words []string
			for _, a := range e.Args {
				words = append(words, string(a.Value))
			}
			if s := strings.Join(words, " "); strings.Contains(s, "CSP-VIOLATION") || strings.Contains(s, "Content Security Policy") {
				v.add(s)
			}
		}
	})
	step(t, ctx, "watching for violations", log.Enable(), runtime.Enable(), chromedp.ActionFunc(func(ctx context.Context) error {
		_, err := page.AddScriptToEvaluateOnNewDocument(`document.addEventListener('securitypolicyviolation', (e) => console.log('CSP-VIOLATION', e.violatedDirective, e.blockedURI))`).Do(ctx)
		return err
	}))
	return v
}

// The app's pages work under the policy they're sent with: nothing on them
// is turned down, the picture for feedback and the service worker included.
func TestPagesKeepToThePolicyInABrowser(t *testing.T) {
	ctx := browser(t)
	// More pages than one test usually opens.
	ctx, cancel := context.WithTimeout(ctx, 55*time.Second)
	defer cancel()
	h := competitionServer(t)
	admin, _, _, _ := scratchSetupOn(t, h, twoFlights)
	ucd := aClub(t, h, admin, "UCD", true, "Ann")
	member := ucd.members["Ann"]
	entry := formAction(t, memberCompetitionPage(t, h, member), member+"/competitions/")
	srv := browserServer(t, h)
	defer srv.Close()

	v := watchPolicy(t, ctx)
	check := func(where string) {
		t.Helper()
		if got := v.take(); len(got) > 0 {
			t.Errorf("%s broke the policy:\n%s", where, strings.Join(got, "\n"))
		}
	}
	// load opens a page and waits for it, its scripts run.
	load := func(path, shows string) {
		t.Helper()
		step(t, ctx, "opening "+path,
			chromedp.Navigate(srv.URL+path),
			chromedp.WaitReady(shows, chromedp.ByQuery),
			chromedp.Poll(`document.readyState === 'complete'`, nil),
			chromedp.Sleep(200*time.Millisecond), // what Alpine and htmx do once loaded
		)
		check(path)
	}

	// The watch does see what's turned down.
	load("/", `.builder-mode`)
	step(t, ctx, "asking another site for things",
		chromedp.Evaluate(`fetch('https://example.invalid/').catch(() => {}); new Image().src = 'https://example.invalid/x.png'`, nil),
		chromedp.Sleep(300*time.Millisecond),
	)
	if got := v.take(); !strings.Contains(strings.Join(got, "\n"), "connect-src") || !strings.Contains(strings.Join(got, "\n"), "img-src") {
		t.Fatalf("the watch missed it: %q", got)
	}

	// Sharing a routine, with its QR code.
	step(t, ctx, "sharing a routine",
		chromedp.Evaluate(`localStorage.setItem('trampolineRoutines', `+"`"+sheetRoutine+"`"+`)`, nil),
		chromedp.Reload(),
		chromedp.WaitVisible(`#routine-skills .card-remove`, chromedp.ByQuery),
		chromedp.Evaluate(`Share.open('routines', ['r1'])`, nil),
		chromedp.WaitVisible(`.share-qr svg`, chromedp.ByQuery),
	)
	check("sharing a routine")

	for _, path := range []string{"/requirements", "/tariff-sheet", "/view", "/compare", "/competitions", "/competitions/new", "/clubs/new", "/privacy",
		admin, admin + "/timetable", admin + "/day?day=0", admin + "/settings", admin + "/officials", admin + "/desk", admin + "/late", admin + "/screen",
		ucd.page, ucd.page + "/members", member, entry} {
		if rec := do(t, h, http.MethodGet, path, nil); rec.Code != http.StatusOK {
			t.Fatalf("%s isn't a page: %d", path, rec.Code)
		}
		load(path, `body`)
	}

	// The service worker the competition pages ask for.
	var ready bool
	step(t, ctx, "waiting for the service worker",
		chromedp.Evaluate(`navigator.serviceWorker.ready.then(() => true)`, &ready, func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) }),
	)
	check("the service worker")

	// Feedback, with its picture of the screen (drawn by a library, shown
	// from a blob: address) and copy of the page.
	var said string
	step(t, ctx, "opening feedback and waiting for its picture",
		chromedp.Click(`.site-feedback-tab`, chromedp.ByQuery),
		chromedp.Poll(`(() => { const img = document.querySelector('[data-feedback-picture] img'); return !!img && img.naturalWidth > 0; })()`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
	)
	step(t, ctx, "sending feedback",
		chromedp.SendKeys(`[data-feedback] textarea[name=text]`, "All well", chromedp.ByQuery),
		chromedp.Click(`[data-feedback] button[type=submit]`, chromedp.ByQuery),
		chromedp.Poll(`!['', 'Sending…'].includes(document.querySelector('[data-feedback-said]').textContent)`, nil, chromedp.WithPollingInterval(50*time.Millisecond)),
		chromedp.Text(`[data-feedback-said]`, &said, chromedp.ByQuery),
	)
	if strings.Contains(said, "Couldn't") {
		t.Errorf("sending: %s", said)
	}
	check("sending feedback")
}

// Every page is sent with the policy; what set its own keeps it, and what
// isn't a page has none.
func TestPagePolicyHeader(t *testing.T) {
	s := newTestServer(t)
	admin := created(t, s.h, newCompetition())
	for path, want := range map[string]string{
		"/":                      pagePolicy,
		"/requirements":          pagePolicy,
		"/nothing-here":          pagePolicy,
		admin:                    pagePolicy,
		"/competitions/admin/no": pagePolicy,
		maintainerLink(t, s):     maintainerPolicy,
		"/sw.js":                 "",
		"/manifest.webmanifest":  "",
		admin + "/entries.csv":   "",
		"/skill-search?q=barani": pagePolicy,
	} {
		rec := do(t, s.h, http.MethodGet, path, nil)
		if got := rec.Header().Get("Content-Security-Policy"); got != want {
			t.Errorf("%s (%d, %s): %q", path, rec.Code, rec.Header().Get("Content-Type"), got)
		}
	}
}
