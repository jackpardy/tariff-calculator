// web.go
package web

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"tariffCalculator/store"
)

// MaxHeaderBytes is the limit an http.Server should put on request headers
// (http.Server.MaxHeaderBytes); it is the same bound the handlers put on request bodies.
const MaxHeaderBytes = maxRequestBytes

// App is the whole web application: the calculator and, where competition
// storage is on, the competition pages.
type App struct {
	pages    *competitionPages
	bgCtx    context.Context
	bgCancel context.CancelFunc
	bgMu     sync.Mutex
	stopping bool
	bgWG     sync.WaitGroup
}

// New builds the application over st, the competition storage. st may be nil,
// in which case the calculator works and the competition pages say storage
// isn't available.
func New(st *store.Store) *App {
	ctx, cancel := context.WithCancel(context.Background())
	return &App{pages: newCompetitionPages(st), bgCtx: ctx, bgCancel: cancel}
}

// trackBackground registers a background goroutine with App's shutdown wait
// group, returning false if Finish has already started.
func (a *App) trackBackground() bool {
	a.bgMu.Lock()
	defer a.bgMu.Unlock()
	if a.stopping {
		return false
	}
	a.bgWG.Add(1)
	return true
}

// Handler is every route of the application, with request bodies size-limited.
func (a *App) Handler() http.Handler {
	return routesWithPages(a.pages)
}

// Notify starts the notifier in the background, which sends the notifications
// that fall due as time passes, and the sender, which sends the emails and
// pushes kept, those left from before a restart first. It returns at once,
// and does nothing when storage is off. Call it once.
func (a *App) Notify() {
	if a.pages.notify != nil {
		a.pages.notify.send.begin()
		if a.trackBackground() {
			go func() {
				defer a.bgWG.Done()
				a.pages.notify.run(a.bgCtx)
			}()
		}
	}
}

// Finish stops the background loops and sending, waiting up to wait for work
// under way to finish. What isn't sent is kept and sent when the app next
// starts; one cut off part way may go twice. Call it once the server has
// stopped taking requests, before the store is closed.
func (a *App) Finish(wait time.Duration) {
	deadline := time.Now().Add(wait)
	a.bgMu.Lock()
	a.stopping = true
	a.bgCancel()
	a.bgMu.Unlock()
	if a.pages.notify != nil {
		if left := a.pages.notify.send.stop(time.Until(deadline)); left > 0 {
			log.Printf("Stopping: %d emails and pushes cut off, sent again at the next start", left)
		}
	}
	done := make(chan struct{})
	go func() {
		a.bgWG.Wait()
		close(done)
	}()
	rem := time.Until(deadline)
	if rem < 0 {
		rem = 0
	}
	timer := time.NewTimer(rem)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
	}
}

// Sandbox makes the app the sandbox (ADR 0016): nothing emailed or pushed,
// whatever is set up, a banner on every page, the start page at /sandbox,
// and the maintainer's buttons to reset it. Its competition on the day
// restarts its day once its days are over, checked now and every hour.
// Call it once, before Handler.
func (a *App) Sandbox() {
	a.pages.makeSandbox()
	if a.pages.st != nil && a.trackBackground() {
		go func() {
			defer a.bgWG.Done()
			a.pages.rollDay(a.bgCtx)
		}()
	}
}

// ResetSandbox resets the sandbox in st, as its maintainer's button does,
// and returns how long it took: for `tariffCalculator sandbox-reset`.
func ResetSandbox(st *store.Store) (time.Duration, error) {
	p := newCompetitionPages(st)
	p.makeSandbox()
	return p.resetSandbox(context.Background())
}

// Routes is the application's handler over st alone, a fresh App's Handler
// without the notifier. It is what the demo seeds through.
func Routes(st *store.Store) http.Handler {
	return routesWith(st)
}

// DeleteExpired deletes the competitions and clubs past their keeping time,
// and the copies of the database made before migrating, now and every six
// hours after; a failure is told to the maintainer. It stops when Finish is
// called: run it in a goroutine, once the storage is open.
func (a *App) DeleteExpired() {
	if !a.trackBackground() {
		return
	}
	defer a.bgWG.Done()
	deleteExpired(a.bgCtx, a.pages.st, a.pages.problems)
}
