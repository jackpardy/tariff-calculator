# Update log

New lines start as files in [log/](log/), one per change, and are moved here, under their dates, after they merge ([how](log/README.md)).

## 2026-12-23
* **Fix**: The sandbox's competition open for entries [opens again](features/sandbox.md#reset-and-the-rolling-day) even where a visitor had replaced its admin link before that was refused, as on the live sandbox, and the start page's link opens it again.
* **Update**: [How it works](guide/how-it-works.md), a short start for anyone who has never used the site: a few steps for each role, with pictures. Nothing on the site links to it yet, as the owner asked.
* **Update**: The competitions guide, grown to 16,000 words, is now [a guide for each role](guide/index.md) at about half the length: gymnast, coach, club, organiser, timetable, on the day, and links and what's kept. Each starts with what to do; the finer behaviour is in [features](features/index.md). Every guide's PDF is rebuilt, and `TestGuidePictures` takes the pictures again.
* **Update**: [The sandbox's competition open for entries opens again by itself](features/sandbox.md#reset-and-the-rolling-day) once it has closed, so a visitor can always enter it: it had stood closed since 12 November.
* **Update**: [The Routine Builder says what it's for](features/routine-builder.md) in one line, to someone with nothing made yet.
* **Update**: The documents gone through against the app, page by page. The competitions page, grown to 3,858 lines, is now [a folder](features/competitions/index.md) with a page for each part. The [roadmap](roadmap.md) and [open questions](open-questions.md) say where things stand today, with what was finished moved to Done and the ideas nobody has decided on listed apart; [deploy](operations/deploy.md) has CI as it is and the load test on the server; the [glossary](glossary.md) has the competition words. Facts that had gone stale were put right (time and size limits, page widths, menu names, what the browser tests cover, and in the [competitions guide](guide/organiser-guide.md) a replaced link and what counts as a problem), and the repository has a README.
* **Update**: [CI](operations/deploy.md#ci) checks the documents' links (`scripts/check-docs.py`): each leads to a page and a heading that's there, and each folder's index lists its pages.
* **Update**: [Deleting a club](features/competitions/copying-and-deleting.md#deleting-a-club) now closes it at once and keeps it for 14 days, as a competition is: the club admin link or the maintainer puts it back as it was, and what it sent stays in each competition until it goes for good. [A replaced admin link](features/competitions/links.md#a-replaced-admin-link), a competition's or a club's, says when it was replaced and with which link instead of "Link not found", and lets whoever is locked out tell the maintainer, who is emailed about each and sees them listed (migration 61, [ADR 0004](../docs/adr/0004-server-storage-secret-links.md) note).
* **Update**: [The sandbox's start page links always work](features/sandbox.md#reset-and-the-rolling-day): a visitor can't replace or remove them, and what they delete is back a day later.
* **Update**: [Your own levels come first](features/competitions/opening-and-closing.md#a-new-level-from-the-new-competition-form) on the new-competition form and in Settings, as feedback was that they were missed.
* **Fix**: An entry the organiser [accepts late](features/competitions/opening-and-closing.md#when-entries-changes-and-sign-offs-close) can be signed off after sign-offs close, and a gymnast on their own can still name their coach for it.
* **Fix**: Once a coach's approval is [withdrawn](features/competitions/clubs.md#coaches), the gymnast, the comp sec and the club's coaches see their sign-offs don't count, as the organiser does, and another approved coach is asked to sign.
* **Fix**: A [delay](features/competitions/timetable.md#what-if-theres-a-delay) that runs past midnight says "the next day", and can't be kept in the draft timetable.

## 2026-12-22
* **Update**: [Publishing](features/competitions/timetable.md#the-timetable) a timetable that has someone in two places at once says who first.
* **Update**: Once entries have closed, a [club link](features/competitions/links.md#club-roles-and-links) enters no new club, unless late entries are taken; and its notice says what members can do.
* **Update**: A [desk message](features/competitions/messages.md#messages-from-the-organisers-desk) to chosen people says who it's for, on their club's and coach's pages and in their emails.
* **Update**: [Add to routine](features/routine-builder.md#changing-a-skill-in-its-card) stays under the finger once pressed, and a double tap adds a skill once.
* **Update**: Smaller fixes: nobody confirms their own synchro pair; an event is offered only the areas it can go on; "1e3" isn't an amount; CSV files open in Excel with accents; the plan counts people, and a day that runs over says by how much; a twist jump repeats whichever way it's ticked; sharing asks on the page.
* **Update**: Every page is [usable on a phone](architecture/ui.md#fields-and-taps-on-an-iphone), the organiser's too: fields, dropdowns and folds are tall enough for a finger, choices no longer run together, and nothing goes past the edge.
* **Update**: On an iPhone, names and skills are left as typed, not corrected; the current tab is always in view; and a page fresh from the server never says "You're offline".
* **Update**: [Find a name](features/competitions/the-day.md#on-the-day-flights-started-and-finished) on the day, on a phone, shows who it found right under the search.
* **Update**: On an iPhone, Safari no longer zooms the page in when a [small field](architecture/ui.md#fields-and-taps-on-an-iphone) or a button is tapped.
* **Update**: On the day, [a double tap](features/competitions/the-day.md#double-taps) on Started, Next gymnast and a flight's other buttons counts once.
* **Update**: On the day, [check-in buttons stay where they are](features/competitions/the-day.md#on-the-day-flights-started-and-finished): a second tap on Here leaves the gymnast here, and Undo is on the row's second line.
* **Update**: A new helper link, [Marshals](features/competitions/links.md#the-marshals-link), runs On the day and nothing else.
* **Update**: Desk messages can go to [everyone](features/competitions/messages.md#a-message-to-everyone), and put the same words on the venue screen.
* **Update**: Names on [the venue screen](features/competitions/the-day.md#the-venue-screen) are bigger: a card with nothing on is all what's next, a TV stood on its end is laid out for it, and a list shows more of a flight's names where there's room.
* **Update**: The timetable's [Move a gymnast](features/competitions/timetable.md#the-timetable) and the other forms on a flight stay inside its card.
* **Update**: A coach's page has **Sign off the N waiting →**, which goes through their waiting entries one after another with a way to skip, and lists those first.
* **Update**: A competition's club link offers **Create your club →** to someone without one; the new club is entered at once and its page says so under the admin link notice, or why it wasn't.
* **Update**: Just after joining a club, a member's page says to send themselves its link, with **Copy my link**.
* **Update**: Each saved link on Competitions and clubs has **Remove from this device**, which asks first and takes it, with its offline pages, out of this browser only.
* **Update**: Each group of levels has **Tick all** (then **Untick all**) and a count of those ticked.
* **Update**: On a club's page for a competition, **Take a member out** sits beside **Enter a member**.
* **Update**: [Organisers' entries page](features/competitions/entries.md#dashboard): a card waiting for a coach's sign-off is no longer counted as a problem, and the Problems column says what's wrong in a few words.
* **Update**: [Organisers' entries page](features/competitions/entries.md#dashboard) shows what needs doing as tiles above the list, each opening what it counts.
* **Update**: [Concerns and messages](features/competitions/entries.md#dashboard) about an entry show at the top of its page, answered from there.
* **Update**: [While a competition is private](features/competitions/opening-and-closing.md#going-live), going live comes first on its entries page.
* **Update**: [Counts](features/competitions/entries.md#dashboard) of one say one: "1 entry", "1 skill", "1 club".
* **Update**: [Going to the Routine Builder](features/competitions/members.md#a-member) from an entry form and back keeps everything on the form; the builder says which entry it's for, checks against its level, and Use this routine goes back with it chosen
* **Update**: a member who hasn't entered sees "You haven't entered yet" first, with a button for each discipline; My competition shows once there's something of theirs on it
* **Update**: an entry form lists the skills of each set routine under its choice
* **Update**: [Deleting a competition](features/competitions/copying-and-deleting.md#deleting-a-competition-and-putting-it-back) closes it at once and keeps it 14 days, to put back as it was; deleting it sooner has to be asked for, and only the maintainer can ([what to do](operations/deploy.md#someone-deleted-a-competition))
* **Update**: when the database can't be written, the background sender now waits before trying again, longer each time, instead of looping without end and filling the log ([sending](operations/deploy.md))
* **Update**: a database error while someone asks again to enter late is reported as one, not as "That can't be asked for now" ([late requests](features/competitions/index.md))
* **Update**: two phones marking the same gymnast, official or flight at the same moment can no longer leave the wrong tap standing; the store checks as it writes ([taps on the day](features/competitions/index.md))
* **Update**: the Late requests page says when the requests' messages can't be read, instead of showing the requests with none ([late requests](features/competitions/index.md))
* **Update**: every page is sent with a Content-Security-Policy that keeps what it loads and sends to this site, as secret links are kept in the browser ([HTTP routes](architecture/http-routes.md))
* **Update**: Go 1.26.12 and golang.org/x/net v0.64.0, for five known problems in Go's standard library that govulncheck found, which stopped the next deploy; the check now runs every Monday too ([CI and deploys](operations/deploy.md#ci))

## 2026-12-06
* **Update**: [Tests](architecture/testing.md) start from a copy of an already-migrated database instead of running every migration for each one, so the store and web tests open in milliseconds, and CI's race run is much shorter (it also skips the demo seed, which the plain run still covers).
* **Update**: Refactoring and optimisation pass: the timetable and rota planners precompute invariant per-run data, dense person indices and parsed person-rule clocks (cutting `BenchmarkPlanStaffed` by ~5× and `BenchmarkRota` by ~2.6×); the organiser's admin gate keeps the competition on the request instead of reading it twice; sent coaches' qualifications, late-request threads, approved-coach checks and member club/late lookups are batched; late-request policy checks run inside their write transactions; `factCache`, `fixCache`, `store` write counters and the rate limiter are bounded/swept; background notification, expiry and sandbox loops cancel cleanly on shutdown with panic recovery; entry SQL column lists and POST history middleware are deduplicated; `competitionPages` rate limiters are grouped and the longest club/dashboard/day handlers are split into focused helpers; frontend builder tabs, competition `<main>` landmark, share-link decompression cap, feedback screenshot URL cleanup and venue screen refresh/resize guards are tightened.
* **Update**: The app's [memory is bounded in a burst](operations/deploy.md#garbage-collector), however many people open their pages together: pages under a link take turns, two per processor at once, while taps and anything sent never wait behind them, and the garbage collector keeps to half the container's memory limit (64 MiB under `mem_limit: 128m`) instead of 400 MiB, which the server's container was killed for passing in the load test; the [load test's](operations/deploy.md#load-test) numbers are measured again with the cache rebuilt by card taps.
* **Update**: Fixes from an outside code review: sending a club's coaches now says what was done: coaches sent, or [taken back](features/competitions/index.md) when none ticked (or none that sign off) leaves those sent before taken back, recorded in the club's history ("Coaches taken back: the organiser no longer has them."), and "No coaches sent." only when nothing changed; the [offline copies](features/competitions/the-day.md#offline) keep pages only, not certificates, CSVs or calendars, and phones drop the ones kept before; a data race in the pages' facts cache, the start-up order of the sandbox flags and the expiry job, and a query per entry in the notifier are fixed; the runtime image is Alpine 3.23; CI runs the tests again with the race detector (the browser tests skip themselves under it) and no longer deploys for `.claude/` or the guide's PDF script; the [load test](operations/deploy.md#load-test) now changes a watched table, so it rebuilds the pages' cache; the routine tools' link to Competitions and clubs is no longer described as missing.

## 2026-12-05
* **Update**: A [tumbling or DMT level renamed](features/competitions/entries.md#events-and-synchro) on Settings, its line typed over in place, now takes its entries (checks and sign-offs kept), its men and women split, its limit and its flights in the planned and published timetables with it, as a renamed trampoline level does; the notice says "Tumbling Novice is now Tumbling Starter: its 2 entries moved with it."
* **Update**: A [trampoline level renamed](features/competitions/entries.md#events-and-synchro) in Settings renames its flights in the planned and published timetables too, so nothing shows as moved; a level taken away (there or on Events) now shows on the Flights card as a problem and in the Settings notice, with no seat problems for its flights, and its flights are left for the organiser.

## 2026-11-30
* **Update**: The new-competition form's [Your own levels](features/competitions/opening-and-closing.md#a-new-level-from-the-new-competition-form) group is always shown, with a **+ New level** button: the form is kept, you make the level on the Requirements page and come back with everything restored and the new level ticked; a refused form also keeps its own levels ticked.
* **Update**: An organiser can [change the trampoline levels](features/competitions/entries.md#events-and-synchro) after creating the competition: built-in and own levels added or taken away, and an own level replaced by the browser's latest copy, its entries checked against it at once (sign-offs and checks kept); a renamed copy takes its entries, limit, the split, the timetable's setup and the ask about judges' levels with it.
* **Update**: Saving on the [Requirements page](features/competitions/index.md) closes the editor, scrolls to the saved level or requirements and picks it out for a moment; before, a new level stayed open and turned into an "Edit" form.

## 2026-11-16
* **Update**: [Late requests and removal by the club](features/competitions/opening-and-closing.md#late-changes) now meet: removing a member, taking them out or deleting the club withdraws their open late requests (no fee, the organiser told), accepting one for an entry that is out is refused, an accepted partner change clears the new-partner flag (which the organiser can also mark dealt with), asking for sign-offs again reaches late requests, a member's own send sends only their own entry and offer, a member asking again no longer pulls a sent request back, the late page ignores entries let in over the limit, and the maintainer's `find` and `new-admin-link` leave a rehearsal copy's clubs alone.

## 2026-11-15
* **Update**: A test of the timetable's out-of-date forms looked for the word "Sunday" on the page, which every page now carries on a Sunday in its made-at time, so it failed (and so did every pull request) on Sundays; it now compares the page with that time left out, and [testing](architecture/testing.md) says not to assert on text the real clock can put on a page.

## 2026-11-13
* **Update**: [What's kept and for how long](features/competitions/copying-and-deleting.md#whats-kept-and-for-how-long): one public page, `/privacy`, linked from the foot of the home page and `/competitions` and from a short note on every page that takes names or an address (making a competition or club, joining, a club's Settings, entering on your own, a coach's certificate, Tell me about changes, the Feedback form), now says what the app keeps about people, who sees it and when it's deleted, and the sandbox's banner says only its practice copy is reset. [ADR 0018](../docs/adr/0018-site-feedback.md) (feedback) and [ADR 0019](../docs/adr/0019-messages-and-late-requests.md) (messages and late requests) written, the ADRs' "Amended by" lines and the architecture index brought up to date, ADR 0004 and `store.go` corrected on which links are kept in plain text, and the overview, testing, operations, rule-type and roadmap lines that had fallen behind corrected. Migration 59 indexes the columns a member's page, a pair's entries and the expiry job's deletes searched whole tables for, a competition can't be made or copied with a first day more than two years ahead, a removed member's or coach's (or a deleted club's) email and push addresses are deleted with them and an unconfirmed email after 7 days, and a Feedback picture no longer shows a `<noscript>`'s raw tags.
* **Update**: [A lost organiser or club admin link](operations/deploy.md#a-lost-organiser-or-club-admin-link) can now be replaced by the maintainer on the server (`find "<words>"`, then `new-admin-link competition|club <id>`, which asks for the name typed back, writes a line in the History and prints the new link once; helpers', role and personal links keep working; a running server needs no restart); and the routine tools (the builder, Requirements, Compare, View and the tariff sheet) now have a quiet **Competitions and clubs** link, which reads **Your competitions and clubs** once the browser has saved links. Roadmap items 5 and 6 built.
* **Update**: [Know when it breaks](operations/deploy.md#knowing-when-it-breaks): the maintainer is emailed (`FEEDBACK_EMAIL`) when a handler panics, a page answers 500 for an unexpected error, a background job fails or the store won't open (sent straight away then), the same problem once an hour and at most 20 a day, never with a link or a name, and the last 20 are listed on the maintainer's page under Problems lately, with a warning when emails are failing; and the app now [writes a copy of the database before migrating](operations/deploy.md#a-copy-before-migrating) (the newest two kept, deleted after 14 days, a migration refused if the copy can't be made). The outside uptime check and the restore drill are still the owner's.
* **Update**: Every email and push is now [kept in the database until it's sent](features/competitions/messages.md#messages-from-the-organisers-desk) (migration 58), so a restart, a crash or a failed read loses or repeats no change notification; failures that may pass are tried again for an hour, each email has a 30-second limit, the confirmation email is sent in the background, emails go quoted-printable, a too-long push is trimmed rather than dropping the phone, and the dashboard says how the latest changes went, with who couldn't be told and why.
* **Update**: Anyone let in from a waiting list by a withdrawal or other change is now told (every action that moves entries on or off a list opens the notification window, and their page says so for a week); an entry let in over one event's limit is no longer let in over another's; the individual entry link is limited to 20 entries an hour per address; two blocks with the same name on a day are refused; and an event longer than any day is said so and offered men and women apart or a longer day.
* **Update**: [Feedback made safe](features/competitions/site-feedback.md#feedback-about-the-app): pictures and copies hide links and emails marked private (and any secret link, checked on the server), a copy can't load from elsewhere, feedback is deleted after 90 days with a Delete on each piece, and feedback is limited per address and per link.
* **Update**: [Copying a competition](features/competitions/copying-and-deleting.md#copying-a-competition): an organiser copies its set-up for another competition, or makes a private rehearsal copy with its entries that sends nothing and is deleted after 30 days; a finished competition's set-up is now kept for 3 years once its people are deleted at 120 days (ADR 0004 note).
* **Update**: The [sandbox](features/sandbox.md)'s morning now always has a flight on Panel 2 with who's up, however the day's entries fall: before, a day whose flights landed badly around 11:15 on all three panels could leave nobody up, which failed `TestSandboxSeed/on_the_day` now and then.
* **Update**: [Renaming a tumbling or DMT level](features/competitions/index.md) that judges' offers name now asks after saving whether to carry them over ("You renamed T2 to Tier 2. 7 judges said they can judge up to T2. Carry them over to Tier 2, or leave them for each judge to set again?", a tick per rename, none ticked): carrying changes every role's "up to" in every offer of the competition, including each member's own copy so a club's next send keeps the new name, and writes a history line; left alone it stays flagged, and the Officials page keeps offering it. A removed level is never carried.
* **Update**: The [roadmap](roadmap.md) rewritten short: where it stands, the dates, what is left before the dry run, before ISTO's entries open and before the day, what waits on others and on the server, what is not planned, the decisions that still hold, and one line for each thing built.

## 2026-11-11
* **Update**: [What a club removes stays with the organiser](features/competitions/entries.md#removed-by-the-club): a removed member's sent entries are kept, Removed by the club (out of the competition, but listed, on their page and in the history), a removed coach stays on Coaches with their sign-offs counting and **Ask for these to be signed off again**, deleting a club does the same, removing a member takes back their offers to judge or help (listed, out of seats), a pair whose partner is removed is flagged, a club can **Take out of this competition** a member's entries, offer or both, and the fees can charge for an entry removed after entries close (migration 56).
* **Update**: A page kept for offline use no longer loses its styles and scripts after an update, a page with no kept copy waits about 15 seconds for a slow server and its offline page has Try again, and a kept copy shown because of a slow server says so instead of "You're offline".
* **Update**: [Browser tests](architecture/testing.md#browser-tests-how-to-wait) no longer fail now and then on timing: the taps test waits for its offline sends to fail before the phone's clock moves, the card-edit tests wait out a page reloading, the sheet test loads the sheet once, and a failing step prints the requests the server answered; in the app, a control in a form htmx has just loaded works at once (not 20 ms later) and the card's form scrolling into view stops where it is when pressed, so a quick tap on a shape is no longer lost
* **Update**: [What if an official has to leave?](features/competitions/officials.md#what-if-an-official-has-to-leave) no longer puts anyone in two places (anyone moved is checked free first, and gives up their own real seat), no longer changes a flight that has ended, and no longer leaves an event with two chairs (a mover gives up all of their own event still to come, one person fills it, "from flight 2" where it starts part way); the page lists everything the result breaks, people in two places first, and "What's changed since you published" says which flights a part-run seat changed on. Found in the audit of 2026-11-10.
* **Update**: [A judge offering "up to" a level that has gone](features/competitions/index.md) (renamed or taken away) takes that role at no level, not every level; the offer says "Says up to T2, which isn't a level any more: ask them, or set it" on the Officials page and on the judge's own page, the seat dropdown gives the same reason, and a seat they already hold is reported.
* **Update**: [Late requests](features/competitions/opening-and-closing.md#late-changes): once new entries close, members, comp secs and gymnasts can ask to enter late (allowed by default, with its own fee; one tap from an entry never sent); every request reaches the organiser at once with its coach's sign-off, the old sign-off setting now holds back Accept until a coach signs, and the organiser can reply to a request without deciding it, the asker answering on their page. Clubs choose, in four separate settings all off by default, whether members send their own entries, changes, late changes and requests to enter late (otherwise the comp sec sends them), and an organiser can take only what clubs send; a turned-down late entry can be asked for again.
* **Update**: [A change saved but not sent before entries closed](features/competitions/opening-and-closing.md#when-entries-changes-and-sign-offs-close) no longer shows as the entry: the member's page, the club's Entries row and the coach's list show what the competition holds, with a line saying the change wasn't sent (an entry never sent says it isn't in the competition). With changes closing later, brand-new entries are refused on the member's and the comp sec's forms, and the notice after sending says what was sent and what was left out and why.
* **Update**: The [change history](features/competitions/links.md#helpers-links-history-and-concerns) no longer records changes that were refused: a handler says so with `noteRefused` (or `refuse`) instead of the gate guessing from the notice's wording, so a link with no name, a late change someone else decided first, or something already removed leaves no row, in a competition's history or a club's.
* **Update**: Uploads get 90 seconds to arrive: a coach's or judge's certificate or a feedback picture over phone data was cut off at 10 seconds and the page blamed the file; now a cut-short upload says the connection was too slow or dropped, and a file that is too big still says so ([HTTP routes](architecture/http-routes.md)).
* **Update**: A synchro pair now does one routine on the day: who's up steps through each pair once and ends after the last (it ran a second round that doesn't happen), the venue screen no longer shows pairs on for it, and a pair's own page gives one time; trampoline, tumbling and DMT keep two rounds ([competition entries](features/competitions/index.md)).
* **Update**: The venue screen no longer says "Finished for the day" for an area whose flight hasn't started: once any area has a tap that day, an untouched flight past its planned time is still to come (shown as on now, late) on every area; a day with no taps anywhere still runs on the plan.
* **Update**: Joining a club twice no longer makes a second member unasked: the join page lists the pages this phone already has at the club (several people can share one phone), a name the club has asks first ("Join anyway" to make the second), and a saved personal link replaces another saved one only when it is the same member's, so two members of one name are both kept ([entries](features/competitions/index.md)).
* **Update**: Requirements a person keeps on their page now follow them when they add another of their links to it and when the comp sec gives them a new link; before, both left them with nobody and the six-hourly tidy-up deleted them ([competition entries](features/competitions/index.md), [ADR 0013](../docs/adr/0013-requirements-with-the-person.md)).
* **Update**: An offer to judge or help that a club hasn't sent, or that changed since, counts as something to send: the club's page no longer says "All sent", the button counts it, the Judging and helping tab and the member's page say Not sent, Changed since sent or Sent, and the notice says "Sent 1 entry and 2 offers to judge or help" ([competition entries](features/competitions/index.md)).
* **Update**: [Stopping and errors](operations/deploy.md) made sturdier: on SIGTERM the app now waits for requests under way to finish before it closes the database; a page that panics answers "Something went wrong" instead of dropping the connection; a panic while a competition's facts are read no longer locks that competition's pages for ever; the expiry job runs only when serving, and `sandbox-reset` refuses to run without `SANDBOX=1`.
* **Update**: Messages to the organiser, their replies and the organiser's notes are shown only to the organiser's and everything links; the helper links (cards, chairs, timetable, venue screen) no longer read them on the dashboard, and still see the concerns helpers flag ([entries](features/competitions/messages.md#messages-to-the-organiser)).
* **Update**: Taps kept without signal are no longer lost while the app restarts (a deploy) or briefly fails: a 502, 503 or 504 counts as no signal, and another server error gives a tap up only after about five minutes, with a notice naming it and its buttons put back; a phone clock stepped back up to two minutes is no longer "in the future" ([taps without signal](features/competitions/index.md)).
* **Update**: A **Warm-up over** tap for the marshal between Started and Finished (roadmap 15's second part): a running flight says Warming up or Competing on [On the day](features/competitions/the-day.md#on-the-day-flights-started-and-finished), the venue screen and My competition, Correct the times takes the third time, lateness says when competing began, and **Real times today** sets each discipline's real minutes a competitor beside Setup's; it can be skipped, and is kept without signal like the other taps (migration 53).
* **Update**: [Flight times](features/competitions/timetable.md#flight-times) (roadmap 15, first part): Setup times warm-up and competing apart (warm-up per competitor, a least warm-up, competing per competitor, the changeover), an event can have times of its own, and Change the times gives one flight its own warm-up and competing. Every page and sheet says when competing starts. After planning a change is tried on the draft, moving later flights only as far as they must, and asks first when it breaks something, offering to plan again with the new times.
* **Update**: The vulnerability check passes again: `golang.org/x/net` 0.62.0 (two issues reached through the feedback page copy) and Go 1.26.11 (one in `net/http`), found by the November audit; without it no code change could deploy ([deploy](operations/deploy.md#ci)).

## 2026-11-10
* **Update**: [Roadmap](roadmap.md) item 15 scoped, not built: warm-up and competing minutes per competitor as two averages for each discipline and for an event of its own, a least warm-up, a flight's own warm-up and competing times set by hand, before planning or after it, and a change that doesn't fit as the timetable stands asking first and offering to plan again. A "Warm-up over" tap for the marshal, measuring warm-up and competing apart on the day, is its second part.

## 2026-10-23
* **Update**: The guides' PDFs link to each other's PDFs (routine-guide.pdf, competition-guide.pdf), not to pages on GitHub, and don't say they're also a PDF; the [features](guide/features.md) list is a PDF too, and pages with no PDF aren't linked in them (`scripts/guide-pdfs.py`).
* **Update**: The [competitions guide](guide/index.md)'s PDF rebuilt (it was behind its text since judges' levels by role, seat availability and problems, the timetable's changes since publishing, men and women apart on Entries, and synchro judging). [Features](guide/features.md): changing a skill in its card, removing with ✕ and Undo, the second routine shaded side by side (or not), the picker's categories, the timetable's changes since publishing, judges' levels by role, synchro judging, who's free for a seat and seats that can't be held, men and women apart.
* **Update**: The Routine Builder's [skill categories](domain/skill-catalog.md#the-picker) (Jumps, Body landings, Singles, Doubles, Triples) start closed: a category's button opens its skills, and pressing it again closes it.
* **Update**: [A card being changed shows the change on its own head](features/routine-builder.md#changing-a-skill-in-its-card). While a skill is changed in its card, the card's head shows it as it will be, live (number, name or label, notation, tariff), tinted and marked "not saved", with **Update** and **Cancel** there in place of ↑, ↓, Edit and ✕; Cancel or Escape puts it back. Under the head come the shapes and **Add a label**, then **Change to another skill** (a result goes straight on the head), then **Build or adjust this skill**; the separate skill card shows only while that's open, as its readout. Enter, Enter, Enter still finds, puts on the card and updates, the head staying where it is. Side by side, in Levels mode and on a phone; adding is as it was.
* **Update**: [The log's new lines](log/README.md) are files of their own, one per change, in `knowledge/log/`, moved into this page under their dates after they merge (the **Update log** workflow, `scripts/log-entries.py`), so two pull requests no longer conflict over it. CI checks the files on every pull request.
* **Update**: [CI and deploys](operations/deploy.md#ci) are faster and steadier. The tests and the Docker image build side by side (the image cached between runs), the image no longer runs the tests again, and a deploy sends the image CI built to the server, which loads it in seconds rather than building it for about 5 minutes. Two tests that failed now and then on CI are fixed (the sandbox member found by their row; the phone's stood-still clock kept through a reload), and a browser test that times out says where its page was.

## 2026-10-22
* **Update**: [A skill is changed in its own card](features/routine-builder.md#changing-a-skill-in-its-card). **Edit** opens the card where it is, the skill form moving into it under its head: **Change to another skill** (a search; a result keeps the label), **Build or adjust this skill** (open only for a skill without a name), the shapes, **Add a label**, **Update** and **Cancel**. Update puts the focus back on Edit; Cancel, Escape or Edit again leaves it as it was; Edit on another card moves the form there. Enter, Enter, Enter in the search finds, puts on the card and updates. Add a skill says "Changing skill 7 in its card below…" until then, its picker hidden. The cards above don't move as it opens; a form running off the screen comes up once, gently. Side by side (either column), in Levels mode and on a phone. The layout, adding and the cards' look are as they were.
* **Fix**: On a phone the [Feedback tab](features/competitions/site-feedback.md#feedback-about-the-app) covered whatever was at the right edge, such as a routine card's red ✕: it's slimmer there and the page keeps clear of it, the banners still reaching the edge.
* **Fix**: [An offer to judge tumbling or DMT with no role](features/competitions/officials.md#officials) reads "Judge Tumbling (no role chosen yet)", not "Judge Tumbling ()". Offers from before levels were by role read as HD only (migration 52), and tumbling and DMT have no HD, so these give no seat: they aren't Judge under Can do or found under Can judge for that discipline, the panel's cover doesn't count them, and where only those marked qualified judge they aren't flagged for a missing qualification there. The rota already left them out. The judge picks a role on their offer to count again.
* **Update**: [Seats whose holders can't have them any more](features/competitions/officials.md#officials) are plain to see. When someone with a seat withdraws, has their entry removed or no longer offers the seat's role, the timetable's Officials line has an amber **1 seat problem** chip (not just a folded list), **Problems with the seats** is open and names them ("Chloe Clarke isn't an official any more (HD judge, BUCS L6 Women)", a line for the flights they hold it for, not each), the seat itself says "Not an official any more" or "Can't take this seat", and the folded panel "1 seat problem". The top of **Entries** lists them too, "1 seat problem on the timetable", linking to the Officials check. A seat keeps the name its holder had when given it (`Duty.Name`), so the name was blank before and isn't now, there, in Busiest officials and on the published timetable's pages. Decided with the owner: an individual whose entries the organiser has all removed loses their offer, as when withdrawing, until one is put back; a held entry keeps it. Before, a removed or held individual's offer stayed but under a new key, so their seat was flagged with no name and they showed twice in the seat dropdown.
* **Update**: Synchro is judged by trampoline's judges ([ADR 0017](../docs/adr/0017-judge-levels-by-role.md) Decision 8). The offer form has no synchro row: trampoline's ("Trampoline and synchro") takes in each synchro event by the hardest trampoline level it pairs (chairing up to ISTO Advanced chairs ISTO Intervanced/Advanced), synchronisation and HD at any level. Offers from before for synchro alone count for nothing. In the sandbox, synchro's chairs went from the organiser's own few to everyone who chairs trampoline at those levels (71), and its panels fill.
* **Update**: The entries page lists a level where men and women rank apart as two sections, "ISTO Novice · Men" and "ISTO Novice · Women", each with its count and **Print these cards** (that category only); the rows lose the Men or Women tag the heading now gives. Levels not split are as before.
* **Update**: The routine tools look like the competition pages ([the look](architecture/ui.md#the-routine-builder-and-the-requirements-page)). The Routine Builder, Requirements and compare pages have a slim banner in place of the big one and the footer, with Routine Builder and Requirements as links, and the competition pages' headings, light buttons (colour only for the main action), notices and chips. The builder's layout is as it was: Add a skill above the routine. A card's head opens it from the keyboard; ↑, ↓ and Edit are full-size; **Remove** is a red ✕ beside Edit, with **Undo**. Tariffs are one decimal place everywhere, and a routine's problems read the same in the builder, the tariff sheet and compare ("Element 10 repeats an earlier element, so its difficulty doesn't count again."). How many requirements are met shows under Check against, with **See which**. Levels mode's **+ New level** is one chooser with a search. Each row on the Requirements page has Edit, Share and More, Delete asked on the row; saving with problems asks beside Save; no browser pop-ups. The view screen puts the notation under the name in a narrow column, so neither is cut, and a level's three routines on a phone scroll rather than shrink. Messages lose "Bad Request:". The Requirements page no longer carries every built-in set (220 KB to 130 KB). Side by side, only the second routine's skills that differ are shaded, and **Shade skills that differ from the first** turns that off.
* **Update**: The seat dropdown says who's free. Those who can take the seat are split into free for its flights (✓ Free) and busy then, competing, on another panel, kept off by a must or short of must rest (◷ Busy), before those who can't (✗ Can't, now grey). Worked out once for each run of flights a seat covers (`Schedule.SeatsBusy`) and sent with the page.
* **Update**: [What's changed since you published](features/competitions/timetable.md#the-timetable). Under "Changes not published", the timetable lists what the draft changes, by kind: Flights (added, moved, finishing later, taken out, running order redrawn), Gymnasts (moved to another flight, added, taken out), Panels (a seat given to someone else, once for its event), Breaks and Setup. Open while there are 10 or fewer, folded once there are more; each kind folds on its own.
* **Feature**: [Competitions made](features/competitions/site-feedback.md#feedback-about-the-app): the maintainer hears when anyone makes a competition. The maintainer's page has **Competitions made on the live site** (or **in the sandbox**), how many and the newest, opening to the list, newest first: name, its day, when made; the sandbox's seeded competitions are left out. With `FEEDBACK_EMAIL` set, each is emailed too ("Competition made: *name*": live site, its day, when, the site's address), never a link or who made it. The sandbox emails nothing, as before. [Routes](architecture/http-routes.md).
* **Update**: [Judges offer each role up to a level of its own](features/competitions/officials.md#officials) ([ADR 0017](../docs/adr/0017-judge-levels-by-role.md), migration 52). Ticking **Judge** a discipline offers its HD (and synchro's synchronisation) at every level; **Execution**, **Difficulty** and **Chair** are each no, any level or up to a level, so a judge can take difficulty at a level they don't judge execution at. Offers from before read as HD only. The rule "only levels below the one they compete at" is gone (competitions with it take the default); instead the organiser can write a **note to those offering**, shown above every offer form. On the timetable, a seat's dropdown lists first who can take the seat chosen beside it, then "Can't take this seat"; choosing one of those asks first and says why ("…: their offer: Judge Trampoline (execution up to BUCS L3, and HD)", or "they aren't marked qualified"), and "This would break 1 thing that holds now" reads right. The dropdown's search marks each name with a green ✓ or amber ✗ (words too where it's wide enough), and a panel's seats show each name as a link to their page, without the role chips. The rota keeps judges who can take execution or difficulty for those seats over HD where it can. [Routes](architecture/http-routes.md).
* **Update**: The user guides brought up to date and their PDFs rebuilt (last built 2026-10-09). [Competitions guide](guide/index.md): the sandbox's roles, "What's kept" (messages and replies, club role links and history, judges' qualifications, an email only if asked for, feedback pictures kept 90 days), and "your club" for what a comp sec alone did. [Routine builder guide](guide/routine-guide.md): preparation jumps don't interrupt a routine, keeping routines and requirements on your page, and the Feedback tab. [Features](guide/features.md): the sandbox, message replies, approved coaches, judges' qualifications, skills and club levels, routines on your page, the what-ifs and People.
* **Update**: [The sandbox](features/sandbox.md) is live at <https://sandbox.tariff.pardy.ie/sandbox>, with club roles on the live site ([deploy](operations/deploy.md#sandbox-sandboxtariffpardyie)): a `tariff-sandbox` service on the server, deployed with `tariff`, first reset in 19 seconds. Master's tests had failed after the sandbox merged, so neither had deployed: the start page's member could be at a level with no voluntary to keep, leaving them without routines. Each club's first member whose level has one now keeps it and marks skills, and the start page shows them.
* **Fix**: [Straight jumps before the routine starts](domain/routine-validation.md) don't end it. The routine starts with the first skill that isn't a straight jump, so only a straight jump after that ends it; ones before are flagged "is a straight jump" and the elements after them count. Straight jumps aren't elements, so they're never flagged as repeats either. They can still go anywhere in the builder, for training routines.

## 2026-10-21
* **Feature**: [Club roles and links](features/competitions/links.md#club-roles-and-links) ([ADR 0015](../docs/adr/0015-club-roles.md), migration 50). A club's link is the **club admin**'s: it does everything, and its pages say it's for setting up. On **Settings**, the club admin makes **roles** (a name and ticks: Enter and change entries, Send entries, Fees, Manage members, Manage coaches, Certificates, Talk to the organiser, Club settings; every role sees the club; up to 10) and a **link** for each person with a role (shown once; Change role, Remove; up to 30). Every route under a club's link goes through one gate (`clubRoutes`): a route the role can't use says "This link can't do that. Ask your club admin.", and pages offer only what the role can do. A role's change counts at once; a role with links can't be removed. Feedback, messages to the organiser and each post added say who ("Mary (Treasurer), UCD", "Club admin, UCD"), and the club's messages are seen and answered by every link that can talk to the organiser. A club **History** on Settings (the latest 1,000 kept). A role's link pasted into someone's own page opens the club as that role, with its tab. The demo's first club has a treasurer's and a team manager's link. [Routes](architecture/http-routes.md).
* **Feature**: [The sandbox](features/sandbox.md) ([ADR 0016](../docs/adr/0016-sandbox.md), migration 51). With `SANDBOX=1` the app is the sandbox, a second instance at `sandbox.tariff.pardy.ie` ([deploy](operations/deploy.md#sandbox-sandboxtariffpardyie)): nothing emailed or pushed whatever is set up, "Notifications don't work in the sandbox" where they're offered, a banner on every page, feedback only on its own maintainer's page. A seed from the demo's code (`demo.Sandbox`) makes a copy with ISTO's 2025 levels at ISTO's size: "ISTO (sandbox): entries open" (closing three weeks on, nothing published) and "ISTO (sandbox): on the day" (three days, day 1 today, published, its morning tapped through with the clock set: check-ins, a scratch, a late arrival, flights started and finished, who's up, desk messages, screen notices), each with messages to the organiser at every stage; members keep routines and mark skills. `/sandbox`, "Try it as…", has a card per role with its links; a link from an earlier copy says so and leads there. The maintainer's page has **Reset the sandbox** (a new copy in the background, about 10 seconds, then the old deleted; `tariffCalculator sandbox-reset` too) and **Restart the day**, which the app also does by itself once the three days are over. The demo also makes a venue screen link. [Routes](architecture/http-routes.md).
* **Feature**: [Messages to the organiser](features/competitions/messages.md#messages-to-the-organiser), separate from feedback about the app. A **Tell the organiser** row (with **Write**) at the foot of a member's page for a competition and My competition, the comp sec's Entries for it, each competition on a coach's Entries, and an individual's page for it and My competition. It says who it's from as the organiser sees it ("Ann Ryan, a member of UCD", "UCD's comp sec"), from the link, never typed, and **About** picks one of their entries the competition has (a coach's: the gymnasts they see), or the competition generally. Messages join the concerns on the organiser's dashboard, now **Messages and concerns**, with who sent each and the entry linked; 10 a sender a day, 2,000 a competition. The organiser turns them off on Settings, **Messages to you**. Migration 48 names who sent each concern and makes `competitions.feedback`, the old Feedback button's switch, into `competitions.messages`, on for every competition. The form says the Feedback tab is for the app; on its page, the Feedback tab points back to **Tell the organiser**. The demo has a member's message. [Routes](architecture/http-routes.md).

## 2026-10-20
* **Update**: [Feedback about the app](features/competitions/site-feedback.md#feedback-about-the-app) goes to the maintainer, from every page. A **Feedback** tab at the right edge of the screen on the calculator's pages, every link's pages (home pages too) and the pages before a link, never on the venue screen or printouts; it opens a form over the page and has its own look (`static/css/feedback.css`). In **Full** (to start with), a picture of the window (modern-screenshot, vendored, loaded only then) and a copy of the page as they had it go with each piece, with details from the browser (window, signal, home screen, version, scroll, taps waiting, errors, the pages before, dropdowns open); **Light** sends the details and a picture only if ticked, blurred where marked private. The copy is cleaned as it arrives (no scripts, links going nowhere, the sender's link taken out) and shown sandboxed. The maintainer reads it at `/site/{token}`, a link made with `tariffCalculator maintainer-link` ([deploy](operations/deploy.md#notifications)), marks it dealt with, chooses Full or Light, turns the button off, and deletes the pictures and copies (they go by themselves after 90 days). 300 a day; 30 an hour an address from pages without a link. The organiser's Feedback page, its menu tab and its Settings switch are gone; what was sent moved to the maintainer (migration 47). [Routes](architecture/http-routes.md).

## 2026-10-19
* **Update**: [Body landings follow the skill before](domain/skill-catalog.md#body-landings-follow-the-skill-before). The Routine Builder's Body landings tab keeps the drops from the feet (Seat Drop, Back Drop, Front Drop and their ½ twists) as tiles of their own, then one "From a body landing" group, a tile for each landing and twist (To Feet, ½ Twist To Feet, To Seat…); a tile takes off where the skill before it landed (the end of the routine, or the one before the skill being edited; feet at the start), so after a seat drop "½ Twist To Seat" is a swivel hips, and after a back drop "To Feet" is back to feet. The card shows the version, its tariff and why ("From seat, after Seat Drop · also called Swivel Hips"); where nothing lands like that from there, it's the tile's usual skill and the bad transition is flagged as before. Typing a landing in the search ("to feet") puts its tile first, so it follows the skill before too.
* **Update**: [No browser pop-ups](architecture/ui.md#asking-first) on the competition and club pages. The timetable's **Plan again** (once, before the day begins), **Assign officials again**, **Discard changes** and **Unpublish** ask on **Before you change it**; removing a member, a coach, a helper's link, a payment, a club skill or a level, deleting a kept routine, approving a coach with no qualifications and the organiser's **Replace the admin link** (the old one stops working at once for everyone who has it, wherever it's saved) ask in a box at the top of the page; **Withdraw approval** is made at once, with **Undo** in its notice. Without the ask's yes, nothing changes, and an ask isn't in History. And [the same words for the same state](architecture/ui.md#the-same-words): an entry is Not sent, Sent, Checked, Changed since sent or Waiting list, 3rd on every page (not "Entered", "Organiser checked" or "Sent: the organiser hasn't checked it yet"); a sign-off on an entry's card reads "Signed off by Declan Ward", as on the comp sec's Entries; coaches are Approved or Waiting for approval; check-in is a chip on a person's page (Here, Not checked in); what members, individuals and comp secs see keeps "help" in it: the comp sec's tab and a person's offer are **Judging and helping**, and their seats once given are **Your duties** (the organiser's pages say officials); Recorder, Marshal and Chair (not "Can chair") are capitalised; the first of a repeated element, which counts, is a grey note on a card; "Resolved by Organiser: …" loses its stray space.
* **Update**: A gymnast moved by hand to another flight is checked in again there: their check-in (or scratch) clears when the move is published, and **Publish changes** says so first. Moving or redrawing a whole flight keeps its gymnasts' check-ins.
* **Update**: The corkscrew (back drop to back drop, half a front somersault with 1½ twists, `2 3`) is in the skill catalogue as "Back 1½ Twist To Back", beside the cradle and cat twist; a search for "corkscrew" finds it, saying "also called Corkscrew".
* **Update**: [Lists' filters](architecture/rendering.md#lists-of-people-search-and-filters) say what they'd leave. On every list with filters (Entries, People, Officials, Coaches, the comp sec's Members, Coaches and entries, a coach's entries, the desk), each choice says how many it would leave given the search and the other filters ("UCD (12)"), as they change, and one that would leave nobody is greyed out (the one chosen stays, to be seen and taken off). The filters chosen are chips after the count ("Club: UCD ×", "Not checked ×"), each taking its filter off; Clear takes them all. On Entries, filtered by the server, the counts come from every entry's values sent with the page and match what the server shows. People can be narrowed by the level someone can judge, so a judge from a club for a level is plainly there or not. A coach's "None" qualifications choice is now "No qualifications".
* **Update**: Deleting a whole competition or club takes typing **delete** in a box (its button waits for the word, and the server checks it), in a section set apart in red, so it can't happen by accident.
* **Update**: One look for the competition and club pages ([the shared look](architecture/ui.md)). Every page is the same width, so the menu and heading never move; the entries page is headed "Entries"; a section's first page has its own name (All entries, Flights, Areas, Competition) and Coaches always has a current tab; one Expand all button. Buttons by role: teal for the one main action, plain for the rest, Change opening in place, red text for remove and delete, none full width. One solid arrow for everything that opens, Feedback and Notify included. One notice, green with ×. Ways back name where they go (a timeline and score sheets go back to My competition). Scrolling rows fade at the edge instead of grey bars, tab rows with a small arrow, the current tab in view. Grey and red text at 4.5:1, chips never under 12 px, tap targets on a phone. A real **Page not found**, and `?day=9` or `print?sheet=zzz` say so. My competition and the timetable print without the menu and buttons. An entry's problems are an amber chip; the cards' level list is an app page. State chips lose their marks ("! 1 problem" is "1 problem"), and the entries' Coach column is one line: the coach, then Signed off, Needs changes or Waiting, with an asterisk for a coach not approved.
* **Update**: Faster under a crowd, for the dry run. A check-in, who's up, a desk message, a notice, feedback, a push sign-up, a club marked used or another competition's change no longer drops the pages' cache of a competition: the store counts changes per competition, only to what the cache reads (SQLite's pre-update hook, `store/changes.go`). Opening a member's or coach's page no longer takes the write lock (the daily "club used" mark is written only when due); the database has at most four connections; the garbage collector's defaults are `GOGC=300`, `GOMEMLIMIT=400MiB` unless set; a slow page has 30 seconds to arrive, not 10. And the heaviest work done once: a gymnast's page shares the published timetable as drawn, a timetable that doesn't fit keeps its fixes until its entries or setup change, look-alike names are found in about 1 ms rather than 50 for 400 people, the officials' judging qualifications are one query, the club home works out only its counts, the built-in sets are looked up by id and the FIG replacer is made once (the calculator page from 11 MB to 2 MB); the service worker drops a static file's older versions. 400 people within 2 seconds on two cores: the burst's median from 85–175 ms to 3–4 ms, its slowest from 0.6–0.9 s to 80 ms ([load test](operations/deploy.md#load-test)).
* **Update**: Lighter pages for a phone at the venue. More than 100 cards to print (Print → Cards, Cards not checked, over several levels) list the levels to print one at a time (a big level by category, "BUCS L7 · Men"), each with **Next**, and **Every level on one page** for a computer: the demo's 899 cards were one page of 3.9 MB and 112,000 elements. My competition and the organiser's page of a person show only the flights and panels they're in, with **Show the whole timetable** (12,600 px on a phone to 4,500). The timetable opens on today's day (or the first), with a button for each day: tabs on a phone, and on a bigger screen the days chosen side by side, scrolling sideways; days not shown are sent inert until shown, searched or gone to; each flight's Move a gymnast and Move to fill from the page rather than repeating their lists (11,100 elements to 5,000). The entries page's folded levels send their rows inert until opened or searched (15,900 elements to 740).
* **Fix**: Checking entries, from the full audit. The entries page's search, filters and sort go with an entry opened from it: **Mark checked and next** opens the next entry they show (in their order; "the last to check of those shown" after it), **← Entries** comes back to the list as it was, at the entry's row with its level open, and removing or holding comes back filtered. The entries table fits a 1,300 px window (1,198 px in its 1,198 px box, from 1,599): Sent is hidden until ticked in **Columns**, two-word headings, a long club and the coach's chips wrap, and a set is named without its level ("option 2"), so Coach and Checked are in sight. Big changes say so first: turning on coach approval asks, saying how many entries would wait for a coach's sign-off (582 in the demo); new limits that let entries in from a waiting list or move entries onto one ask, naming them (**Before you change it**, `askBefore`); the notices after say what was done. Ticking **Qualified** on Officials and deciding on a coach come back to that row with a notice that stays in sight; **Approve** for a coach sent with no qualifications asks first, and says so.
* **Fix**: Dead ends for clubs and people (the audit's findings 6, 7, 8, 11 and 21). **New link** for a member or coach, and replacing the club's admin link, ask first on the page: the old link stops working at once, wherever it's saved. Choosing a member's coach on Members comes back to their row, saying "Ciarán's coach is now Declan.", search and filters kept. With no routine yet, the entry form (a member's, the comp sec's Enter a member, an individual's) has **Open the Routine Builder →**, which shows **← go back to your entry**; the "choose a routine" problem says so. An entry waiting for sign-off says who signs it off, or why no coach can and what to do (a club with no coach who signs off: one notice on the comp sec's Entries, linking to Coaches). **Enter another discipline** is on the individual's page, with **←** back to the competition, tabs only for disciplines not entered, links to those entered (the refusal too), and their name fixed.
* **Fix**: [Re-planning keeps what's marked on the day](features/competitions/timetable.md#the-timetable) (audit finding 6). Planning again gives each new flight the ID of the flight it was (the same event and gymnasts; or, for one nothing has happened to yet, the same event and number), so a flight that ran keeps its times and who's up and a panel check-in follows its seat; check-ins stay with each gymnast as before. Once the day has begun the timetable isn't planned again (Setup says so; changes by hand and the "what ifs" still work). **Publish changes** says first what it would drop (flights run no longer in the plan, panel check-ins for seats gone, gymnasts checked in no longer in it), with **Publish anyway**. A page that only asks first is no longer recorded in History (moves and seats included).
* **Update**: Skill names and search (audit). The catalogue has the common twisting skills, named and placed as the Code of Points' examples: Back Half, Front Full, Triple Full Back, Ada; Double Front, Full-In Back, Full-Out Back, Rudi-Out, Randi-Out, Half-In Rudi-Out, Half-In Randi-Out, Full-In Half-Out, Full Randi; Trif Rudi-Out, Trif Half-In Half-Out, Trif Half-In Rudi-Out, Trif Full-In Half-Out, Full Full Full; and the cradle and cat twist (Back Half/Full Twist To Back). Search takes ½, 1/2 or half, piked, layout and the other shape words, and coaches' names ("½ twist jump", "back drop to feet", "tuck back s/s", "double front", "swivel hips", "cradle", "cat twist"), exact names first; "½ twist" no longer finds Full Twist, "triffis" finds the twisting triples, and "half in" no longer finds the Half-Out. FIG notation with a named reading leaves out the unnamed ones from the body. In the requirements editor, named skills that differ only in where the twist goes share a pick ("Full-In Back, Full-Out Back or Half Half").
* **Update**: Coaches aren't checked any more, anywhere (the owner's decision): the planner doesn't keep a coach's gymnasts apart, and the timetable's report, **This would break** (a delay, an official leaving) and **Before you change it** no longer list a coach needed on two areas or coaching while they compete; a leaving official's seat can go to someone coaching then. Those lists now put people in two places first, and fold one person's repeats into one line ("and 3 more times"). **What if an official leaves?** gives a seat to someone free when there is anyone, then makes as few moves as will do, choosing the least busy that day, then someone who's had the role, then the least busy overall; the choice of easiest to fill or fewest changes is gone.
* **Update**: Printed sheets match the phones. Once the timetable is published, the marshal, chair of judges and score sheets, the officials rota, the panel timeline and its CSV are of what's published (as On the day, the venue screen and everyone's phones are), not the draft. With changes not published, each offers **Use the draft instead**, printed **Draft · not published** on every page (each flight, each score sheet page, the rota's repeating head; the CSV's first line and its file name); the Print menu says so. Before publishing they're of the draft, marked. A chair of judges' link gets only what's published (`printedTimetable`, `draft=1`).

## 2026-10-17
* **Fix**: Bugs found by the full audit (seven reviewers, every screen): Enter in the skill search loads the first match every time; the requirements editor's skill search lists each skill once, best match first, and names a seat drop "Seat Drop"; a level's own requirements stay its own when kept on your page (migration 46); "Add from this browser" counts on a first visit; the header tick on the entries page ticks only the rows a search shows; "1,000" is refused rather than saved as 1, and a payment can be a club's whole bill (up to 100,000); a refund reads "Refunded … +€X" on the invoice; Record a payment fits a phone; taking away a level that has entries says how many are left in it; History no longer records what was refused (an empty concern, a let-in already so, a concern already resolved, a video review with video off), and a closing time refused says why; a fresh plan keeps each event's run whole (another event no longer fits in its break), and the timetable's problems aren't called "from changes made by hand"; **Before you change it** no longer offers where the event already is; printed score sheets fit A4 landscape, each page naming its flight; the venue screen no longer clips a card when an announcement turns; the officials list leaves out "sent by their club" for everyone; saving an entry unchanged doesn't mark it changed since sent; **Your timetable** opens on your earliest flight; marking a skill from a routine keeps the routine open; a member's withdrawn entry stays on the comp sec's list beside their others; an individual's entries each have their own form ids; the guide's On the day matches the page; `/favicon.ico` answers. On a slow connection the service worker no longer shows "You're offline" for a page that's arriving (its four seconds are for the first answer, not the whole page) and keeps the older copy until the new one has all arrived; the load test taps on the area pages again (check-ins moved there).

## 2026-10-16
* **Feature**: Judges' qualifications ([ADR 0014](../docs/adr/0014-judges-qualifications.md), migration 45). Beside a helping offer, **Your judging qualifications** takes a judge's qualifications (British Gymnastics levels 1–4, Gymnastics Ireland 1–3, by discipline; names to confirm) with a photo or PDF of each certificate, as coaches' are: a member's kept with them at the club (the comp sec can add them too), an individual's with their entry. The organiser sees them on **Officials**, opens the certificates, and, where only people they tick may judge, sees who'd judge a discipline with no qualification in it; the judge sees once they're approved.
* **Feature**: A manual change says what it breaks, and how to fix it (roadmap 9). Moving an event or a gymnast, or giving someone a seat, that would break something that holds now asks first, on **Before you change it**: what it would break (someone in two places, a coach on two areas, past the end of the day, an event's flights apart, the organiser's rules, rest where it's a must, the rota's problems), up to three other changes that break nothing (another day or area, another of the event's flights, someone else free for the seat), and **Make the change anyway**. A change that breaks nothing new is made at once. Moving an event now names its group ("BUCS L3 Women"), which is what moves; and the check for someone in two places is quicker.
* **Feature**: The "what ifs" check what the planner does (roadmap 8). A delay moves a flight only where the organiser's must rules let it (an event kept to its area, or apart from another), and both "what ifs" list what they'd newly break, under **This would break**: the organiser's rules about events and people, a coach on two areas at once (or competing while coaching), an official on a flight during blocked time they're on duty for, and too little rest where rest is a must (`Schedule.Breaks`, `NewBreaks`). Filling a leaving official's seats skips anyone on blocked-time duty then, coaching someone competing on another area, or too soon before or after their own turn where rest is a must.
* **Fix**: Your "later" decisions on the review (organiser's pages): a folded level on the entries page is a line, so every level fits on a screen; on a phone an entry's card runs its fields on, several to a line, and leaves out the empty ones ("Problems: –"); a level only (tumbling, DMT) has no empty routine and requirement columns, synchro no empty first exercise, and the Columns menu still lists them all; the CSV says "not done in synchro" and "level only" rather than leaving gaps, "no" rather than nothing, and lists the problems in a last column; helper links' options are smaller than their heading; video's tariff has its own tick box, and the skills to film are faint until "Video of some skills" is chosen; People's list is "Everyone", a person's disciplines come in the usual order; a link without the settings has a Feedback tab, not "History"; the Settings tab says "2 new feedback"; a reply address in feedback is an email link, or says there's no email; an entry's note reads "The note for the club or gymnast"; "Link not found", "Not with this link" and "Competition deleted" have Back and a way to your saved pages, and the browser forgets a dead link; two competitions or clubs of one name are both kept in this browser; the guide is right about concerns (listed at the foot) and members who coach (one row).
* **Fix**: Your decisions on the review, clubs and people: **Send new and changed (1)** says how many it changed; after a change, the old flight hides until the timetable places them again; the comp sec can **Enter a member** (who and in what) from the competition's Entries, name the discipline on the form, choose a synchro partner from the club's members (or type someone from another club), and **Withdraw** a member's entry; adding someone else's link to your page (by first name) asks **Is this you?** first, as it makes you one person; an individual's helping offer is one for the competition, the same on each of their entries; a withdrawn individual entry stays on their page, marked withdrawn, with **Put it back** until entries close (its links keep working; the organiser sees it listed, without Restore); **Change the entry** sits above the card, by its problems, and Save isn't full width; choosing **Who's entering?** fills in the gymnast's name; **Your timetable** opens on your first flight, and **Only these** leaves out the days, areas and hours with none of yours; **More** on the Members table opens over the rows, so the columns stay put; marking a skill comes back to it, its list open; your own marks say **You**; **Synchro as a partner** sits below the entries, and shows on the club's competition Entries too; a coach marks a routine's skills **Can do** there on the gymnast's page, which lists their entries with each sign-off; a closed routine says how many requirements it misses; after **Sign off** or **Not yet**, the next entry waiting opens; the comp sec can **Add an offer** for a member; the organiser's check is named ("Sent: the organiser hasn't checked it yet", "Organiser checked"). And the small ones: the helping form lines up; the offers list is tidier; a routine's number column is narrow; the pair's name in a partner's box isn't page-sized; Fees says what's to pay and how first, lines by gymnast; the club timetable explains its seat letters; a coach's member count links to those members, a member's Coach chip to Coaches; a qualification's Remove lines up; a level row has three kinds of button; a coach's entry page keeps their tabs, puts the gymnast first and goes back to Entries; the coach's own name isn't on every row, and the sign-off filter says **Needs changes**; the partner's confirm page chooses the person it names; an individual's competition cards have the chips a member's have.
* **Fix**: Your decisions on the review, the organiser's pages: History is for the organiser and "everything" links only (it said what was paid); an entry let in from a waiting list can be put back in its place, from its page; the entries page uses the full width, the gymnast's name stays in view as the table scrolls, and a problem is its chip alone on a wide screen; problems say what was found ("Exactly 10 elements (it has 11)"), and the first of a repeat, which counts, isn't one; **Mark checked and next** opens the next entry to check, and Mark checked comes back to the check box (the video review to the video box); Video OK waits for a video; once entries are ticked, a bar at the foot of the screen says how many, with Remove and Hold; saving a setting comes back to its section, the notice staying in sight; a refused payment comes back open, as it was typed, a payment recorded says whose, and a refund can be recorded; someone entering on their own in several disciplines is one row in Fees; Record a payment opens as a panel, so the columns stay put; a waiting late change shows its new card, and the page links to the timetable when the draft has changes to publish; coach approvals and a person's roles are the palette's chips, and a coach's page shows each gymnast's sign-off; a printed card says whose it is on screen, and its round no longer repeats the level.
* **Fix**: Your decisions on the review, the timetable and the day: a change on the timetable (move a gymnast, redraw, move or swap a flight, set a seat) comes back to its area with a notice saying what was done, the notice staying in sight; a day's areas sit side by side, as many as it uses (one with only breaks takes no column), scrolling sideways when there are more, on a full-width page; areas move earlier in Setup, the order everything shows them in; with nothing on now, the venue screen gives what's next the room, and a break says until when; On the day lists each area's breaks and events taking entries, with who's on an event's panel; a what-if from a late area starts from when that was planned, so a flight still waiting moves later rather than counting as under way; the seat and "who leaves" lists are searchable, with clubs; a panel with an official missing is amber, not green; Notify sits beside the row's buttons; Find a name puts the people it finds first on a card; Setup's lines say what's in them; an action's opened button keeps its name; the desk shows only the chosen To's controls and starts on the first flight not finished; Simulate's first scenario, run unchanged, plans the real entries and officials, so it ends when the plan does; delay, panels and timings tables stack on a phone; the section's pages scroll sideways rather than wrapping; breaks on the timetable are light rows; names on the timetable and On the day open the person's page; the marshal's box says who's next and when who's on isn't checked in; print sheets give the category once, say "Difficulty", name the problem and mark who's missing; the officials list leaves out the usual "sent by their club".
* **Fix**: Your decisions on the review, requirements and levels: a fresh editor no longer nags ("needs a name"): its problems show once a save is tried, at the top by Save (a club level's by its own Save, where a line that doesn't say which skill now stops it saving); text typed while the editor redraws itself is kept, with the cursor; switching a level's structure and back keeps its set routine options and voluntary; while requirements are written for a level's exercise, the level's own Save steps aside for "Use in this level"; Close asks "Discard your changes?" when there are any; duplicating a level copies its own requirements when it's saved, rather than sharing them; levels have Export (with the requirements they use), and Import reads a level (or says it's neither); **Save to club levels** is on set routines and levels too, and a coach's own set routines kept on their page start a club level; a level's set routine slot has **+ Build a new set routine**, made on the page and chosen there, and a built-in set routine's **Copy and change** opens the maker with its skills; a person's Requirements tab lists a level's own requirements under it (taking the level off takes them), set routines on their own, and calls levels "Competition levels"; "Add from this browser" counts what's actually kept; a club level's line naming one skill has Learning and Can do on the gymnast's Skills page; folded lines are compact rows; a link ("this, then this") isn't boxed as "Option 1", its steps' wording folds away, and its one "or" is "+ Or another link instead".
* **Fix**: Your decisions on the review, the Routine Builder and the requirements editor: one name for a skill everywhere (the picker says "Back", as the card's "Tuck Back"; a search says "also called Back s/s Tuck"); a requirements editor with more than four rules folds them to their names, so Copy and change no longer pushes the routine out of sight; the tariff sheet ticks Req.* only for rules that are met; Rename, Save as a set routine, Delete and Clear ask on the page, not in the browser's pop-ups ("Update" or "Save as a new one" in place of a confirm whose Cancel meant something); linking a routine to a voluntary says it's now checked against the voluntary's requirements; once as many elements are ticked to score as may, the rest wait for one to be unticked; a rule that doesn't say which skill (a new Must include, an empty other skill or link element) is a problem to fix and isn't met by anything, and stays out of the conflicts (a blank Must not include no longer floods the editor); a rule including one skill reads as that skill.
* **Fix**: From the review of every screen (part 2). The organiser's pages: History leaves out what was refused (a payment of "abc", removing nothing, a pairing of levels not ticked) and says things in words ("Changed whether coaches need approving", "Withdrew a coach's approval", who a concern or a hold is about); a payment over what's due shows as "€X over" (the club's invoice, Fees and the total owed no longer take it off others); a helper link or a club's coach can't be added twice under one name, so reloading the page showing a new link makes no other; removing a helper link or a payment, and withdrawing a coach's approval, ask first; Mark checked, Flag and Resolved come back to where they show (`#check`, `#entry-notice`, `#concerns`), and the organiser isn't offered Flag for the organiser; the "N problems" chips open the entry's problems; searching updates each level's "12 of 96"; **Cards not checked** follows the filters; waiting entries name the coach they wait on; a new competition's Entries page has the club and individual links to send, not empty tools; the removed, held and waiting rows wrap on a phone; dates and times are as wide as they need; a coach's approval shows only the disciplines they coach. The timetable and the day: **Move a gymnast** offers only flights of their own discipline (and refuses another); the status chip isn't green while problems are listed; Unpublish asks first; each day page has its own date, and the competition its range of days ("Friday 26 – Sunday 28 February 2027"); the venue screen link carries the day and opens as given; rotating announcements keep one height; Finished keeps the area in place rather than following the flight to the bottom. Clubs and people: an unnamed skill in a search says where it takes off and lands and which way it turns ("Skill: from back, forward, to front"), so seven rows aren't all "Skill (4 1 /)"; **Enter another discipline** opens on one not entered and refuses a second entry in one; a change to an entry after a coach's **Not yet** shows it waiting for sign-off again, not "Needs changes"; the comp sec sees a synchro entry's partner, whether they've confirmed and their link, and a coach's note in words, not a tooltip; an individual's coach is thanked after signing off, the form folded away; long lists to check against are searchable; tab rows wider than a phone show a line at the edge with more. The builder and requirements: **Open in the Requirements page** then **Save to club levels** changes that level, not a copy; **Edit in the Routine Builder** goes back to the routine already editing it; deleting requirements a level uses says so; the level editor's slots are searchable and fit a phone; copies are "Copy of …"; the view and compare pages print without their toolbars, the compare page has a way back, and the view shortens notation before names; the tariff sheet fits a phone with a cue at the edge; "More" menus have their arrow; past ten skills, the note goes with "Added".
* **Fix**: From the review of every screen (part 1): a phone tapping Back on a flight's last routine threw and then never sent its taps (taps.js picked the wrong form; a failed display can no longer block sending; Next gymnast comes back in Finished's place); the requirements editor stopped working after Save (its fresh HTML wasn't wired up: `swapIn`); Remove on a club level, a club skill and a member's routine ignored Cancel; a skill list's search box showed twice and lost focus after each pick, and now finds skills by any name or FIG notation (`/requirements/pick-search`); Levels mode's Add to named a routine it couldn't add to; side by side with Set 2 chose Set 2; a phone starting the voluntary from a set stays on it; an empty voluntary no longer counts as "1 of 3 met"; Check against's search folds dashes and "level 3"; routine cards show their tariff closed, plain somersault and twist words, and the first of a repeat as a note ("Repeated later: this one counts"); readable warnings; Undo no longer sits beside Finished; and smaller fixes (Add disabled for a skill that can't land, Expand all both columns, "Copy of", picker tabs wrap on a phone, the sticky card waits while building).
* **Update**: [Set routines](requirements/set-routines.md) are built on the requirements page itself: **+ New set routine** has a name, the skills in order (move, remove) and a cut-down **Add a skill**, the Routine Builder's own search, builder and skill card (`/skill-form?compact=1`), with **Add to the set routine** and **Save set routine**. Building it in the Routine Builder still works.
* **Update**: [Levels](requirements/levels.md): in a level's editor, a voluntary exercise has **+ Write new requirements** (and **Copy and change** or **Change these**), written right there under the level and chosen for it with **Use in this level**; they're the level's own unless **Also keep them in Your requirements** is ticked. Keeping a level on your page keeps the requirements it uses too.
* **Fix**: FIG notation in the skill search finds skills from every take-off, not only feet ("6 0 /" found nothing; "5 0 /" now finds Ball-Out and Cody), each saying where it takes off and lands; the first loads onto the card as it's typed, and one that isn't a named skill opens **Build or adjust this skill** to finish it. The builder ends with "Shape: choose it on the card below."
* **Fix**: The skill card's name stands out again and **How it's judged** is a small link beside its take-off and landing, not a full-width grey bar (the card's column layout had stretched the button); a plain straight jump, which isn't judged, has no judging link, on the card or in the routine.
* **Update**: [The requirements editor](requirements/framework.md#the-editor): "Skills that count" can be several kinds of skill that don't fit one description: **+ Or another skill** adds one (picked or described like the first), **Remove this one** takes it off; a skill counts if it fits any of them (the matcher's new `or`; [rule types](requirements/rule-types.md)).
* **Fix**: Typing in the requirements editor no longer throws the page to the bottom: the editor redraws itself by replacing its form, and the browser's scroll anchoring held the page to what was below it, so it's off while an editor is on the page. **No repeats** is no longer a rule to add: **Elements may be repeated**, unticked, already flags repeats and scores them nothing (the editor now says so); requirements that have the rule (the built-in ones) keep it, and ticking the box with it there is flagged as rules that can't all be met.
* **Update**: Club levels are any mix, quick to write: a new level starts empty, and **Add a skill** adds each skill picked (a skill, a kind of skill, or one of the club's own) as a line of its own, folded to its name with **Change** to open it; a single skill reads as just its name. Every skill list in the requirements editor is searchable (type, then pick or press Enter; `static/js/selectsearch.js`), on the Requirements page, beside the routine in the builder and on a club's level.
* **Update**: [Club levels](features/competitions/clubs.md#club-levels): the club's own skills to track (a drill, a handstand) are rules of a level, **One of your club's own skills** in the editor, each in the order the coach puts it, on the Levels page, every Skills page and a shared level's link (new rule type `track`, never checked against a routine; [rule types](requirements/rule-types.md)). The tick list after a level's rules is gone; a level saved with one keeps it after its rules until it's changed in the editor, when they become rules to move. The last of step 3 of the requirements workflow.
* **Update**: [Club levels](features/competitions/clubs.md#club-levels): **Start from a set routine** beside New level opens the level editor with a competition's set routine (by organisation) as the level's first item. Part of step 3 of the requirements workflow.
* **Update**: [Write requirements beside the routine](features/routine-builder.md#requirements-and-checks): **+ Write your own requirements** (in Check against), **Copy and change** a built-in set, or **Change** one of yours opens the requirements editor under Check against; each rule says **Met** or **Not met** for the routine on screen as it's written, and **Save and check against these** saves it (on your page too if it's kept there). Step 4 of the requirements workflow.
* **Update**: [The builder's Check against](features/routine-builder.md#requirements-and-checks) is a button showing what's chosen, opening a panel with a search (Enter takes the first match), **Yours** (kept on your page first), **Used lately**, then each organisation's levels, in place of a list of about 50; **Start from a set** works the same way. Step 5 of the [requirements workflow](roadmap.md).
* **Fix**: Asked on the demo: the organiser's **Entries** page opens on the entries (the facts, counts, Print, CSV, Remove or hold and concerns below them, open concerns a chip at the top), with no Jump to list, its seven filters under one **Filters** button counting those on (any list with more than three), and a **Columns** menu for the tables (hide columns, clip long text, drag a heading's edge to resize; kept in the browser); a table that scrolls sideways shows a line at the edge with more. A coach's chip on the organiser's entries opens their page in People (a coach who signed off without being approved is someone at the competition too); on the comp sec's entries, a problems chip opens the entry with its problems and a coach's chip their row on the club's Coaches page. The timetable's day links are one line, each day's own areas under its heading. **Panel timeline** is a page of the Timetable menu, not in Print. On the last routine, the area page's **Next gymnast** becomes **Finished**. The venue screen follows the times marked whatever date they were marked, as On the day does (a finished flight was shown as next), and shows its announcements one at a time in turn ("2 of 3").

## 2026-10-15
* **Update**: [One palette, step 3](features/competitions/entries.md#states-and-roles-on-the-pages): every entry card shows its sign-off as the rows do (a state chip with the coach's chip and their note) and "No problems found" as a chip, in place of coloured boxes, on the organiser's pages too; a late change shows as a "Late change" chip (asked, accepted or not accepted) before what it is; an individual's fees show Paid as a chip. `TestStatesUseChips` checks the late, entry and individual's templates too.
* **Update**: A coach has a **Your details** tab (their coach link and Your other links), as members and individuals do, so their Entries start with the competitions (new [route](architecture/http-routes.md)); a member who coaches too keeps theirs on their member page.
* **Update**: [Entering on your own](features/competitions/members.md#entering-on-your-own): an individual's entries are rows of their page for the competition, as a member's are, each opening to all of that entry (card, Change the entry, Withdraw, their coach, the sign-off link, fees, Judging and helping), in place of a separate page per entry. Every entry link still works: it lands on that page with its row open ([routes](architecture/http-routes.md)); My competition goes back there.
* **Update**: [The comp sec's Competitions](features/competitions/clubs.md#the-clubs-comp-sec) is a row for each competition (entries, to send, with problems, timetable published, messages), each opening a page of its own with tabs: **Entries** (sending and the members' entries), **Coaches** (where it approves coaches), **Judging and helping** and **Fees** (where it charges: what's left to pay and the invoice's lines). Sending, saving a member's entry or offer and entering the club land on the competition's page (new [routes](architecture/http-routes.md)).
* **Fix**: The organiser's pages, second round: each timetable flight has one **Move a gymnast** (choose who and which flight) in place of a Move on every gymnast; On the day offers **Notify** only once a flight's warm-up has begun; "Opened from people's own links" is rows under a small label on both Settings pages (the organiser's and the club's), not a card; a menu opening rightwards is one class, `comp-popup-left` ([rendering](architecture/rendering.md#settings-and-forms-on-a-page)).
* **Update**: [Requirements on your page](features/competitions/members.md#requirements-on-your-page) ([ADR 0013](../docs/adr/0013-requirements-with-the-person.md)): a person's own requirements, set routines and levels are kept on their page (member, coach or individual), with **Save to my page** on the Requirements page and a **Requirements** tab; the Requirements page and the builder's Check against read them in, listed first as **On your page**, so a new phone or Safari clearing its storage loses nothing (migration 44). Step 6 of the requirements workflow.
* **Fix**: An entry's problems no longer repeat one cause: once a routine has ended early, the elements after it are one line ("Elements 3 to 11 come after the routine ended…") and nothing else is said about them (repeats, past the tenth, the tenth's landing); the elements past the tenth are one line too (`skills.RoutineNotes`). A demo entry's 15 problems are now 4.
* **Fix**: The organiser's pages, more of what was left from the one-page dashboard ([rendering](architecture/rendering.md#settings-and-forms-on-a-page)): **Settings** is a row per setting with **Change** (replacing the admin link and deleting open a step first; **Make a link** opens the helpers' link form); the entries page has one **Print** menu (cards, and a chair of judges' sheets) and Download CSV above the search, open concerns under a plain heading with resolved ones closed beneath, and plain headings for the waiting lists and Removed and on hold; a flight's Redraw, Earlier and Move under one **Move or redraw**; Fees' **Record a payment** opens from a button with Paid a chip; Simulate's scenarios first with **New scenario** opening the form; the what-ifs' **Keep this in the draft timetable** below what happens; Add someone at the head of Officials' list; an entry's page has Back and its name before the menu; on a phone a section tab's badge is its number so the sections fit; On the day's cards line up their taps.
* **Update**: An individual's **Your coach** (where the competition approves coaches) is a setting row, open with **Name your coach** until they've named one and **Change** after, with the organiser's decision as a state chip, in place of a box with its own heading.
* **Fix**: The comp sec's **Coaches for this competition** (where it approves coaches) is a list with its heading and count, each coach a row with their state in a column of its own, so the chips line up whatever the names' lengths, and stack as cards on a phone.
* **Update**: A member's and an individual's pages, tidied the same way: **Withdraw** is a button opening the tick to be sure, not a red button beside every entry; My competition's four timetables and calendars are one **Timetables and calendars** menu; Your details has **Your coach** as a row with Change and **Your other links** as a section with **Add a link**; an individual's entry keeps their personal link on Your details (shown on the entry only just after saving) and the sign-off link for their coach is a row, open until the coach signs off.
* **Update**: [One palette](features/competitions/entries.md#states-and-roles-on-the-pages) on more pages: a coach's entries (to sign off, problems, the sign-off with the coach's chip, as on the comp sec's), My competition (checked, problems to sort out, sent not checked yet, Scratched) and Tell me about changes (an email on or waiting to be confirmed) show states as chips, and `TestStatesUseChips` checks them. A coach's entries are cards on a phone, as the comp sec's are, and their coach link is a row with **Show** rather than a box above the entries.
* **Update**: [The comp sec's pages](features/competitions/clubs.md#the-clubs-comp-sec) lose the look of the one long dashboard: Competitions says how many entries are still to send, with **Send new and changed** and a quiet **Send all again**, above the entries, and lists Judging and helping with a plain heading and count; a member's or coach's rare actions (Make a coach too, New link, Remove) sit under **More** on their row; Coaches has **Add a coach** and a **Who coaches see** row; Settings is a row per setting (members' skills, the admin link, deleting the club) with its button at the right.
* **Update**: [Club levels](features/competitions/clubs.md#club-levels) are written on the club's page: **New level**, **Change** and **Copy as a new level** open the requirements editor with the kinds of rule a level tracks and the club's own named skills to pick first, and **Save level** saves straight to the club. Step 3 of the requirements workflow.
* **Update**: [The requirements editor](requirements/framework.md#the-editor): pick a skill or a kind of skill (any single, a barani, landing on the seat…) instead of writing quarters and half twists, in every rule including each step of "this, then this"; rule kinds named by what they mean (Must include, Must not include, How many of a kind, This then this…), stored as before; picked descriptions read as their names. Steps 1 and 2 of the [requirements workflow](roadmap.md).
* **Fix**: Skill names on cards: the demo's routines only use skills in the form the Routine Builder makes them, each with a name (no more blank names for a full twist marked "backward" or a ¾ somersault in straddle), and every level now finds all its demo voluntaries; a skill with no somersault is named whichever way it's marked to turn. A skill with no common name but no somersault either is described from its parts ("Full Twist To Back", "Seat Full Twist To Feet"); one too complicated to describe shows as "Custom Skill" on cards and the tariff sheet, not a blank.
* **Update**: [On the day](features/competitions/the-day.md#on-the-day-flights-started-and-finished) is an overview of the areas, each a card with the flight on now, who's up, the counts and the one tap that comes next, and each area has its own page, where its marshal works: Started at the top, who's up, check-in and the panel, Finished at the bottom, then the later and finished flights.
* **Update**: The [timetable](guide/timetable-guide.md#set-up-the-venue) has a **Setup** page of its own (days and areas, timings, blocked time, rules, and Plan), so the Timetable page opens on where it stands: published or not with its buttons and one **Print** menu for the sheets, then what to look at in the flights and the officials, then Find a name with the day and area jumps above the flights. The links repeating the menu are gone, from On the day too.
* **Update**: [Settings and forms on a page](architecture/rendering.md#settings-and-forms-on-a-page): a page's settings line up as rows of a list, the name with how it's set beneath and the Change button always at the right, rather than the button following each line's text.
* **Update**: [Routines on your page](features/competitions/members.md#routines-on-your-page) and [club levels](features/competitions/clubs.md#club-levels) (ADR 0011, loose ends): on a coach's page for a gymnast, each routine names the skills in it no coach has marked Can do, and can be checked against a level the coach chooses (one of the club's, or a built-in one); a coach adds routines to a gymnast's page from their browser, shown as added by them (migration 43); the comp sec's Members and a coach's Gymnasts filter by club level, completed (by a coach's marks) or working on (new [route](architecture/http-routes.md)).
* **Update**: [Sharing club levels](features/competitions/clubs.md#sharing-club-levels) ([ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md) Decision 6): each club level has a link, carrying it and the club skills it tracks in its fragment, that a coach of another club opens and adds to theirs as their own copy, by their coach link or a member link that opens a coach's role too (new [routes](architecture/http-routes.md)). The last of ADR 0011 but moving club.
* **Fix**: [Club levels](features/competitions/clubs.md#club-levels): a member who's a coach too (ADR 0010) gets **Save to club levels** on the Requirements page from their member link, saved to the club through the new `POST /clubs/levels/save` ([routes](architecture/http-routes.md)), which finds the coach's role from the link and asks which club where there are several.
* **Update**: [Roadmap](roadmap.md): a review of the requirements workflow, from the routine builder and from club levels, with six recommended changes in order (pick a skill in the rule editor, rule kinds named by what they mean and fitted to where they're used, club levels edited on the club page, requirements written beside the routine, a better Check against picker, requirements kept with the person). Not planned yet.
* **Update**: [Club levels](features/competitions/clubs.md#club-levels) ([ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md) Decision 5): coaches write a level's requirements on the Requirements page and **Save to club levels**; the coach's new Levels section orders them, adds the club's own skills to track, and opens them again to change; every Skills page shows how far a gymnast is through each level, each item on each side apart, worked out from the skills marked with the requirements engine or, for a link or set routine, marked as a whole, with the kept routines that already do it (migration 42, new [routes](architecture/http-routes.md)). Step 5 of skill tracking.
* **Update**: [Settings and forms on a page](architecture/rendering.md#settings-and-forms-on-a-page): a page's own settings are one line saying how they're set with a **Change** button (Late changes, What you charge, Panels and who may judge, the timetable's setup, Judging and helping), forms like Add someone, Remove or hold entries and Change the entry open from a small button, and lists have a plain heading with their count, in place of the big cards and dropdowns left from the one-page dashboard.
* **Update**: [Load test](operations/deploy.md#load-test): `cmd/loadtest` acts as the people at a competition (a burst of everyone opening their page, steady use, the On the day page, venue screens and check-in taps) against a test copy seeded by `demo -pages`; on two cores, 400 people within 2 seconds went from 191 of 343 failing before the cache to none.
* **Update**: Faster pages, for the dry run: a competition's entries, officials rota and checked cards are kept between requests until anything is saved (`web/facts.go`, `Store.Writes`), and every web test checks the cache still matches the store. A gymnast's own page 65 ms to 6 ms, the dashboard 61 ms to 7 ms, a club's page 58 ms to 18 ms on the full demo ([routes](architecture/http-routes.md)).
* **Update**: [Compressed pages](architecture/static-assets.md#compression), dry-run item: the app gzips its own text responses (pages, JSON, SVG, calendar files) for browsers that accept it, and the static files once. The demo's On the day page goes from 1.0 MB to 54 KB.
* **Update**: [Sent in the background](features/competitions/messages.md#messages-from-the-organisers-desk): desk messages, Notify and change notifications hand their emails and pushes to a background sender (four at a time, emails capped by `MAIL_PER_SECOND`, default 14; a failed email tried once more) and the page answers at once with how many it's sending to; the desk shows told, still sending and failed for each message (migration 41); on shutdown the app waits up to 20 seconds for what's queued ([deploy](operations/deploy.md#notifications), [ADR 0012](../docs/adr/0012-sending-in-the-background.md)). Roadmap's dry-run item built.
* **Update**: [Feedback about the app](features/competitions/site-feedback.md#feedback-about-the-app): a **Feedback** button at the foot of every page someone uses for a competition, saving the words, an optional reply-to, the role, the page (its route pattern, never the link) and the time (migration 40); 200 a day per competition; the organiser's **Feedback** page lists it with a Dealt with tick, Settings turns the button off, and `FEEDBACK_EMAIL` emails each one ([deploy](operations/deploy.md#notifications), new [routes](architecture/http-routes.md)). Ready for the dry run.
* **Update**: [Taps without signal](features/competitions/the-day.md#on-the-day-flights-started-and-finished), ready for the dry run: every tap on On the day (Started, Finished, Next gymnast, Here, Scratched, officials' check-in) is kept on the phone and shown as waiting to send, then sent in order when the signal is back, recorded at the time it was tapped by the server's clock (the phone's tap and send times, so a wrong phone clock doesn't matter); taps in the future or over 12 hours old are refused; the earliest Started and Finished win and check-ins go by the latest tap. **Correct the times** under each flight puts a start or finish right, in the history, and lateness, the screen and attendees' pages follow (`POST /day/times` in the [routes](architecture/http-routes.md); the guide's section 11).
* **Update**: [One palette, step 2](features/competitions/entries.md#states-and-roles-on-the-pages): On the day (each flight not started, under way, running late or finished; each gymnast and official not yet, here, scratched or missing; counts in the Check-in and Panel headings; a panel's empty seats), the dashboard's entry rows, the club's entry rows and a member's disciplines, and the rota's and Officials' seats (gymnast, club's judge or organiser's own) show states with `StateChip` and roles with `WhoChip` instead of Bulma's colours; `TestStatesUseChips` keeps it that way, and the [guide](guide/index.md) says what the colours mean.
* **Update**: [Club skills](features/competitions/clubs.md#club-skills) ([ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md) Decision 4): coaches keep the club's own skills on a new Club skills section: the club's name for a catalog skill (kept as its `custom_name`, so it's still that skill and shows under the club's name on Skills and routine cards), or something else to track with a note; members and coaches mark them from Your club's skills (migration 39, new [routes](architecture/http-routes.md)). Step 4 of skill tracking.
* **Update**: [Skills](features/competitions/members.md#skills) ([ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md) Decisions 2 and 3): members mark skills **Learning** or **Can do** on a new Skills tab, and coaches mark them too; the gymnast's mark and a coach's are kept apart and both show, as role and state chips from the one palette, with skills the two mark differently listed apart; a coach confirms the gymnast's own; marks are matched with `TrampolineSkill.Equal`; the comp sec sees them and can share them with the whole club (migration 38, new [routes](architecture/http-routes.md)). Steps 2 and 3 of skill tracking.
* **Update**: [One palette for states and roles](architecture/rendering.md#states-and-roles-one-palette), step 1: the colour tokens, `views.StateChip` and `views.WhoChip`, a contrast test for every colour, and how to choose a state. New pages, starting with skill tracking, use them; the rest move over in turn.
* **Update**: [Colour and status](audits/2026-10-cleanup.md#colour-and-status-added-15-october-2026): an audit of how states and roles are shown, and the plan for one palette with fixed meanings, added to the cleanup audit and the [roadmap](roadmap.md).
* **Update**: [How long a club is kept](features/competitions/clubs.md#the-clubs-comp-sec) ([ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md) Decision 7): clubs are deleted 13 months after they were last used, not 120 days, so a summer break is safe; opening a club's, member's or coach's page marks it used at most once a day, and the comp sec's Settings says when it would be deleted. Competitions and individuals keep 120 days. First step of skill tracking.
* **Update**: [Routines on your page](features/competitions/members.md#routines-on-your-page) ([ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md) Decision 1): a member's **Routines** tab keeps routines on the server (the builder's **More**, **Save to my page**, or adding those saved in this browser), each checked, opening in the builder by a share link, renamed or deleted; entry forms offer them, to the member and to the comp sec changing their entry; a coach's page has **Entries** and **Gymnasts**, with each gymnast's routines and a note on each; the comp sec's Members links to a member's routines (migration 37, new [routes](architecture/http-routes.md)). First of the roadmap's next club features.
* **Update**: [ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md), club routines and skill tracking, accepted; the [roadmap](roadmap.md) has the club review and the plan for routines and skill tracking.
* **Update**: [Review and cleanup stop](audits/2026-10-cleanup.md): a full audit (structure, duplication, correctness and security, performance, tests, pages, docs, running it), then the fixes. Security: links a comp sec makes open only that club's records; certificates limited to 3 MB with totals and a disk check; no secret link kept in notifications or logs; one off link stops every email; confirmation emails carry no chosen names; offline copies expire. Data: timetable edits in one transaction with stale forms refused; stable flight ids for flight times, check-ins and who's up (migration 34); one person across roles in the planner; coaches keyed by record (35); individuals' notifications by person (36); a rollback guard. Pages: each entry's own flight on the comp sec's page; Men/Women kept; taps safe to repeat; contrast; plain problem wording; search and jump links on On the day and the Timetable; wide tables as cards on a phone; the timetable page 6.1 MB to 0.8 MB. Running it: Go 1.26.9, govulncheck in CI, `/healthz`, graceful shutdown. Tests: an end-to-end test, a fixed clock, web tests 26 s to 10 s. Code: shared helpers in place of copied page-building, and the largest files split.

## 2026-10-14
* **Update**: [The venue screen](features/competitions/the-day.md#the-venue-screen), roadmap item 7: each area in its own colour; busy areas as cards that fill the screen (two rows for ISTO's seven) with the gymnasts and clubs of the flight on now and the next, quiet ones as strips; times always the timetable's, lateness in the area's band; an area running late never goes blank; announcements from the desk across the top; a screen for some areas (`area=`); it keeps the last update when the wifi drops and says how old it is. Who's up now: the marshal taps **Next gymnast** on On the day, and the screen shows who's on, their routine, and the next two. Running numbers (their place in the flight) on every page and sheet. Roadmap item 7 built.
* **Update**: [Who's up now](features/competitions/the-day.md#on-the-day-flights-started-and-finished): on a running flight the marshal taps **Next gymnast** (and **Back**) through everyone's 1st routine then everyone's 2nd, skipping the scratched, and the [venue screen](features/competitions/the-day.md#the-venue-screen) shows who's on, which routine (Set, Voluntary, or 1st/2nd routine) and the next two, only once tapped; undoing a start clears it (migration 31, `POST /day/up` in the [routes](architecture/http-routes.md)). Part of roadmap item 7.
* **Update**: [Lists of people](architecture/rendering.md#lists-of-people-search-and-filters): every list of people has the same search and filters, from shared pieces (`views/lists.templ`, `web/lists.go`, `listTools` in `competitions.js`): Officials, All people, the organiser's Coaches, the desk's People I pick (whose old search never worked), the club's Members and Coaches, a coach's own entries, and the dashboard's entries, which keep filtering on the server so printing follows, while the search narrows them as it's typed. Roadmap item 6 built.
* **Update**: [One link, several roles](features/competitions/links.md#one-link-several-roles) ([ADR 0010](../docs/adr/0010-one-link-several-roles.md)): a person's member, coach and entering-on-their-own records tie together, and shared links (club admin, competition admin, helpers') can be added to a personal page, with tabs between the roles on every page; the comp sec makes a member a coach too; gymnasts entering on their own get one personal page, and existing entry links still work (migration 30). The [routes](architecture/http-routes.md), the guide's new section 6 and the roadmap are updated; roadmap item 5 built.
* **Update**: [All people](features/competitions/entries.md#all-people): a People page under Entries lists everyone at a competition once (gymnasts, partners, officials, coaches) with what they do, and each name opens a read-only page for the organiser with their entries, officiating, coaching, check-in and desk messages; the dashboard, Officials and Coaches pages link to it, and the member's own page is built by the same code. Roadmap item 4 built.
* **Update**: [Roadmap](roadmap.md): item 5 also gives gymnasts entering on their own one personal page for all their entries, grouped by the person rather than by the name typed.
* **Update**: [Dropdowns](architecture/rendering.md#dropdowns): every `<summary>` shows the same arrow (right when closed, down when open) from one CSS rule, so Limits and waiting lists and the dashboard's level headings read as dropdowns; buttons, the routine menu and the "move" link opt out. [Roadmap](roadmap.md) item marked built.
* **Update**: [On the day](features/competitions/the-day.md#on-the-day-flights-started-and-finished): tapping Here, Scratched, Started, Notify and the rest no longer reloads the page: it updates in place, with the check-in lists still open and the page where it was; without JavaScript the browser goes back to the flight. Roadmap item 1 built.
* **Update**: [Competition entries](features/competitions/entries.md#the-menu-and-the-settings-page): the organiser's pages have a menu (Entries, Timetable, On the day, Settings) in place of the row of buttons and the back links, and the links and settings have a Settings page of their own.
* **Update**: [Club and member menus](features/competitions/clubs.md#the-clubs-comp-sec): a comp sec's page is four sections (Competitions, Members, Coaches, Settings) and a member's is tabs (Competitions, Your details), where each competition has a page of its own with its disciplines as collapsed rows; the guide's sections 2 and 3, the [routes](architecture/http-routes.md) and the roadmap are updated.
* **Update**: [Roadmap](roadmap.md): the menus and dropdowns move up to second and third, after the check-in fix, so the people pages are built into the new layout.

## 2026-10-13
* **Update**: [Roadmap](roadmap.md): finding your way round: a menu for organisers, Links and settings on their own page, menus for clubs and individuals, a Competitions tab for individuals, and collapsible lists of people.
* **Update**: [Roadmap](roadmap.md): dropdowns that don't look like dropdowns (Limits and waiting lists first), and a review of them all.
* **Update**: [Roadmap](roadmap.md): sending desk messages and notifications in the background, before the dry run; email decided as Amazon SES in Ireland, with the setup steps in [deploy](operations/deploy.md#notifications).

## 2026-10-09
* **Update**: [Roadmap](roadmap.md): ready for a late-2026 dry run: faster pages, compressed pages, a Feedback button, email on the server, taps without signal, a load test; and for ISTO, staff wifi, the server scaled up for the weekend, and a March rehearsal on a copy of the real competition.
* **Update**: [Roadmap](roadmap.md): next are check-in keeping the flight open, an All people list, one link for several roles, search and filters on lists of people, and venue screen changes (stretch: who's on, which routine, and who's next).
* **Update**: [Features](guide/features.md) lists fees, limits, late changes, helper links, score sheets, notifications, on the day and offline pages; both guide PDFs rebuilt.
* **Update**: The web layer (every page, notifications, push, mail, calendar) moved from the repo root into package `web/`; the root keeps `main.go`.
* **Update**: [Panel check-in and Notify](features/competitions/the-day.md#on-the-day-flights-started-and-finished):
  under each flight on the On the day page, a **Panel** lists the officials
  with **Here**, **Missing** and **Clear**, applied to the event's whole run;
  a missing official links to "what if they leave", a checked-in one clears
  their scratch warnings and is ticked on the chair of judges sheets. **Notify**
  beside anyone not here tells them, their club's comp sec and coaches, or
  both where they should be (desk messages gain a staff audience that skips
  the club's members).
* **Update**: [Scratch warnings](features/competitions/the-day.md#on-the-day-flights-started-and-finished):
  the On the day page now flags a scratched person who still officiates or
  still has other entries in flights that day, and each warning can be
  cleared (**Still officiating**, **Still competing**) by the desk, by the
  person with **I'm here for the rest** on My competition, or by checking in
  another of their entries.
* **Update**: [Pages that work offline](features/competitions/the-day.md#offline):
  the pages a person has opened on their phone (club, member, entry,
  notification and admin pages) still open without a connection, as last
  seen; a banner says the page is old and when it was loaded. Nothing leaves
  the phone.
* **Update**: [The venue screen](features/competitions/the-day.md#the-venue-screen):
  a new **Venue screen** kind of helper link opens a page for a screen at the
  venue and nothing else. Each area has a card with the flight on now (started
  by the recorded times, else the planned one, else a break), its gymnasts
  with scratched ones struck through, the next flight with its warm-up time,
  and how late the area is running. It refreshes itself every 30 seconds.
* **Update**: [Messages from the organisers' desk](features/competitions/messages.md#messages-from-the-organisers-desk):
  a **Desk messages** page for the organiser, co-organisers, chairs of
  judges and timetable links: send a message, or ask people to come to the
  organisers' desk, at once to a club, everyone in a flight, all officials,
  one panel's officials or people picked by hand. It is pushed and emailed
  to those who asked to hear and shown in a box on each recipient's own
  page; the page lists what was sent and how many were told.
* **Update**: [Check-in and scratches](features/competitions/the-day.md#on-the-day-flights-started-and-finished):
  under each flight on the On the day page, mark gymnasts **Here** or
  **Scratched** (or clear it). Scratched gymnasts are struck through on the
  printed marshal, chair of judges and score sheets and marked on My
  competition; if one also officiates that day, the page says so and links
  to "what if they leave".
* **Update**: [Add to calendar](features/competitions/members.md#personal-and-club-timetables):
  a person's or a club's flights and duties from the published timetable
  as a calendar file to add or subscribe to; it updates when the
  timetable is published again.
* **Update**: [Flights started and finished](features/competitions/the-day.md#on-the-day-flights-started-and-finished):
  an **On the day** page for the organiser, chairs of judges and timetable
  links: tap **Started** and **Finished** for each flight of the published
  timetable, planned and actual times side by side, and each area says how
  late it is running, with a link to the delay what-if filled in. People see
  their area's lateness on My competition.
* **Update**: [Entries, changes and sign-offs close separately](features/competitions/opening-and-closing.md#when-entries-changes-and-sign-offs-close):
  changes to entries and coaches' sign-offs can close later than new
  entries; a coach's sign-off reaches the competition without sending
  again. Late changes can be signed off by a coach first, and open once
  changes close.

## 2026-10-08
* **Update**: [Late changes](features/competitions/opening-and-closing.md#late-changes):
  after the deadline, clubs and individuals ask for the changes the
  organiser allows (level or routines, each with a fee if accepted); the
  organiser sees whether each fits and accepts it, into the draft
  timetable and onto the invoice, or says why not.
* **Update**: [ISTO's levels](requirements/isto.md) built in from its 2025
  routines: Novice to Advanced (Set A or B, then a voluntary), Elite and
  Elite-Pro (two voluntaries), and Disability Levels 1–4. A new
  [`linked` rule](requirements/rule-types.md) counts skills one straight
  after another, for "no linked somersaults". Questions on the document are
  answered in [ISTO](requirements/isto.md); synchro,
  DMT and tumbling gaps on the [roadmap](roadmap.md).
  An ISTO organiser answered the questions the same day: set routines don't
  score difficulty, a 2.0 penalty outside the tariff band, and Disability
  Level 5 (an old routine that contradicts itself) is left out.
* **Update**: [Limits and waiting lists](features/competitions/opening-and-closing.md#limits-and-waiting-lists):
  a limit per event; later entries wait in the order they came in and move
  up as places free; the organiser can let one in over the limit; clubs
  and gymnasts see their place.
* **Update**: [Entry fees](features/competitions/opening-and-closing.md#entry-fees): the
  organiser sets fees per entry (by discipline) and per club, records
  payments and prints invoices; clubs and individuals see what they owe.
* **Update**: [Helpers' links](features/competitions/links.md#helpers-links-history-and-concerns)
  ([ADR 0009](../docs/adr/0009-helper-links.md)): the organiser makes links
  for checking cards, chairs of judges, the timetable and officials, or a
  co-organiser, each doing only that; a **History** of every change and who
  made it; and **concerns** any helper can flag for the organiser to
  resolve.
* **Update**: [Roadmap](roadmap.md) priorities: while it's being demoed,
  admin links that can do less with a change history, entry fees, limits
  with a waiting list, then the day itself; ISTO 2027's entries open early
  in 2027, the competition is early April.
* **Update**: On the [roadmap](roadmap.md), still to put in order: flights
  started and finished by the marshal, check-in and scratches, a "now on"
  screen, pages that work offline, copying last year's competition, more
  admin links each able to do less, a change history, entry fees, limits
  per level with a waiting list, judges' qualifications, add to calendar,
  and messages from the organisers' desk to a club.
* **Update**: Recorders' **score sheets** to print from the timetable: a
  landscape page a flight, a row per gymnast in running order, a box for
  each judge's mark of each routine (the panel's own execution, HD and
  synchronisation judges), difficulty, penalty and totals, all left to
  fill in. Officials can open their own panels' sheets on their phone.
* **Update**: Sign-offs made before approved coaches existed (they kept only
  the coach's name) now count once that coach is approved, where the name
  is exactly one of the club's coaches (migration 18).
* **Update**: [Notifications](features/competitions/messages.md#notifications)
  by phone push (ADR 0008 step 2): **On this phone** on the same pages, with
  a service worker and web manifest (iPhones from the home screen), the
  app's own VAPID keys, and messages encrypted and signed on the standard
  library. Needs nothing set up, so "Tell me about changes" shows now.
* **Update**: [Notifications](features/competitions/messages.md#notifications)
  by email ([ADR 0008](../docs/adr/0008-notifications.md) step 1): members,
  individuals, comp secs and coaches opt in per competition, confirm their
  email, and get one email per batch of changes (timetable, officiating,
  cards) after a 10-minute wait, with Notify now and no wait on the
  competition's days. Needs `SMTP_HOST` and `MAIL_FROM` on the server. The
  delay "what if" no longer brings an event's flights after lunch earlier,
  and its Ease it options show they open.
* **Update**: [Going live](features/competitions/opening-and-closing.md#going-live): a
  new competition starts private, its links showing when entries open; the
  organiser goes live now or at a set time, and can make it private again
  to pause entries, keeping those made. Dashboard levels start folded, with
  Expand all and Collapse all, remembered in the browser. The
  [roadmap](roadmap.md)'s next steps: notifications, the "what ifs'"
  missing checks, saying what a manual change breaks, then splitting an
  event by routine.
* **Update**: Draft and published timetables: once published, every change
  the organiser makes (planning, moves, officials' seats, a kept delay or
  leaving official) is a draft until **Publish changes**; attendees see the
  published copy. **Discard changes** goes back to it. The delay and
  leaving-official "what ifs" can be kept in the draft.
* **Update**: [Personal and club timetables](features/competitions/members.md#personal-and-club-timetables):
  once published, the panel timeline with a person's flights and panels
  picked out, or everywhere a club has someone competing or officiating,
  named; the rest faint, or hidden with "Only these". Linked from members',
  individuals', coaches' and comp secs' pages.
* **Update**: [Finding entries](features/competitions/entries.md#dashboard)
  on the organiser's dashboard: search by name, filters by club, coach,
  checked, sign-off, video, men or women and problems, sorting, levels that
  fold away with "12 of 96" counts and a list to jump to, and printing or
  downloading what's shown.
* **Update**: [Removing and holding entries](features/competitions/entries.md#removing-and-holding-entries):
  the organiser ticks entries and removes them (not sent or changed again
  until restored) or holds them for changes (sent again, then accepted
  back in), with an optional reason for the club, the gymnast or both;
  they're out of every count, card, CSV and timetable, and listed to
  restore. On the [roadmap](roadmap.md): personal and club timetables laid
  out like the panel timeline.
* **Update**: On the [roadmap](roadmap.md): ways round the organiser's
  entries: collapsing levels, searching for a person, filtering by coach,
  checked, sign-off, video and more, sorting, and printing what's shown.
* **Update**: [Synchro partners](features/competitions/entries.md#events-and-synchro)
  see the pair's entry once they confirm: on their own page, their coach's
  and their club's, under **Synchro as a partner**, even if their club
  isn't entered. Both gymnasts' entries warn when the pair is at the wrong
  level for their individual ones.
* **Update**: "Hand changes" are "manual changes" on the pages and in the
  guide. On the [roadmap](roadmap.md): officials' changes go in the draft
  timetable too, and a manual change is to say at once what it breaks and
  offer fixes.
* **Update**: On the [roadmap](roadmap.md): a synchro partner, their coach
  and their club see the pair's entry once the partner confirms (decided);
  a coach per discipline, and synchro signed off by both partners' coaches,
  noted as possible additions.
* **Fix**: synchro panels can have HD judges too, like trampoline's (none
  until the organiser adds them); the demo gives synchro 2.
* **Update**: Individuals' coaches (ADR 0007 step 4, the last): where a
  competition approves coaches, a gymnast entering on their own names their
  coach with a qualification and certificate; the organiser approves them
  under **Individuals** on the Coaches page; the sign-off link works once
  they're approved, and the coach signs off as themselves.
* **Update**: [Approved coaches](features/competitions/clubs.md#coaches)
  (ADR 0007 step 3): organisers can require coaches approved, with the
  lowest level per discipline; clubs tick and send coaches; the organiser's
  **Coaches** page shows certificates and whether each meets the level, to
  approve, refuse or withdraw (approving again, choosing whether earlier
  sign-offs count). Sign-offs record their coach and count only while that
  coach is approved; unapproved coaches can't sign off.
* **Update**: [Coaches](features/competitions/clubs.md#coaches)
  (ADR 0007 step 2): the comp sec says whether each coach signs off
  routines (one who doesn't sees entries without the buttons), and gives
  coaches qualifications from the built-in list, each with a photo or PDF
  of its certificate (up to 10 MB, four per coach), stored with the coach.
* **Update**: [ADR 0007](../docs/adr/0007-approved-coaches.md) accepted:
  approved coaches. A built-in list of coaching qualifications (levels 1–4
  by discipline, either body), certificates stored in the database and kept
  with the club, clubs saying which coaches sign off and ticking which go
  to each competition, organisers approving them (choosing, on approving
  again, whether earlier sign-offs count), and only approved coaches'
  sign-offs counting.
* **Update**: [Officials rota](features/competitions/officials.md#officials-rota)
  (ADR 0006 step 3): each event's panel is filled once, with people free
  for all its flights, and judges all of them; the organiser can let
  recorders, or marshals, change between flights (each on its own). Seats
  no one could take are counted a seat per event ("on 3 panels"); a seat
  given by hand goes on the event's other flights; the officials rota gives
  one line per event ("all 5 flights"); and **What if an official has to
  leave?** fills each seat for the rest of the event, with one person.
  Planning prefers times when an event's judges are free for all of it.
* **Update**: [Timetable](features/competitions/timetable.md#the-timetable)
  runs (ADR 0006 step 2): each event's flights are planned back to back on
  one area and day, numbered in the order they run, and by default all
  before or all after a break (**Events can run across breaks** to allow
  it). **Move event** moves all of an event's flights, **Earlier** reorders
  them, and an event split up by hand is listed as a problem. The delay
  "what if" keeps an event's flights together. Planning tries events tied
  to a day first, then the longest, puts what didn't fit first next time,
  and tries a windowed lunch at different times; the demo's biggest events
  run across lunch.
* **Update**: [ADR 0006](../docs/adr/0006-one-panel-per-event.md) proposed:
  one panel for a whole event, amending ADR 0005. The scheduler places an
  event's flights as one run on one area and day, the rota fills its panel
  once, flights are numbered in the order they run, and an organiser can
  rarely split an event by routine across two areas.
* **Update**: Tried with an ISTO organiser: approving coaches and removing
  entries were their two big asks, next on the [roadmap](roadmap.md) after
  the biggest priority, one panel for all of an event's flights.
  An organiser ticks entries (one by one or a club at once) and removes
  them or puts them on hold asking for changes, with an optional reason for
  the club, the member or both, and can restore them. Approved coaches'
  qualification is picked from a list of BG and Gymnastics Ireland levels,
  a higher level counting; no expiry date; a club's certificate is kept for
  its next competitions. A held entry sent again waits for the organiser.

## 2026-10-07
* **Update**: Decided on the [roadmap](roadmap.md): one panel, every seat,
  for all of an event's flights, which run back to back on one area; an
  event split across panels only rarely, by routine. Flights are to be
  numbered in the order they run.
* **Update**: Decided on the [roadmap](roadmap.md): an organiser can
  require approved coaches, sent by clubs (or named by individuals) with a
  certificate and approved per competition; only approved coaches sign off,
  and a withdrawn approval undoes their sign-offs.
* **Update**: Decided on the [roadmap](roadmap.md): opt-in notifications
  for members, individuals, comp secs and coaches when a flight moves,
  duties change or a card is checked, by phone push and email (clubs
  always email), an email given only by someone 18 or over or as a
  parent's. Notifications wait for a grace period after a change goes live,
  then go out one per person told (a club's covers all its members, a
  gymnast's all their events), summarising what changed; the organiser can
  notify now or turn the wait off on the competition's days; what's left is
  [on the server](roadmap.md#the-owners-on-the-server).
* **Update**: Decided on the [roadmap](roadmap.md): a kept "what if" is a
  draft the organiser publishes, as is every change to a published
  timetable; and a competition is set up in private, its links showing
  when entries open, and goes live by a button or at a set time (and can be
  made private again to pause entries).
* **Update**: Confirmed that "the lower level" for a synchro pair a level
  apart means the easier one, as built; the [roadmap](roadmap.md) keeps only
  warning the gymnast on their own page.
* **Update**: The [competitions guide](guide/index.md) says a
  synchro pair enters one routine (the level's voluntary) wherever it
  mattered, and gives synchro's default timing.
* **Update**: The [roadmap](roadmap.md) says where things are (every step of
  ADR 0005 built, synchro as ISTO runs it, the on-the-day "what ifs") and
  proposes next steps.
* **Update**: [What if an official has to leave?](features/competitions/officials.md#what-if-an-official-has-to-leave):
  each of their seats filled by someone free or by moving others round,
  easiest to fill or fewest changes, without changing the rota.
* **Update**: [What if there's a delay?](features/competitions/timetable.md#what-if-theres-a-delay):
  hold up areas from a time for some minutes and see the later flights shift
  (or move to another area when they'd overrun or clash), without changing
  the timetable. It can be eased: breaks moved, shortened or worked through,
  shorter changeovers, quicker turns, bigger flights, or running over.
* **Update**: A synchro pair enters one routine, the level's voluntary: the
  entry form, card, dashboard, printed cards, CSV and sheets show just it.
* **Fix**: The timetable report's spare time counted blocked time, so a day
  ending with awards looked full however little ran. Each day now says when
  its flights end and the time free after them that isn't blocked off for
  the whole venue.
* **Fix**: The rota report's "Seats no one could take" counted flights, not
  seats; it now says both ("11, on 3 flights").
* **Update**: The [demo](operations/deploy.md#demo-competition) is bigger:
  25 clubs and about 400 gymnasts over three days of 09:00 to 17:30, with a
  general warm-up, an hour's lunch, and on Sunday synchro (three events of
  grouped levels, mixed pairs) and an hour's display. Synchro defaults to 2½
  minutes per pair, who do one routine, and its flights count pairs.
* **Update**: [Synchro](features/competitions/entries.md#events-and-synchro)
  levels can be paired into one event ("BUCS L1/L2"), each pair saying which
  level they're doing; a pair entered at a level other than their individual
  levels give (the same, or the easier of two a level apart) is flagged.
* **Update**: Synchro panels have 2 synchronisation judges by default, a
  setting on the [officials](features/competitions/officials.md#officials)
  page, filled by the rota from synchro's judges.
* **New**: **How it's judged**. Every skill card, and the "Add a skill" card,
  opens a pop-up with the execution deductions that can apply to that skill
  (shape, legs and feet, arms, opening and twist, and the landing on the last
  element), each with its amount, an explanation and the Code of Points
  reference, and how the score adds up. The list is worked out from the
  skill's attributes by rules from the FIG Code of Points 2025–2028 §13, §16,
  §20 and the Part II drawings, so custom skills get one too
  ([execution judging](domain/execution.md)).
* **Update**: The [panel timeline](features/competitions/timetable.md#the-timetable)
  runs at an even time scale, and comes in two views: without officials
  (every day side by side), and **with officials**, a sheet for each day's
  area with a column for each seat on its panel and who has it.
* **Update**: Step 6 of ADR 0005, [simulation](features/competitions/timetable.md#simulation):
  the organiser tries entries per event, gymnasts in all, clubs, judges,
  chairs and helpers against the venue setup; stand-ins are planned with the
  real scheduler and rota, and scenarios sit side by side (when each day's
  flights end, what doesn't fit and what would, empty seats), without
  touching the timetable. Every step of ADR 0005 is now built. A scenario
  can say what judges each club must bring for every so many of its
  competitors in a discipline, and how many of them can chair; a club
  brings the sum of its quotas, and a percent of the clubs' judges can also
  judge other disciplines.
* **Update**: The [panel timeline](features/competitions/timetable.md#the-timetable)
  (roadmap, from the demo): every day side by side, a column per area, time
  running down, each flight and blocked time with who officiates it; printed
  on A3 landscape or downloaded as CSV. Linked from the timetable as
  **Panel timeline**.
* **Fix**: Judging levels ran the wrong way for BUCS: "up to" a level and
  "only levels below their own" went by the order the form sent, hardest
  first for BUCS, so "up to BUCS L5" allowed L1 to L5. A competition's levels
  now have an [order](features/competitions/officials.md#officials),
  easiest first: built-ins by rank (BUCS turned round), the organiser's own
  after them, and any level moved under Links and settings. Older
  competitions are put in order when read.
* **Update**: A [demo competition](operations/deploy.md#demo-competition):
  `tariffCalculator demo` fills `DATA_DIR` with a made-up student
  competition (clubs, coaches, entries with some problems, officials, a
  planned and published timetable) through the real pages, and prints the
  links to open.
* **Update**: Trampoline panels can have HD (horizontal displacement) judges,
  2 where no machine measures it: a setting on the
  [officials](features/competitions/officials.md#officials)
  page, none by default, filled by the rota like any judge.
* **Update**: Timetable tidy-ups: names that look like one person entered
  twice are flagged; capping an event's entries is among the fixes; planning
  prefers times when an event's judges are free; blocked time (an ad hoc
  event) can need officials, staffed by the rota.
* **Update**: [My competition](features/competitions/members.md#my-competition)
  (competitions 5): one page per person per competition with their events
  and cards, flights, place in the order, rough routine times, duties and
  the published timetable with them picked out.
* **Update**: Step 5 of ADR 0005, the [officials rota](features/competitions/officials.md#officials-rota):
  planning fills every flight's panel from the people who offered, never
  while they compete, with own-club judging shared, rules about people (a
  role at an event, not officiating, hours), seats changed by hand, coach
  clashes avoided and reported, the rota printed and duties shown once
  published. The [competitions guide](guide/index.md) covers it.
* **Update**: The [timetable](features/competitions/timetable.md#the-timetable)
  puts someone with little rest between two flights (less than twice the rest
  setting) early in the first running order and late in the second; a redraw
  keeps it.
* **Update**: Step 4 of ADR 0005, the [timetable](features/competitions/timetable.md#the-timetable)
  plans over the venue's days and named areas: blocked time, the organiser's
  rules (must or prefer), timings per discipline, rest between a person's
  turns, and no one in two places at once. The report says when each day
  finishes, what doesn't fit and which change would make it fit. The
  [competitions guide](guide/index.md) covers it.
* **Update**: Step 3 of ADR 0005, [officials](features/competitions/officials.md#officials):
  members, comp secs and individuals say what each can judge and help with
  (sent with the club's entries), the organiser adds people with no club and
  marks people qualified, and each discipline's panel defaults to the Code of
  Points' and can be changed, with the rule for who may judge what. The
  [competitions guide](guide/index.md) covers it.
* **Update**: [ADR 0005](../docs/adr/0005-multi-discipline-timetabling.md):
  ISTO runs over 2½–3 days, so the venue has days, each with its own hours;
  panels default to the Code of Points' (a CJP, 6 execution and 2 difficulty
  judges for every discipline) and every number is a setting: panels, minutes
  per competitor, minutes between flights, who can judge what, and rest
  ([open questions](open-questions.md)).

## 2026-10-06
* **Update**: Step 2 of [ADR 0005](../docs/adr/0005-multi-discipline-timetabling.md),
  [events](features/competitions/entries.md#events-and-synchro):
  synchro, tumbling and DMT alongside trampoline; a member's entry per
  discipline (migration 6 keeps existing entries as trampoline); synchro pairs
  of any two gymnasts confirmed by a partner link. The
  [competitions guide](guide/index.md) covers them and the
  timetable, and its PDF is rebuilt.
* **Update**: The user guide is split in two: the
  [routine builder guide](guide/routine-guide.md) (building, checking,
  requirements, levels, view, print, share) and the
  [competitions guide](guide/index.md) (organisers, comp secs,
  members, coaches, individual entrants), each with a PDF built by
  `scripts/guide-pdfs.py`.
* **Update**: The requirements editor flags rules that contradict each other
  or can't be met ([framework](requirements/framework.md)), without blocking
  the save. The [view screen](features/view.md) has a **Share** button, as in
  the builder. [User guide](guide/routine-guide.md) and its PDF updated.
* **Creation**: [ADR 0005](../docs/adr/0005-multi-discipline-timetabling.md)
  (accepted): timetabling for ISTO, across trampoline, synchro, tumbling and
  DMT, with people who compete and judge, the venue's strict end time, rest
  between turns, own-club judging balanced, and simulation. The officials rota
  (competitions 4) becomes part of it, and organisers can block off time
  for lunch, awards and ad hoc events taking entries on the day, and set
  their own rules (what happens where, who does what), each must or prefer
  ([roadmap](roadmap.md), [open questions](open-questions.md)).
* **Update**: The [timetable](features/competitions/timetable.md#the-timetable)
  (roadmap: competitions 3): men and women ranked separately where the
  organiser chooses, flights planned on panels (split separately from
  ranking), adjusted by hand, printed for marshals and the chair of judges,
  and published to clubs and gymnasts.
* **Update**: [Roadmap](roadmap.md) priorities: the timetable and flight
  planner (competitions 3) is next; the difficulty judge helper (2) moves to
  the bottom, as it would be hard to make reliable enough to use.
* **Update**: CI runs the tests on every pull request, so checks show on a PR
  before merging; only pushes to `master` deploy ([deploy](operations/deploy.md#ci)).
  `master` now requires the test check before a PR merges, and auto-merge is
  allowed.
* **Update**: The [user guide](guide/routine-guide.md) has a section 7,
  "Competitions and clubs": private links, running a competition, running a
  club, entering through a club, signing off as a coach, entering on your own,
  and what's kept. [Features](guide/features.md) lists competitions and clubs,
  and the [PDF](guide/routine-guide.pdf) is rebuilt.
* **Update**: Competition storage is live on tariff.pardy.ie: the server has
  the `/srv/data/tariff` volume and `DATA_DIR`, the pages work at
  `/competitions` (not linked from the calculator), and the nightly backup
  includes the database ([deploy](operations/deploy.md#competition-storage),
  [roadmap](roadmap.md), [competition entries](features/competitions/index.md)).
* **Update**: Coach sign-off for [competition entries](features/competitions/clubs.md#coaches)
  (ADR 0004 Decision 11): the comp sec adds coaches, members choose theirs
  (or the comp sec assigns), a coach's page lists the entries they see to
  sign off or say not yet, and a competition can require sign-off, flagging
  entries without one. Individuals get a sign-off link for their coach.
* **Update**: [Competition entries](features/competitions/index.md): an
  entry a club sent for a member who has since withdrawn it (or left the
  club) is marked "Withdrawn" on the organiser's dashboard and entry page,
  and isn't counted, printed or listed as a problem, until the club sends
  again and it goes. The CSV has a Withdrawn column. On a member's page and
  the comp sec's page for a member, the form to change an entry starts
  closed under the checked entry.
* **Update**: Step 7 of ADR 0004: competition storage on the server is
  described in [deploy](operations/deploy.md#competition-storage). The
  `/srv/data/tariff` volume, `DATA_DIR` and nightly SQLite backup are a change
  to the server repository, to apply before entries go live. The pages are
  reached at `/competitions`; the calculator doesn't link to them, for now.
* **Update**: Step 6 of ADR 0004, video proof for [competition entries](features/competitions/index.md):
  the organiser asks for none, some skills (any triple, any double or more,
  any skill of a tariff or more) or each whole routine, and can change it.
  Gymnasts add a link per exercise (YouTube, Google Drive, Vimeo, Dropbox or
  OneDrive, https only) with a note; each entry shows which skills need video.
  The dashboard and CSV show missing, provided, OK or need more; the organiser
  opens videos in a new tab (never embedded) and marks them OK or "need more"
  with a note the club and gymnast see. A new link clears the review.
* **Update**: Step 5 of ADR 0004 for [competition entries](features/competitions/index.md):
  the organiser marks entries checked with a note (shown to the club and the
  gymnast; a changed entry needs checking again), prints cards (the tariff
  sheet filled in, one exercise per page, for everything, a level, the
  dashboard's filter, the unchecked or one entry), downloads a CSV, and closes
  or reopens entries. Expired competitions and clubs are deleted every 6 hours.
* **Update**: Step 4 of ADR 0004, the club pages for
  [competition entries](features/competitions/index.md): a comp sec creates a
  club and enters it through a competition's club link; members join through
  the join link and keep their entries on their own page (its link saved in
  their browser); the comp sec sees each competition's entries (not sent,
  sent, changed since sent, withdrawn), sends new and changed ones or all
  again, changes an entry on a member's behalf, gives a member a new link, or
  removes them. `/competitions` lists every link saved in the browser. Stored
  times now keep microseconds, so a change straight after a send shows.
* **Update**: Step 3 of ADR 0004, the first [competition entries](features/competitions/index.md)
  pages: create a competition (built-in levels and the browser's own), the
  organiser's dashboard by level (filter by club or problems), each entry
  checked, replacing the admin link, deleting, and individual entry with a
  personal link to change or withdraw it. Not linked from the calculator, and
  on only where `DATA_DIR` is set ([routes](architecture/http-routes.md#competition-pages)).
* **Update**: Step 2 of [ADR 0004](../docs/adr/0004-server-storage-secret-links.md)
  for [competition entries](features/competitions/index.md): a `competitions`
  package (competitions, the levels they offer, entries and their checking)
  and a `store` package (SQLite with secret links, deadlines, limits, and
  deletion 120 days after the competition or a club's last use). No pages
  use them yet. A level's two exercises are now checked by
  `requirements.CheckPair` in both the builder and stored entries
  ([levels](requirements/levels.md), [stack](architecture/stack.md)).
* **Update**: [ADR 0004](../docs/adr/0004-server-storage-secret-links.md)
  clarified: a comp sec gives a member who lost their link a new one (links
  are stored as hashes, so can't be shown again), and a competition entry is
  checked with its requirements' checks, never the gymnast's own.
* **Update**: The [roadmap](roadmap.md) says a competition's entries are
  deleted 120 days after it, as ADR 0004 does.

## 2026-10-05
* **Update**: Competitions can ask for video proof that a gymnast can perform
  their routine safely: a link per exercise (an unlisted YouTube video, a
  Drive file), for chosen skills or the whole routine, reviewed by the
  organiser. Never uploaded or played in the app
  ([ADR 0004](../docs/adr/0004-server-storage-secret-links.md) Decision 10,
  [competition entries](features/competitions/index.md)).
* **Update**: [Deploy](operations/deploy.md): the old Render address now
  redirects to tariff.pardy.ie, keeping the path and any share link; links to
  the server repo point at its GUIDE.md and CONTRACT.md.
* **Update**: [Roadmap](roadmap.md) priorities: card collection first, the
  routine suggester moved to the bottom, and ISTO's levels
  ([open questions](open-questions.md)) not expected for a while. The tariff
  sheet and menus checked on an iPhone; the domain question is closed.
* **Update**: The [user guide](guide/routine-guide.md) covers the new picker
  tabs, Expand and Collapse all, and the sheet's toolbar staying on screen. It
  now comes as a [PDF](guide/routine-guide.pdf) too, rebuilt with
  `scripts/user-guide-pdf.py` whenever the guide changes.
* **Update**: The picker's Somersaults and Twists tabs are one tab, Singles,
  lining up with Doubles and Triples, and "Drops & seat" is now "Body
  landings" ([skill catalog](domain/skill-catalog.md)).
* **Update**: Pop-up menus (the builder's More, the sheet's "Show on sheet",
  the view's Show) keep themselves on screen; the More menu ran off the left
  edge when its button wrapped on a phone. The [tariff sheet](features/tariff-sheet.md)'s
  toolbar stays at the top as the sheet scrolls, and its detail fields no
  longer push a 320px screen sideways.
* **Update**: The app is live at <https://tariff.pardy.ie> on the self-hosted
  server, deployed by CI on every push to `master`
  ([deploy](operations/deploy.md)); Render is to be retired. The name stays
  for now, competition and club tools included ([roadmap](roadmap.md)).
* **Update**: Fixed the [tariff sheet](features/tariff-sheet.md), which stayed
  on "Loading the current routine" since 2026-10-04: its `hx-vals` wasn't an
  object literal, so htmx couldn't send the routine. A test now checks every
  template's `js:` `hx-vals` ([testing](architecture/testing.md)).
* **Creation**: [Competition entries](features/competitions/index.md)
  (planned): the organiser's dashboard, one-entry view, printing and export,
  and what comp secs and members see.
* **Creation**: [ADR 0004](../docs/adr/0004-server-storage-secret-links.md)
  (accepted): SQLite storage with secret links and no accounts, for
  competition card collection ([roadmap](roadmap.md)). Members enter through
  their club, whose competition secretary sends entries to each competition;
  individuals can enter directly where the organiser allows.
* **Creation**: A [roadmap](roadmap.md) for competitions and clubs, starting
  with competition card collection.
* **Creation**: A [guide](guide/) for gymnasts and coaches:
  [features](guide/features.md) and a step-by-step
  [user guide](guide/routine-guide.md).
* **Update**: Brought the bundle up to date with levels: skill names lead with
  the shape for single somersaults, the [view screen](features/view.md) opens a
  level entry from Levels mode, and the tariff sheet, stack, tests and overview
  pages mention levels.
* **Update**: View with two routines side by side shows both (each column also
  has its own View), and a level being worked on can be shared by link with
  its routines.
* **Update**: Set routines are built in the Routine Builder (More → Save as a
  set routine) or made from a routine already built, and edited there; the
  requirements editor no longer writes them element by element. The level
  editor asks for the structure first (set routine then voluntary, one
  voluntary, two voluntaries, set routine for both) and offers each slot only
  what fits.
* **Update**: "Check against" lists each level's voluntary requirements, named
  after the level (or by exercise when its two differ); set routines are a
  starting point ("Start from a set...") rather than requirements.

## 2026-10-04
* **Update**: Levels and routines are kept apart. "Check against" lists
  requirements only; the builder's new Levels mode shows a level's tabs (set
  routines as prescribed, side by side if wanted) and links ordinary routines
  to its voluntaries. Level routines from earlier became level entries. On the
  view screen, rows now fit their column, so difficulty no longer runs off the
  edge.
* **Update**: The [view screen](features/view.md)'s Show menu lists the
  routines on screen by name (Set 1, Set 2, Voluntary) to show or hide, in
  place of "The other exercise" and "Other set routine options".
* **Update**: "Add to" lists every saved routine (a level routine by
  voluntary tab), not just the ones on screen. Single fronts, backs and baranis
  are named shape first ("Tuck Back", "Pike Barani").
* **Update**: A [level](requirements/levels.md) routine holds both exercises
  as tabs (e.g. Set 1, Set 2, Voluntary) instead of two paired routines:
  set routines show as prescribed without loading, and a set can be copied into
  the voluntary. On wider screens the skill card's Add button sits at the end of
  its row instead of stretching across the card.
* **Update**: The [view screen](features/view.md) shows a routine, or a
  level's pair, full screen without scrolling, with a Show menu to turn each
  kind of information on or off. Linked from the routine builder's View button.
  A level's set routine options that no routine is doing show too, so both
  options appear beside the voluntary.
* **Update**: [Levels](requirements/levels.md) pair requirements for a
  competition's two exercises: built in for every BUCS, FIG and BG level, and
  written by coaches in a level editor. Routines doing a level's exercises are
  paired in the builder and checked together: when the first exercise scores
  only some elements, their difficulty carries over and they can't be repeated
  in the second. Pairs and levels travel in share links.
* **Update**: The 0.1 for shaped jumps and seat changes is confirmed correct
  ([tariff](domain/tariff.md)); removed from the open questions.
* **Initialization**: Created this bundle (OKF v0.2) covering the domain,
  requirements, features, architecture and operations, linked to the
  [server bundle](https://github.com/jackpardy/server/blob/main/knowledge/index.md).
* **Context**: The same day the app gained saved routines, side-by-side
  comparison, the [requirements framework](requirements/framework.md) with
  built-in BUCS, FIG and British Gymnastics requirements,
  [sharing by link or QR](features/sharing.md), the
  [skill picker and search](domain/skill-catalog.md), and the
  [tariff sheet](features/tariff-sheet.md).

## 2026-10-03
* **Context**: [ADR 0002](../docs/adr/0002-server-rendered-frontend.md)
  accepted and carried out: the UI moved to templ, the static assets were
  embedded, and drag-to-reorder moved to SortableJS. The engine was pinned to
  the 139 CoP worked examples, and Docker plus a deploy workflow were added.

## 2026-06-23
* **Context**: [ADR 0001](../docs/adr/0001-architecture.md) written; naming
  and routine validation moved into the `skills` package.

## 2025-03-28
* **Context**: First version: a Go and htmx prototype.
