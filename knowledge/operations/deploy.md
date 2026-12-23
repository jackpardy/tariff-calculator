---
type: Runbook
title: Build and deploy
description: How the app is built (a multi-stage Docker image), tested in CI on every pull request and push to master, and deployed to the self-hosted server at tariff.pardy.ie through an SSH forced command that loads the image CI built.
resource: https://github.com/jackpardy/tariff-calculator/blob/master/.github/workflows/deploy.yml
tags: [operations, deploy, ci, docker, self-hosted]
generated: { by: claude-code/cli, at: 2026-10-05T14:20:00Z }
---

# Live: tariff.pardy.ie

The live app is <https://tariff.pardy.ie>, on the self-hosted server. CI
deploys `master` on every push, so **merging to `master` is releasing**. Every
merge is approved by the maintainer first. The name stays for now and may
change later.

# Image

The `Dockerfile` builds in two stages:

1. `golang:1.26-alpine` downloads the modules and builds a static binary
   (`CGO_ENABLED=0`, `-trimpath`, stripped), with Go's module and build
   caches kept between builds. It doesn't run the tests: CI has (until
   2026-10-23 it did, so a deploy ran them three times).
2. `alpine:3.23` gets that one binary, running as non-root `app` (uid 1000) on
   `PORT=8080`, with a `HEALTHCHECK` that runs `wget` against `/healthz`. That answers 200 while the app is fit to serve, and 503 when `DATA_DIR` is set but competition storage didn't open or isn't answering (a migration that failed on deploy, say). The calculator still works then, as ADR 0004 Decision 8 has it, but the container shows as unhealthy and the deploy job fails. On SIGTERM the app stops taking requests and waits for those under way to finish (up to 15 seconds), stops sending and waits up to 20 seconds for the emails and pushes being sent at that moment, and only then closes the database. The rest stay in the database and are sent when it starts again. A page whose handler panics answers "Something went wrong" (500) rather than dropping the connection, and the log has the route's pattern (never its path, which can hold a secret link), the panic and a stack.

