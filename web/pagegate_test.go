package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

// With every turn taken, a page read waits its turn, a change sent goes
// straight through, and a visitor who goes away while waiting gives up
// their place.
func TestPageGate(t *testing.T) {
	s := newTestServer(t)
	admin := created(t, s.h, newCompetition())
	for range cap(s.p.turns) {
		if !s.p.turns.enter(context.Background()) {
			t.Fatal("a free turn wasn't taken")
		}
	}
	served := func(method, path string, ctx context.Context) <-chan int {
		done := make(chan int, 1)
		go func() {
			rec := httptest.NewRecorder()
			s.h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, method, path, nil))
			done <- rec.Code
		}()
		return done
	}

	page := served(http.MethodGet, admin, context.Background())
	select {
	case code := <-page:
		t.Fatalf("the dashboard didn't wait for a turn: %d", code)
	case <-time.After(100 * time.Millisecond):
	}
	// A change: the organiser's video setting, sent while the pages wait.
	form := url.Values{"video": {"off"}}
	select {
	case code := <-served(http.MethodPost, admin+"/video?"+form.Encode(), context.Background()):
		if code != http.StatusSeeOther {
			t.Errorf("the change: %d, want it made (%d)", code, http.StatusSeeOther)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a change sent waited behind the pages")
	}
	ctx, cancel := context.WithCancel(context.Background())
	gone := served(http.MethodGet, admin, ctx)
	cancel()
	select {
	case <-gone:
	case <-time.After(5 * time.Second):
		t.Fatal("a visitor who went away still waited for a turn")
	}

	s.p.turns.leave()
	select {
	case code := <-page:
		if code != http.StatusOK {
			t.Errorf("the dashboard, once it had a turn: %d", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the dashboard didn't get the turn let go")
	}
	for range cap(s.p.turns) - 1 {
		s.p.turns.leave()
	}
	if len(s.p.turns) != 0 {
		t.Errorf("%d turns still taken after every page is done", len(s.p.turns))
	}
}

// A nil gate lets everything through rather than holding it for ever.
func TestNilPageGate(t *testing.T) {
	var g pageGate
	if !g.enter(context.Background()) {
		t.Fatal("a nil gate turned a page away")
	}
	g.leave()
}
