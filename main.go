// main.go
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"
	"time"

	"tariffCalculator/demo"
	"tariffCalculator/store"
	"tariffCalculator/web"
)

// --- Main Function ---
func main() {
	gcDefaults()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	// Competition storage is on only where DATA_DIR is set, a directory that
	// survives deploys (ADR 0004 Decision 8). Without it, or if it can't be
	// opened, the calculator works as ever and only the competition pages
	// say storage isn't available; /healthz then fails, so a store that
	// didn't open (a migration that failed on deploy, say) is noticed.
	dir := os.Getenv("DATA_DIR")
	sandbox := os.Getenv("SANDBOX") == "1"
	var st *store.Store
	if dir != "" {
		var err error
		if st, err = store.Open(context.Background(), dir); err != nil {
			log.Printf("COMPETITION STORAGE IS OFF: %v", err)
			// The store is what's down, so the maintainer is emailed
			// directly (if email is set up), not through its deliveries.
			if len(os.Args) == 1 {
				web.ReportStartup(err, sandbox)
			}
		}
	}
	// "demo" fills the storage with a made-up competition to show off, then stops.
	if len(os.Args) > 1 && os.Args[1] == "demo" {
		if st == nil {
			log.Fatal("The demo needs competition storage: set DATA_DIR.")
		}
		seed := uint64(time.Now().UnixNano())
		var err error
		if len(os.Args) > 3 && os.Args[2] == "-pages" {
			// "demo -pages FILE" also lists every person's page, for cmd/loadtest.
			var f *os.File
			if f, err = os.Create(os.Args[3]); err == nil {
				err = demo.SeedPages(web.Routes(st), os.Stdout, f, seed)
				if cerr := f.Close(); err == nil {
					err = cerr
				}
			}
		} else {
			err = demo.Seed(web.Routes(st), os.Stdout, seed)
		}
		st.Close()
		if err != nil {
			log.Fatalf("Demo: %v", err)
		}
		return
	}
	// "maintainer-link" makes the link to the maintainer's page of feedback
	// about the app, prints it and stops; a link made before stops working.
	if len(os.Args) > 1 && os.Args[1] == "maintainer-link" {
		if st == nil {
			log.Fatal("The maintainer's link needs competition storage: set DATA_DIR.")
		}
		token, err := st.NewMaintainerLink(context.Background())
		st.Close()
		if err != nil {
			log.Fatalf("Maintainer link: %v", err)
		}
		fmt.Println(strings.TrimSuffix(os.Getenv("PUBLIC_URL"), "/") + "/site/" + token)
		return
	}
	// "find" and "new-admin-link" are the maintainer's way back for a lost
	// organiser or club admin link (ADR 0004, deploy.md); like the others
	// they run once and stop, with neither the expiry job nor the server.
	if len(os.Args) > 1 && (os.Args[1] == "find" || os.Args[1] == "new-admin-link") {
		if st == nil {
			log.Fatal("This needs competition storage: set DATA_DIR.")
		}
		var err error
		if os.Args[1] == "find" {
			err = findCommand(context.Background(), st, os.Args[2:], os.Stdout)
		} else {
			err = newAdminLinkCommand(context.Background(), st, os.Args[2:], os.Stdin, os.Stdout, os.Getenv("PUBLIC_URL"))
		}
		st.Close()
		if err != nil {
			log.Fatal(err)
		}
		return
	}
	// "sandbox-reset" resets the sandbox (ADR 0016) as its maintainer's
	// button does, then stops.
	if len(os.Args) > 1 && os.Args[1] == "sandbox-reset" {
		// Run against the live service by mistake, it would put made-up
		// clubs in the live database.
		if !sandbox {
			log.Fatal("sandbox-reset only runs in the sandbox: set SANDBOX=1.")
		}
		if st == nil {
			log.Fatal("The sandbox needs competition storage: set DATA_DIR.")
		}
		took, err := web.ResetSandbox(st)
		st.Close()
		if err != nil {
			log.Fatalf("Resetting the sandbox: %v", err)
		}
		fmt.Printf("Reset the sandbox in %s.\n", took.Round(time.Second))
		return
	}
	app := web.New(st)
	// SANDBOX=1 makes this the sandbox, a second instance with its own
	// DATA_DIR and address (ADR 0016): nothing is emailed or pushed, and
	// every page says so.
	if sandbox {
		app.Sandbox()
		log.Print("This is the sandbox: nothing is emailed or pushed")
	}
	// Only when serving: the one-off commands above close the store straight away.
	// After Sandbox, whose flags this reads.
	if st != nil {
		go app.DeleteExpired()
	}
	app.Notify()
	mux := http.NewServeMux()
	mux.Handle("/", app.Handler())
	mux.HandleFunc("GET /healthz", healthz(dir != "", st))
	// A page slowed by a crowd still arrives: at 10 seconds to write it,
	// one that took longer was cut off with no page at all.
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    web.MaxHeaderBytes,
	}
	// A deploy stops the app with SIGTERM: let the requests under way finish
	// (up to 15 seconds), and the emails and pushes queued, then close the
	// database cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	l, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Starting server on :%s\n", port)
	if err := serve(srv, l, ctx.Done(), 15*time.Second); err != nil {
		log.Fatal(err)
	}
	// Then let what's being emailed and pushed go, for a while.
	app.Finish(20 * time.Second)
	if st != nil {
		if err := st.Close(); err != nil {
			log.Printf("Closing the database: %v", err)
		}
	}
	log.Print("Stopped")
}