Templates and assets are compiled or embedded into the binary, so nothing else
is copied ([static assets](../architecture/static-assets.md)). The calculator
is stateless and needs no secrets; competition entries need a data directory
([competition storage](#competition-storage)).

# CI

`.github/workflows/deploy.yml` runs on every push to `master`, on every pull
request, and on demand. A pull request runs everything but the deploy, so its
checks show before merging. A newer push to
a PR cancels its older run.

`master` requires the **test** check to pass before a pull request merges
(branch protection; admins are exempt, so a docs-only commit can still go
straight to `master`). Auto-merge is allowed, so a PR can be set to merge
itself once its check passes.

The jobs (2026-10-23): **changes** looks at what changed; then **test** and
**image** run side by side; then, on `master`, **deploy**.

**changes**: checks the log's new lines (`scripts/log-entries.py --check`,
[the log](../log/README.md)) and the documents' links
(`scripts/check-docs.py`: every link leads to a page and heading that's there,
and each folder's `index.md` lists its pages); if only documents changed
(`knowledge/`, `docs/`, any `.md` or `.pdf`, `.claude/`, `scripts/guide-pdfs.py`
and `scripts/check-docs.py`), the rest is skipped: **test** still runs and passes in seconds (it's
the required check), so docs-only PRs can still merge, and nothing deploys
(2026-10-08).

**test** job:
- checks the generated templ code is current (`go tool templ generate` then
  `git diff --exit-code`),
- `go vet ./...`,
- `go test ./...`,
- `govulncheck`, which fails on any known vulnerability our code can reach in
  Go or a module (added 2026-10-15).

**race** job, beside the tests: `go test -race` over everything but the
sandbox's tests (`-skip`; the headless-browser tests skip themselves under
`-race`, `web/race_on_test.go`), so a data race shows
on the pull request (about 6½ minutes since 2026-12-06, from 13). The deploy doesn't wait for it, and it isn't a required
check (2026-12-06).

**image** job, beside the tests: builds the Docker image (buildx, its layers
cached between runs in GitHub's cache), labelled
`org.opencontainers.image.revision` with the commit, so a broken image is
caught before deploy. On `master` it keeps the image (`docker save`,
gzipped, about 12 MB) as the run's artifact for the deploy.

The Go version is go.mod's `toolchain` line (Go 1.26.12 since 2026-12-22),
which CI and local builds both use; the image builds with the newest Go 1.26.
Go supports its two newest releases, so move up when a new one comes out and
govulncheck starts failing. The check also runs every Monday
(`.github/workflows/vulnerabilities.yml`), so a newly found problem shows as a
failed run, which GitHub emails, rather than on the next deploy.

**deploy** job (after test and image, never for a pull request, nor for
documents alone): SSH to the server with a dedicated key, sending the image.
Deploys run one at a time in their own concurrency group, so a PR's tests
never hold one up. The server forces the command
`/srv/infra/scripts/deploy.sh tariff` whatever is asked for; the job asks for
`load-image` and sends the image on stdin. The script pulls `master`, and if
the image's revision label is the commit it pulled, loads it and restarts
`tariff` and `tariff-sandbox` without building (a few seconds; building on
the 2-CPU server beside the live app took about 5 minutes). Any other image,
or none, and it builds there as before (server repo, `scripts/deploy.sh`,
2026-10-23). It then checks `https://tariff.pardy.ie/healthz` for up to two
minutes, and fails if the app isn't healthy by then. Its secrets are
`DEPLOY_HOST` (empty, and the job skips itself with a notice), `DEPLOY_USER`,
`DEPLOY_SSH_KEY` and `DEPLOY_KNOWN_HOSTS`; all are set, so every push to
`master` that changes code deploys.

**Update log** (`.github/workflows/log.yml`), after a merge to `master` that
added log lines: moves them from `knowledge/log/` into `knowledge/log.md` and
pushes, with the `LOG_TOKEN` secret ([the log](../log/README.md)).

# The self-hosted server

The app runs as the `tariff` service in the shared server setup: Docker
Compose behind Caddy, built from a clone of this repo at
`/srv/apps/tariff-calculator`, and served at `${TARIFF_HOST}`
(`tariff.pardy.ie`).

The old Render address, <https://trampoline-tariff-calculator.onrender.com>,
is now a Render static site built from
[tariff-redirect](https://github.com/jackpardy/tariff-redirect). It sends
visitors to the same path here, keeping any `#share=` link. Routines saved in a
browser under the old address stay there.

See the server bundle (private repository):

- [GUIDE.md](https://github.com/jackpardy/server/blob/main/GUIDE.md): setup, deploy on push, backups, retiring Render
- [CONTRACT.md](https://github.com/jackpardy/server/blob/main/CONTRACT.md): paths, services, ports and env vars

# Competition storage

**Live on tariff.pardy.ie since 2026-10-06.** The server has the volume and
`DATA_DIR`, the app created `tariff.db` on start, the competition pages work
at `/competitions`, and the nightly backup includes the database (checked the
same day). The routine tools link to the pages.

[Competitions and clubs](../features/competitions/index.md) are stored in one
SQLite file, `tariff.db`, in `DATA_DIR`. Unset, storage is off: the
calculator works as ever and the competition pages answer "Not available
yet". Set (and writable), they work at `/competitions`, and the app deletes
expired competitions and clubs every 6 hours. The routine tools link to
them.

On the server, the `tariff` service mounts `/srv/data/tariff` at `/data` with
`DATA_DIR=/data`. The directory is owned by uid 1000 (the image's `app` user),
mode 700. The nightly backup copies the database with `sqlite3 .backup`, which
stays consistent while the app writes, and `scripts/restore.md` puts it back.
These are in the server repository (CONTRACT.md "Tariff calculator storage",
GUIDE.md section m).

**Rolling back.** The app won't open a database that a newer version has
migrated further than it knows: it stops at start with an error saying so,
rather than write rows without the newer columns. To roll back past a
migration, restore the backup taken before the newer version ran. Uploads
of coaches' certificates are refused while the data directory's disk has
less than 1 GB free.

# A copy before migrating

When the app starts with at least one
migration to run on a database that already has data (not a new one), it
first writes a consistent copy beside it, with `VACUUM INTO`, named for the
migration about to run: `tariff-before-v59.db` in `DATA_DIR` is the
database as it was before migration 59. It keeps the newest two and deletes
older ones. A migration that fails rolls back by itself; this is for one
that succeeds and is wrong, which could otherwise only be undone from last
night's backup. If the copy can't be written, or the disk has less free
than the database's size plus 10% and 64 MB, the app **doesn't migrate**:
storage stays off, as for a failed migration (`/healthz` fails and the deploy
with it), with a log line saying why. It logs how long the copy took. The
copies hold everything the database does, so they are as secret as it is,
and the expiry job (every 6 hours) deletes any older than 14 days, as what
they hold may since have been deleted from the database. To put one back:
stop the app, move `tariff.db`, `tariff.db-wal` and `tariff.db-shm` out of
`DATA_DIR`, copy the `tariff-before-vNN.db` file there as `tariff.db` (owner
uid 1000, mode 600), start the app of the version **before** that migration
(the copy is at that version, and the newer one would migrate it again),
and look at it before anything else. Anything entered since the copy is
lost: the nightly backup, or the broken database moved aside, are the other
ways to look for it.

# Knowing when it breaks

The maintainer (`FEEDBACK_EMAIL`, with the email
settings; unset, nothing is sent and nothing breaks) is emailed, through the
same kept deliveries as other emails, when:

- a handler panics, or a page is answered 500 for an error nobody expected
  (not a link that leads nowhere, a closed deadline, a limit and the like,
  nor a visitor who left);
- a background job fails: the expiry job, the notifier's tick, the
  sender's workers, the sandbox's daily restart;
- the database doesn't open or migrate at start. The store is what's down,
  so this one is sent straight away, once, if the email settings exist, and
  not kept: if they don't, or the mail server is down too, it is only in the
  log (`COMPETITION STORAGE IS OFF`), and the health check and deploy fail
  as before.

The same problem (the same route and error text, or the same panic site)
is emailed once, then counted, and told again no sooner than an hour later
with how many times it happened since. At most 20 are emailed a day, then
one "more problems: see the log" email. An email says what (panic or error,
its message), where (the route's pattern and the method, or the job), when,
how often since last told, the app's version (the same one the pages send as
`X-App-Version`; the image's revision label isn't known to the running app)
and, for a panic, the first lines of the stack. It never has a path, a query,
form values or a name: error text has anything shaped like a secret link
(`/clubs/member/{token}`) or an email address taken out and is cut to 300
characters. The sandbox's say so in the subject and body.

The maintainer's page lists the last 20 problems, from memory (a restart
forgets them), under **Problems lately**. Emails failing (more than 10 in an
hour, usually the mail server) can't be emailed about: that is logged
(`EMAILS ARE FAILING`) and shown at the top of that page for as long as it
lasts. Still to do on the server: an outside uptime check and a restore drill
([roadmap](../roadmap.md#the-owners-on-the-server)).

# Notifications

[Notifications](../features/competitions/messages.md#notifications)
send email by SMTP with STARTTLS (ADR 0008 Decision 7), set by:

- `SMTP_HOST`, and `SMTP_PORT` (default 587);
- `SMTP_USERNAME` and `SMTP_PASSWORD`;
- `MAIL_FROM`, the sender, e.g. `ISTO tools <notify@tariff.pardy.ie>`;
- `PUBLIC_URL`, the site's address for links in emails (default
  `https://tariff.pardy.ie`);
- `MAIL_PER_SECOND`, the most emails sent a second (default 14, SES's
  production rate; set `1` while SES is in its sandbox).

Every email and push (desk messages, change notifications, replies,
confirmations, feedback) is kept in the `deliveries` table until it's sent,
and sent in the background, four at a time, emails no faster than that. Each
email has 30 seconds to go and each push 15; one that fails for a reason that
may pass is tried again for about an hour (seven tries), then kept as failed.
If the database can't be written (a full disk, a locked file), each worker
waits a second before trying again, then twice as long each time, up to 30
seconds, so nothing fills the log; sending goes on once it can. A delivery
that was sent, or failed, just then stays marked as being sent until the app
next starts, when it's sent again, so it may go twice.

**What's kept, and for how long.** A delivery is deleted the moment it's sent
(it holds names and the message). One that couldn't be sent is kept, without
its text, for 7 days, so the organiser can see who wasn't told and why; the
counts of a round of change notifications are kept as long. The counts of a
desk message are kept with the message. A deleted competition's deliveries
wait, unsent, while it can be put back, and are deleted with it. The expiry job, every 6 hours, does the deleting.

**Stopping.** On SIGTERM the app stops taking new deliveries and waits up to
20 seconds for those being sent at that moment, then logs how many were cut
off. Nothing waiting is lost: it's sent when the app starts again, and one
cut off part way may be sent twice. With the 15 seconds for requests a stop
can still take 35 seconds, so give the `tariff` service a
`stop_grace_period` of at least `40s` in the server's Compose file: not to
save the queue any more, but so the database is closed cleanly (Docker's
default of 10 seconds kills it first) and fewer emails go twice.

[Feedback about the app](../features/competitions/site-feedback.md#feedback-about-the-app)
goes to the maintainer's own page. Make its link on the server, once and
whenever it needs replacing (the last one stops working), and keep it to
yourself:

```sh
docker compose exec tariff /app/tariffCalculator maintainer-link
```

It prints the link, from `PUBLIC_URL` (the path alone without it). Run
locally, `DATA_DIR=./data go run . maintainer-link` does the same for a
local copy. `FEEDBACK_EMAIL`, if set, is where each piece is emailed as it's
sent too, and an email for each competition made; it needs the email
settings above. Without it, feedback and the competitions made are only on
the maintainer's page.

**Full or Light.** Feedback is **Full** to start with (a picture and a copy
of the page with every piece), for the demo and the dry run. Before real
entries open, switch it to **Light**: it's a setting on the maintainer's page
(**Capture**, then **Save**), kept in the database, not an environment
variable, so it takes effect at once with no deploy. Light keeps details and
a picture only when the sender ticks for it, with links and emails blurred,
and never a copy of the page. Check it on the live and sandbox maintainer
pages separately: each has its own. Feedback and what came with it is deleted
after 90 days.

Without `SMTP_HOST` and `MAIL_FROM`, email isn't offered. Phone push needs
nothing set: the app makes its push (VAPID) keys on first use and keeps them
in the database, so the nightly backup covers them (losing them stops push
to every phone already subscribed). **Email isn't set up on the server yet**
(2026-12-23). The provider is Amazon SES in its Ireland region
(decided 2026-10-09; Postmark if SES refuses). To set it up:

1. In SES (eu-west-1), add the domain `tariff.pardy.ie` as an identity.
2. Add its DNS records: the three DKIM CNAMEs; a custom MAIL FROM
   subdomain (e.g. `mail.tariff.pardy.ie`) with the MX and SPF TXT records
   SES lists; and `_dmarc.tariff.pardy.ie` TXT `v=DMARC1; p=none;`.
3. Ask for production access: low volume, opt-in, addresses confirmed by
   a link, a stop link in every email.
4. Create SMTP credentials in SES.
5. On the server, set `SMTP_HOST=email-smtp.eu-west-1.amazonaws.com`,
   `SMTP_USERNAME`, `SMTP_PASSWORD` and `MAIL_FROM`, and restart the
   service. Hetzner blocks ports 25 and 465 but not 587.
6. Test with a Gmail and an Outlook address: confirm, check it isn't in
   spam, and that SPF, DKIM and DMARC pass (Gmail's "Show original").
7. Optionally have SES send bounces and complaints to an email address.

# A lost organiser or club admin link

There are no accounts, so a competition's organiser link or a club's admin
link that is lost outright (not just mislaid: the page's own **Replace** works
while someone still has it), or that someone else replaced to lock its owner
out, can only be replaced from the server. Two
commands, run against the live database while the app runs:

```sh
docker compose exec tariff /app/tariffCalculator find "ucd"
docker compose exec tariff /app/tariffCalculator new-admin-link club <id>
docker compose exec tariff /app/tariffCalculator new-admin-link competition <id>
```

`find` lists the competitions and clubs whose name has the words in it (case
and accents ignored): the kind, the name, a competition's date and number of
entries or a club's last use and members, and the id. Nothing secret is
printed. A rehearsal copy of a competition is marked "(rehearsal copy of X)",
a kept set-up "(set-up kept)", a deleted competition or club "(deleted 3 Mar,
goes 17 Mar)", and a rehearsal copy's clubs aren't listed:
no club link opens them, and `new-admin-link club` refuses them.
`new-admin-link competition` for a rehearsal copy or kept set-up says what it
is and asks for the name again, even with `--yes`. `new-admin-link` asks for the name to be typed back (`--yes` skips
that), replaces the link (the old one stops working at once, as the page's
**Replace** does), prints the new one once (from `PUBLIC_URL`) and writes a
line in the competition's or club's **History**: "The maintainer replaced the
admin link, at the organiser's request" (or the club's), so it can't happen
silently. Helpers' links, role links, club and individual links and everyone's
personal links keep working. Neither command starts the expiry job or the
web server.

**Check that the person asking really is the organiser or the club's admin
before you run it:** anyone with the new link is the organiser. The app can't
tell; you can (someone you know, the competition's own email or website, the
club's committee). Send the link only to them, by a way you trust.

The running app looks every link up by its hash on each request and counts
only its own writes for its page cache (`store/changes.go`), but nothing it
caches holds the link, so the new link opens and the old one stops on the
next request, without a restart (`TestAdminLinkReplacedFromAnotherProcess`).

**Someone says they're locked out.** The old link's page lets them tell you
([how it works](../features/competitions/links.md#a-replaced-admin-link)):
you're emailed, and what they wrote is on your page, marked "Locked out". You're
emailed when any admin link is replaced, too, and your page lists them under
**Admin links replaced** with the command to run. A link is also replaced to
shut someone out, so check who's asking before you run it, using contact
details you already have rather than the ones they gave.

# Someone deleted a competition

A deleted competition is closed to everyone but kept for 14 days
([how it works](../features/competitions/copying-and-deleting.md#deleting-a-competition-and-putting-it-back)),
so no backup is needed. You're emailed when it happens (`FEEDBACK_EMAIL`),
and it's on your page (`/site/…`) under **Deleted competitions and clubs**. A
club its club admin deletes is kept the same way
([deleting a club](../features/competitions/copying-and-deleting.md#deleting-a-club)): do the
same, with `new-admin-link club <id>`.

1. Speak to the organiser, using contact details you already have, not any
   in the request: whoever deleted it wrote that.
2. If they want it back and their link still works, they open it and tap
   **Put it back**. You can do the same from your page.
3. If their link was replaced before it was deleted, `find` its name (it's
   marked "(deleted 3 Mar, goes 17 Mar)"), run `new-admin-link competition
   <id>` and send them the new link: whoever deleted it is locked out, and
   the new link opens the page to put it back.
4. If they didn't delete it, they should replace the admin link in Settings
   too, unless you just made it.
5. If they asked for it to be deleted now and confirm it to you, **Delete it
   now** on your page deletes it for good. The button is there only when
   it's been asked for. Backups keep it about a week longer.

After the 14 days only a [nightly backup](#competition-storage) has it.

# Garbage collector

What the app keeps in memory is small (about 14 MB with the demo), but a
page can make 10 to 100 MB of garbage on the way, so at Go's defaults the
collector ran 14 times a second under load. The app sets its own defaults
(`gcDefaults` in `main.go`): `GOGC=300` (the heap grows to four times what's
kept before a collection) and `GOMEMLIMIT=400MiB` (it collects sooner rather
than grow past that), or half the container's memory limit where that's
less (read from `/sys/fs/cgroup/memory.max`, or cgroup v1's
`memory.limit_in_bytes`): 64 MiB in a 128 MB container. Half,
as SQLite's memory, the program itself and the like are outside the
collector's count (about 35 MB in the load test). Before
6 December 2026 the app didn't know of the container's limit, so in a burst
the heap grew past 128 MB and the container was killed. The reviewer
measured these cutting each page's processor time by a third or more.
Setting `GOGC` or `GOMEMLIMIT` in the environment overrides them. The live
service has `mem_limit: 512m` and sets `GOMEMLIMIT=400MiB` (since 2026-12-06).

A limit is only safe if what the app holds stays well under it, and in a
burst that's set by how many pages are being worked out at once: each holds
a few megabytes while it is (copies of the competition's entries and cards).
So pages under a link (`GET` and `HEAD`) take turns, two per processor at
once (`web/pagegate.go`, four on the server), and the rest wait holding next
to nothing; a tap, a form or anything else sent (`POST`) never waits behind
them. What the app keeps after each collection then stays around 15 to
20 MB however many people open their pages together
([load test](#memory-in-a-burst-6-december-2026)).

# Demo competition

`tariffCalculator demo` (`go run . demo` from a checkout) fills the storage in
`DATA_DIR` with a made-up competition to show the tools off, prints the links
to open, and stops; it needs `DATA_DIR` set. It is "ISTO 2027 (demo)": 25
student clubs with coaches and about 400 gymnasts (6 entering on their own),
BUCS L7 to L1 (men and women apart), tumbling and DMT, and synchro in three
events of grouped levels (L6/L7, L4/L5, L1/L2/L3, mixed pairs, up to four a
club, about a third with a gymnast from another club, at the level the
pair's individual levels give). Coaches sign off most
entries, about 7% of routines are deliberately careless so the dashboard and
cards show problems, members offer to judge, and the organiser adds their own
judges. The timetable runs Friday to Sunday, 09:00 to 17:30, on Panels 1–3,
Track 1 and DMT 1: a 30-minute general warm-up on every area at 09:00, an
hour's lunch, and on Sunday synchro, an hour's display taking the whole
venue, fun synchro and awards. It's planned with its officials rota (HD
judges included) and published. Everything goes through the real pages
in-process (package `demo`), so it is only as right as they are. Each run makes
a new competition with new names; the links it prints are the only way in.

Locally: `DATA_DIR=$(mktemp -d) go run . demo`, then serve the same
`DATA_DIR`. On the server, only when the maintainer asks (it puts made-up
people in the live database, deleted 120 days after the competition's date
like any other, its set-up then kept 3 years): `docker compose exec tariff /app/tariffCalculator demo` from
the server's compose directory, then open the printed paths on
`https://tariff.pardy.ie`.

# Sandbox: sandbox.tariff.pardy.ie

The [sandbox](../features/sandbox.md) ([ADR 0016](../../docs/adr/0016-sandbox.md))
is the same image run a second time, never the live site. **Live at
<https://sandbox.tariff.pardy.ie/sandbox> since 2026-10-22**: the
`tariff-sandbox` service (server repo PR #3), deployed with `tariff` (the
server's `deploy.sh tariff` rebuilds and restarts both), a CNAME in
Cloudflare (DNS only), first reset the same night (19 seconds). How it was
set up:

1. **A second service** in the server's Compose file, beside `tariff`: the
   same image and build, with `SANDBOX=1`, its own data directory (e.g.
   `/srv/data/tariff-sandbox` mounted at `/data`, owned by uid 1000, mode
   700, with `DATA_DIR=/data`), `PUBLIC_URL=https://sandbox.tariff.pardy.ie`,
   the same `stop_grace_period`, and **no** `SMTP_*`, `MAIL_FROM` or
   `FEEDBACK_EMAIL` (nothing would be sent anyway: sandbox mode drops it,
   feedback and competitions made included). The one exception is
   [the email when something breaks](#knowing-when-it-breaks): give the
   sandbox `SMTP_*`, `MAIL_FROM` and `FEEDBACK_EMAIL` too and it emails
   those, marked `[sandbox]`, sent straight away (it has no deliveries
   sent), and nothing else.
   The nightly backup needn't include it: nothing in it is kept.
2. **DNS**: a record for `sandbox.tariff.pardy.ie` pointing at the server
   (e.g. a CNAME to `tariff.pardy.ie`), unless a wildcard `*.pardy.ie`
   already covers it.
3. **Caddy**: a site block for `sandbox.tariff.pardy.ie` passing to the
   sandbox service's port, as the `tariff` block does. Caddy gets its HTTPS
   certificate by itself once the DNS points at the server.
4. **Its maintainer's link**, in the sandbox service, kept to yourself:
   `docker compose exec tariff-sandbox /app/tariffCalculator maintainer-link`
   (the service's name as you called it). Feedback from the sandbox is on
   that page only.
5. **The first reset**: open that link and press **Reset the sandbox** (about
   half a minute), or `docker compose exec tariff-sandbox
   /app/tariffCalculator sandbox-reset` (it runs only where `SANDBOX=1` is
   set, as in the sandbox service, so it can't seed made-up clubs into the
   live one by mistake). Until then the start page,
   `https://sandbox.tariff.pardy.ie/sandbox`, says it's being set up.

After that, reset it from the maintainer's page whenever it wants a fresh
copy; the old one works until the new one is ready. Don't run
`sandbox-reset` while a reset from the page is under way: the two don't
know of each other. The competition on the day restarts its day by itself
every fourth day (checked at start and hourly), or at once with **Restart
the day**. Locally: `SANDBOX=1 DATA_DIR=$(mktemp -d) PORT=8081 go run .`,
then `maintainer-link` and a reset against the same `DATA_DIR`.

# Load test

`cmd/loadtest` acts as the people at a competition, to see how the app holds
up before the dry run. It reads a list of pages, one person's a line, which
`tariffCalculator demo -pages FILE` writes alongside the demo (every member's
My competition page, the gymnasts entering on their own, every coach and
club, the organiser's On the day page and the venue screen). Then, at once:

- a **burst**: every person opens their page within `-burst` (as after a
  desk message or a push to everyone);
- **steady use** for `-steady`: each opens it again every `-think` or so,
  `-staff` people reload On the day every 10 seconds, and `-screens` venue
  screens refresh every 30 seconds;
- **taps**: every `-taps`, a gymnast checked in or cleared (from the first
  day's area pages, where the check-ins are) and a card marked checked or
  unmarked. Check-ins aren't in the tables the pages' cache is worked out
  from, so only the card taps change it: each moves the competition's count
  and the next page opened works its facts out again, as a change on the
  day would. Each card marked is unmarked by the next tap on it; after the
  report, every card tapped is unmarked (not counted in the figures).

It ends with each kind of page's loads, failures, median, 90th and 99th
percentile and slowest time. **Never point it at the live site**: the taps
change the competition, and the demo's made-up people would sit in the live
database. Run it against a test copy: its own `DATA_DIR`, seeded with the
demo, on a port of its own.

```
DATA_DIR=/tmp/lt go run . demo -pages /tmp/lt/pages.txt
PORT=8090 DATA_DIR=/tmp/lt GOMAXPROCS=2 go run .
go run ./cmd/loadtest -base http://localhost:8090 -pages /tmp/lt/pages.txt -people 400 -burst 2s -steady 40s -think 10s -taps 2s
```

On an M2 laptop held to two cores (`GOMAXPROCS=2`, like the server's two
shared processors), 19 October 2026, the full demo (700 entries), 400 people
all opening their page within 2 seconds, then 40 seconds of steady use, a
tap every 2 seconds; each run on a fresh copy of the same demo, twice before
and twice after the changes of that day (a check-in or other change the
pages don't read keeps their cache, no write lock to open a page, four
database connections, the garbage collector's defaults (above), and the
heaviest pages' work done once):

| | Before (5401983) | After |
|---|---|---|
| Gymnasts' pages in the burst | median 85–175 ms, 99% within 430–744 ms, slowest 0.6–0.9 s | median 3–4 ms, 99% within 72–77 ms, slowest 80 ms |
| Gymnasts' pages after it | median 9 ms, 99% within 93–156 ms, slowest 0.26–0.5 s | median 6 ms, 99% within 14 ms, slowest 17–22 ms |
| Clubs' and coaches' pages in the burst | median 111–654 ms, slowest 0.34–0.89 s | median 6–7 ms, slowest 16–82 ms |
| On the day | median 20–30 ms, slowest 0.26–0.5 s | median 14–15 ms, slowest 66–94 ms |
| Taps | median 5–7 ms | median 6 ms |
| The server's processor time, all of it | 26 s | 15 s |
| The server's memory at most | 150–194 MB | 175–179 MB |

Those runs (19 October) tapped check-ins only, which never changed the
cache, so the "After" numbers are for pages with the cache never rebuilt;
the load test now rebuilds it with every card tap (2026-12-06), so run it
again before comparing.

None failed either way. Twice the crowd, 800 people within 2 seconds, each
opening their page again every 5 seconds or so and a tap every second:
before, the burst's median was 959 ms and its slowest 6.1 s, the server used
68 s of processor time and up to 641 MB; after, 11 ms and 105 ms, 31 s and
190 MB.

## Memory in a burst (6 December 2026)

On the server that day (a test copy, 400 people within 2 seconds, a card
tap every 2 seconds) the container, held to `mem_limit: 128m`, was killed
for running out of memory in the burst; with no limit it peaked at 314 MB.
What the app holds grew with how many pages were being worked out at once
(each a few megabytes), and a burst on two processors queues hundreds; the
collector, told 400 MiB, let the heap grow to four times that. So pages
now [take turns, and the collector keeps to half the container's
limit](#garbage-collector).

The same M2 laptop, `GOMAXPROCS=2`, the full demo, each run on a fresh copy:
everyone opening their page within 2 seconds, 40 seconds of steady use,
each opening it again every 5 seconds or so, and a tap every second (card
taps rebuild the cache). "After" is with `GOMEMLIMIT=64MiB`, what the app
now picks in a 128 MB container (the laptop has none). Memory is the peak
footprint from `/usr/bin/time -l` (close to what the container counts;
the resident size, which also counts the program's own file, is about
25 MB more); two runs each for 400 and 800:

| | Before (669d781) | After |
|---|---|---|
| **400 people**: memory at most | 174–183 MB | 102–103 MB |
| Gymnasts' pages in the burst | median 3–6 ms, slowest 116–145 ms | median 4–5 ms, slowest 100–117 ms |
| Processor time | 24 s | 24–25 s |
| **800 people**: memory at most | 291–306 MB | 99–103 MB |
| Gymnasts' pages in the burst | median 66–85 ms, slowest 218–240 ms | median 84–103 ms, slowest 199–329 ms |
| Processor time | 34 s | 36–37 s |
| Card taps | median 4 ms, slowest 8–9 ms | median 4 ms, slowest 12–34 ms |
| **1600 people**: memory at most | 947 MB | 99 MB |
| Gymnasts' pages in the burst | median 5.5 s, slowest 17 s | median 1.3 s, slowest 4.7 s |
| Card taps | none got through in the 42 s | median 9 ms, slowest 16 ms |
| Processor time | 81 s | 82 s |

None failed. Memory no longer grows with the crowd: what the app keeps
after each collection stays around 15 to 20 MB, and taps don't wait behind
the pages. The tighter limit costs a little: at 800 people the burst is
about 20 ms slower in the middle and the processor does about 8% more; with
the turns alone and the old 400 MiB (the laptop's default), 800 people
peaked at 174–175 MB with the burst's median 57–60 ms. The limit alone,
without the turns, was worse than neither: 800 people with
`GOMEMLIMIT=96MiB` on the old app peaked at 476 MB, the burst's median 2.3
s, as the collector ran without end while the queue grew.

**On the server**, the same day, with that version and the live settings
(512 MB, `GOMEMLIMIT=400MiB`), a test copy in a container of its own and the
load test run beside it:

| | 400 people | 800 people | 1600 people |
|---|---|---|---|
| Memory at most | 121 MB | 154 MB | 245 MB |
| Pages in the burst, median | 0.27 s | 1.1 s | 2.2 s |
| Failed | none | none | none |

At 1,600 no card tap was answered before the run ended. ISTO is a few hundred
people, so there's room. Held to 128 MB it survived 800
people too, but took about 0.8 s a page as the collector ran so often, which is
why the limit stays at 512 MB. Run it again after a change to what the day's
pages work out: the steps above in a second container or on a spare port, never
the live one, with `-base` pointing at it from a laptop if it's to count the
network and compression.
