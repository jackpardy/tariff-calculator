package web

import (
	"bytes"
	"context"
	"database/sql"
	"log"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"tariffCalculator/store"
)

// lockedLog is the log, read while the workers write it.
type lockedLog struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedLog) count(what string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Count(l.b.String(), what)
}

// A delivery that can't be marked (a full disk, a locked database) is tried
// again after a wait that grows, not at once without end, and sent once
// writes work again.
func TestSenderWaitsAfterAnError(t *testing.T) {
	logged := &lockedLog{}
	was := log.Writer()
	log.SetOutput(logged)
	t.Cleanup(func() { log.SetOutput(was) })

	ctx := context.Background()
	dir := t.TempDir()
	st, err := store.Open(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "tariff.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	p := newCompetitionPages(st)
	mail := openMailer()
	send := p.notify.send
	p.notify.mail, send.perSecond, send.errorWait = mail, 1e6, 40*time.Millisecond
	t.Cleanup(func() { send.stop(time.Second) }) // before the store closes

	if _, err := db.Exec(`CREATE TRIGGER full BEFORE UPDATE ON deliveries BEGIN SELECT RAISE(ABORT, 'database or disk is full'); END`); err != nil {
		t.Fatal(err)
	}
	ds := []delivery{{about: "test", email: &email{to: "ann@example.com", subject: "Hi", body: "Hello"}}}
	if err := send.add(ctx, store.Round{}, ds); err != nil {
		t.Fatal(err)
	}
	time.Sleep(600 * time.Millisecond)
	// Each worker: at once, then after 40, 80, 160 and 320ms.
	if tries := logged.count("database or disk is full"); tries < sendWorkers || tries > 8*sendWorkers {
		t.Errorf("%d tries in 600ms by %d workers", tries, sendWorkers)
	}

	if _, err := db.Exec(`DROP TRIGGER full`); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(10 * time.Second); mail.tries("ann@example.com") == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("not sent once writes work again")
		}
	}
	send.flush()
	if _, waiting, err := st.NextDelivery(ctx); waiting || err != nil {
		t.Errorf("nothing left to send: %v %v", waiting, err)
	}
}