// serve answers on l until stop, then stops taking requests and waits for
// those under way to finish, for up to wait. It returns only once they
// have, or the wait is over: Serve itself returns the moment Shutdown is
// called, and the database mustn't be closed under a request still running.
func serve(srv *http.Server, l net.Listener, stop <-chan struct{}, wait time.Duration) error {
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-stop
		shutdown, cancel := context.WithTimeout(context.Background(), wait)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			log.Printf("Shutting down: %v", err)
		}
	}()
	if err := srv.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-stopped
	return nil
}

// The garbage collector's defaults for the app, unless GOGC or GOMEMLIMIT
// are set. What it keeps is small (about 14 MB on the demo), but a page
// can make 10 to 100 MB of garbage on the way, so at Go's default the
// collector ran about 14 times a second under load. Letting the heap grow
// to four times what's kept, but no further than about 400 MiB, cut the
// time each page took by a third or more (knowledge/operations/deploy.md).
// In a container held to less than twice that, the limit is half the
// container's instead: the collector didn't know of the container's, so a
// burst grew the heap past it and the container was killed (the load test,
// 6 December 2026, at 128 MB). Half, as SQLite's memory, the program itself
// and the like are outside the collector's count: about 35 MB in the load
// test.
const (
	gcPercent   = 300
	memoryLimit = 400 << 20
)

// containerLimitFiles are where a container's memory limit is read from:
// cgroup v2's, then v1's.
var containerLimitFiles = []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"}

// gcDefaults sets the garbage collector's defaults for the app, where the
// environment doesn't.
func gcDefaults() {
	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(gcPercent)
	}
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(softLimit(containerLimitFiles))
	}
}

// softLimit is the memory the collector keeps the app to: memoryLimit, or
// half the container's limit, the first of files that holds one, where
// that's less. None, or "max", is no limit.
func softLimit(files []string) int64 {
	for _, name := range files {
		b, err := os.ReadFile(name)
		if err != nil {
			continue
		}
		n, err := strconv.ParseInt(strings.TrimSpace(string(b)), 10, 64)
		if err != nil {
			break // "max"
		}
		return min(n/2, memoryLimit)
	}
	return memoryLimit
}

// healthz answers 200 while the app is fit to serve: always for the
// calculator alone, and with competition storage wanted (DATA_DIR set) only
// while the database is open and answers. Docker's health check and the
// deploy use it.
func healthz(wanted bool, st *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if wanted {
			if st == nil {
				http.Error(w, "competition storage is off", http.StatusServiceUnavailable)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			if err := st.Ping(ctx); err != nil {
				http.Error(w, "competition storage isn't answering", http.StatusServiceUnavailable)
				return
			}
		}
		w.Write([]byte("ok\n"))
	}
}
