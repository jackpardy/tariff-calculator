package web

import (
	"context"
	"net/http"
	"runtime"
)

// How many pages under a link are worked out at once. Each page holds a few
// megabytes while it's worked out (copies of the competition's entries and
// cards, the competition read again), and the server has two processors: in
// a burst, say everyone opening their page after a desk message, hundreds
// were worked out side by side, each holding its share, and the app ran out
// of memory (the load test, 6 December 2026: killed at 128 MB with 400
// people). Now only a few pages are worked out at once and the rest wait
// their turn, holding next to nothing; with two processors that's no slower,
// as the waiting pages couldn't run any sooner anyway. Only reading pages
// (GET and HEAD) wait: a tap at the desk, a form sent or a card marked
// (POST) goes straight through, so a burst of page loads never holds them
// up.

// pageGate lets so many pages be worked out at once; the rest wait.
type pageGate chan struct{}

// newPageGate lets two pages a processor be worked out at once: enough to
// keep the processors busy while one waits on the database.
func newPageGate() pageGate { return make(pageGate, 2*runtime.GOMAXPROCS(0)) }

// enter waits for a page's turn, false if the visitor goes away first. A
// true is followed by leave once the page is done. A nil gate (pages not
// made by newCompetitionPages) lets everything through.
func (g pageGate) enter(ctx context.Context) bool {
	if g == nil {
		return true
	}
	select {
	case g <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (g pageGate) leave() {
	if g != nil {
		<-g
	}
}

// waits says whether a request waits its turn at the gate: a page read, not
// a change sent.
func waits(r *http.Request) bool {
	return r.Method == http.MethodGet || r.Method == http.MethodHead
}
