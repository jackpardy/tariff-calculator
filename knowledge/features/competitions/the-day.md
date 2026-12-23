---
type: Feature
title: The day itself
description: "Running the day: flights started and finished, check-in and scratches, who's up now, taps without signal, the venue screen, and pages that open offline."
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [On the day: flights started and finished](#on-the-day-flights-started-and-finished)
- [The venue screen](#the-venue-screen)
- [Offline](#offline)

# On the day: flights started and finished

Once the timetable is published, **On the day** (a button on the entries
page, and `/day` under the admin link; the
[marshals' link](links.md#the-marshals-link) opens here) is where the marshal or chair of
judges records what really happened. It shows one day at a time (today's if
today is a day of the timetable, else the first; tabs switch), as an
**overview** of the areas with flights that day: a card for each, with how
it's running, the flight it's on (the first not finished) with who's up and
its check-in and panel counts, the next flight, the one tap that comes next
(Started; Warm-up over; Next gymnast; or Finished once the last routine is
on, or no one is left), and **Open**, its own page (`/day?day=N&area=<name>`).
An area's **own page** has that flight in full, in the order a marshal uses
it: Started at the top, then Warm-up over there until it's tapped, then who's
up, Check-in and Panel as open sections, Finished and Undo at the bottom and
Correct the times under them; then its
later flights and those finished, each closed, opening to the same. Every
form on an area's page posts the area too, and comes back to that page.
**Find a name** on the overview searches everyone in each area's flights,
shown only when found, each linking to their flight on its area's page (on a
phone, how the areas are running and the notes on scratched gymnasts step
aside until it's cleared, so who it found is right under it); on
an area's page it searches its check-in rows. Each flight shows its three
planned times, when it actually started, its warm-up was over and it
finished ("Started 09:02 · warm-up over 09:14 · finished —"), and who tapped
it. Its chip says **Not started**, **Warming up**, **Competing** or
**Finished** (running late is the area's chip). **Started** (a flight not yet
started), **Warm-up over** (see below), **Finished** (started, not finished)
and **Undo** (takes back the latest: the finish, else Warm-up over, else the
start: it posts `undo-finish`, `undo-warm-up` or `undo-start`, so the same
tap sent twice takes back only the one, and the repeat quietly changes
nothing) post to
`/day/flight`, which stores the time it was tapped (now, or earlier for a
tap kept without signal: see below) (`flight_times`,
one row per published flight, keyed by the flight's ID; see
`competitions.FlightKey`, and `PlaceKey` for a flight without one). A tap
that changes nothing (someone else got there first) is ignored and says so.
It always works from the **published** timetable, so planning again or
moving flights in the draft doesn't lose the times, and as a flight keeps its
ID, neither does republishing it moved to another area or day, or
renumbered: its start, its panel's check-ins and who's on go with it.
Migration 34 gave timetables saved before then IDs (a draft flight taking
its published flight's, by place or else by event and gymnasts) and moved
the day's rows from each flight's place to its ID. Organiser, "everything", chair-of-judges and timetable links
can use it, and each tap is in the history ("Marked a flight started: BUCS
L3 · flight 1 of 2 (Panel 1)"; "Marked a flight's warm-up over: …").

<a id="double-taps"></a>**A double tap counts once** (2026-12-22). A second
tap on an area's flight buttons (these, **Next gymnast** and **Back**) within
0.6 seconds of the last one counted is left out (`oneTap` in `dayPage`,
`static/js/competitions.js`): it would land on what the first brought there
(Warm-up over in Started's place, the next flight in Finished's), or pass a
gymnast. A check-in's buttons [never move](#check-in-rows), so every tap on
them counts.

**Warm-up over** (roadmap 15, built 2026-11-11) is the moment a flight's
warm-up ends and its competing begins (`what=warm-up`, kept in
`flight_times.warm_up_over_at`, migration 53, with who in the row's `who`
as for the others). After Started it's the tap that comes next: big, at
the top of the area's page and on the overview's card, with Finished beside
it less marked and Next gymnast less marked in who's up. The flight says
**Warming up** until it's tapped, then **Competing**. It can be skipped and
never gets in the way: Finished, and the first Next gymnast, work without
it as before. Once who's up has reached a gymnast without it, the flight
says Competing, Warm-up over is no longer offered, and the warm-up is left
unmeasured (no time is made up). Nothing else about a flight's states
changes. It's refused without a Started ("BUCS L3 hasn't started, so
Warm-up over wasn't recorded.", as Finished is), before the start or after
the finish; and a Finished before it is refused. The links that may tap
Started may tap it.

**The day's real times.** On the overview, for links that can see the
timetable, **Real times today** opens to a line for each discipline with a
flight measured: its real warm-up and competing a competitor, beside
Setup's figures ("Trampoline: warm-up 1.2 min a competitor (set 1),
competing 4.6 (set 5), from 6 flights"; "set 0, at least 10 min" where
Setup has a least warm-up; each with its own count when they differ). Warm-up is from Started to Warm-up over, competing from Warm-up
over to Finished, over the flights' gymnasts (`competitions.MeasuredTimes`);
a flight whose Warm-up over was skipped counts for neither, one not finished
only for its warm-up.

**How late an area is** (`competitions.Lateness`): on that day and area, take
the flight with the latest recorded event (finishing beats starting for the
same flight), and compare the actual time with the planned one, the flight's
end if it finished and its start if it only started. Late is positive, early
negative, and an area with nothing recorded says "Nothing started yet".
Times marked on another date than the day's (trying the page before the
competition, say) don't count: the area says "Not measured". The
area's header reads "Running 15 min late", "On time" or "5 min early", with
what it's measured from, and when the measured flight's Warm-up over was
tapped, when its competing began against the plan ("measured from BUCS L3
finished at 09:30 · competing began 09:14, 4 min late"). Warm-up over
doesn't change what lateness is measured from.

Where an area is late, **What if: see the rest of the day** (for links that can
use the timetable) opens the [delay](timetable.md#what-if-theres-a-delay) page with the
day, area, the time of the measured event and the minutes late filled in; it
shows what holding up the area by that long does to its later flights. Nothing is saved from the day page.

Attendees see it too: on **My competition** (the same today-only rule), a line
at the top for each area their flights are on that is running 5 or more minutes
late or early, such as "Panel 2 is running about 15 min late (as of 10:40)",
in hours and minutes from an hour as on the day page ("1 h 5 min early").

**The page stays where it is** (built 2026-10-14). Every button on the day
page (flight Started/Finished/Undo, check-in, panel, Notify, Still
officiating/competing) is still a plain form that posts and redirects (303)
back to `/day?day=N`, so it works without JavaScript. The page marks its
parts with ids and keys so the browser can keep its place: `#day-notice` and
`#day-warnings` (always there, though they may be empty), `#day-areas` (which
carries `data-day-page`, the marker for the script), `area-…` on each area's
block and `flight-…` on each flight's box (ids made from the name or the
flight key by `idPart`, which turns every byte that isn't a letter, a number
or "-" into `_` and two hex characters, so different keys never share an id),
and a `data-key` on every `<details>` (`checkin:<flight key>`,
`panel:<flight key>`, `notify:<as>:<flight key>:<person>`). Without
JavaScript, each handler's redirect ends in a `#fragment` for the flight's box
(the warnings, for Still officiating/competing), so the browser lands back on
it; the notice stays in the query, and its block is sticky at the top of the
screen so it's seen from there. With JavaScript (`dayPage` in
`static/js/competitions.js`), a tap on a form inside the areas or the warnings
is sent in the background as a plain urlencoded form
(`new URLSearchParams(new FormData(form, submitter))`, so the tapped button's
name and value go; the history, which reads `r.Form`, would not see a
multipart body). The page it is redirected to is parsed, and the notice,
warnings and areas are swapped for the fresh ones, with the `<details>` that
were open still open (a Notify list closes once sent), the flight kept at the
same place on the screen, and the tapped button disabled meanwhile (taps go
through the phone's queue instead: see taps without signal, below); taps are
sent one at a time. If the request fails or the answer isn't the day page, the
form is submitted the usual way (with the tapped button added back as a hidden
input) and the server's redirect brings the person back to the flight. So a
form can reach the server twice (the first request went through, but its
answer was lost), and every day tap is safe to repeat: check-in, panel and
Started/Finished set a state, Undo says which it takes back, Next gymnast and
Back post the gymnast and routine shown, and Notify posts a one-off id. Which
lists are open is also kept in `sessionStorage` (per path and `?day`), so a
reload keeps them. The service worker only handles GET navigations, so these
posts go straight to the network.

**Taps without signal** (built 2026-10-15, ready for the dry run). The
venue's wifi drops, so the day page's taps (the forms marked `data-tap`:
Started, Warm-up over, Finished, Undo, Next gymnast and Back, a gymnast's or
official's check-in, Still officiating/competing) are first kept on the
phone, in
`localStorage` (`static/js/taps.js`), with the phone's clock when tapped.
The page shows each at once as done but waiting ("Started at 10:02: waiting
to send"; a check-in's row instead says "Waiting to send" where who marked it
goes, so it doesn't grow, `markRow`), with the buttons as they'll be once
it's sent (`markFlight`: not
started, warming up, competing, finished): Started waiting offers Warm-up
over and Finished, Warm-up over or a Next gymnast waiting leaves Finished,
and Started shows who's up, which is on the page hidden for every
flight not yet started so the marshal can go on tapping **Next gymnast**;
the phone works out who's next from the flight's check-in rows (which carry
each gymnast's entry, running number, club, routine names and state),
everyone's 1st routine then everyone's 2nd (a synchro flight has one round:
the rows carry one routine name, which is how the phone knows), skipping the
scratched, as the server does. While any wait, "Waiting to send: 2 taps" shows at the top. They
are sent one at a time, oldest first: straight away, on the browser's
`online` event, when the page loads and every half minute; one phone's tabs
take turns (`navigator.locks`). Each goes as the form it came from, plus
`tapped` and `sent` (the phone's clock, in milliseconds). Without a signal
the rest wait, kept for ever; a 502, 503 or 504 (the app restarting behind
its proxy, as on every deploy) counts as no signal. A tap the server answers
is dropped, whatever the answer (done, done already, or refused, with the
notice saying why). One the server keeps failing on (another 500 or more)
stops the rest there, in order, and is tried again; a try counts at most once
every 30 seconds however often taps are sent, and it's given up after 10, so
only once it has failed for about five minutes. Then the notice names it
("Here for Katie Collins wasn't recorded: tap it again.": the gymnast's or
official's name, or the flight's) and its buttons (a check-in's whole row) go
back to how they were before the tap.
When none are left the page shows the server's state (the last answer's page,
or a fresh copy if the taps came from another day's page), with every notice.
Without storage on the phone, a tap is sent at once as before.

**The tap's time.** The server (`tapAt` in `web/taps.go`) takes the phone's
`sent` minus `tapped` from its own clock, so a phone clock that's wrong
doesn't matter, and records the tap at that time rather than when it arrived:
a flight's start or finish, a check-in's time, who's up. A tap with no
`tapped` (no JavaScript) is now, as before, and one sent as it's made is
within milliseconds of it. Refused, with a notice and nothing changed: a time
in the future (`sent` more than two minutes before `tapped`: the phone's clock
went back; a smaller step back counts as sent at once), one more
than 12 hours old, or one that can't be read. Taps before the competition's
day aren't refused, so the page can be tried out (lateness leaves out times on
another date anyway). The history says when a tap that waited a minute or
more was made: "Marked a flight started: BUCS L3 (Panel 1) (tapped at 09:50)".

**When taps clash.** Two phones can each keep a tap for the same thing:
- **Started**: the earliest wins. A Started earlier than the one recorded
  replaces it (if it's not after the finish); a later one changes nothing and
  says someone has already done it, as a second tap always has.
- **Warm-up over**: the earliest wins, as for Started; a later one says
  someone has already done it. One before the start or after the finish is
  refused ("Warm-up over for BUCS L3 wasn't recorded: it's earlier than the
  start (09:45)"), as is one for a flight not started.
- **Finished**: the earliest wins too, and one before the flight's start, or
  before its Warm-up over, is refused ("Finished for BUCS L3 wasn't recorded:
  it's earlier than the start (09:45)"); one for a flight not started is
  refused.
- **Undo**: as before, it takes back what it names if it's there.
- **Here, Scratched, Undo** (gymnasts) and **Here, Missing, Undo**
  (officials, per flight of the run): the latest tap wins. One older than the
  last mark changes nothing and says so ("they were marked again later, at
  10:00"). An Undo removes the mark and its time, so an older tap arriving
  after it still applies.
- **At the same moment**: the store checks all of the above but Undo again as
  it writes, so two phones sending at once can't leave the wrong tap standing.
- **Next gymnast and Back**: as before, by the entry and round the page
  showed, so a tap from a routine the flight has moved on from (sent twice,
  or after another phone moved it on) quietly changes nothing; a chain kept
  on one phone goes through in order. If the order changed meanwhile (someone
  scratched), the taps after that point change nothing and the page shows
  where the flight is.
- **Still officiating/competing**: once is enough; a repeat says so.

A replayed tap that no longer applies is never an error page: the server
redirects to the day with a notice, and the queue moves on.

**Correct the times** (built 2026-10-15). Under each flight, for when the
paper sheet was used or a tap was wrong, the organiser and the links that can
mark flights (everything, chair, timetable) can set when it started, its
warm-up was over and it finished, as clock times on its day (`POST
/day/times`; Warm-up over, between the other two, is optional: empty for
not known; Finished empty for not finished, all empty to clear, which also
clears who's up as Undo does). Refused with a notice: a finish before the
start, a Warm-up over before the start or after the finish, a finish or a
Warm-up over without a start, a time that isn't a clock time, and, once the
flight's day has come, a time later than now. The times replace those recorded (`who` becomes the link's
name), and the history says who: "Corrected a flight's times: BUCS L3 ·
flight 1 of 2 (Panel 1): started 09:10, warm-up over 09:22, finished 09:40"
(the warm-up only where given). Everything reads the
same `flight_times`, so lateness, the venue screen, the delay "what if" and
the lines on attendees' pages follow the times put right.

**Finding someone, and the layout** (2026-10-15). Under the day tabs, **Jump
to** links to each area, and **Find a name** (the shared list search) looks
through every check-in row, gymnasts' and officials': a flight's box and an
area's column hide while nothing in them matches, and a check-in or Panel
list with someone it finds opens, closing again when the search is cleared.
A tap that updates the page in place keeps the search and the lists it
opened (`dayPage` carries their `data-list-opened` mark onto the fresh copy
and runs the search again); lists opened only by the search aren't kept for
a reload, as lists opened by hand are. The page uses the screen's width with
at most three areas side by side (two on a tablet, one on a phone), so a name
and its Here and Scratched share a line on a laptop. Every button, dropdown,
day tab and link on the areas and warnings is at least 40px tall (Undo and
Notify on a check-in row are links with a 40px place to tap). The **Venue screen**
and **Desk messages** buttons at the top are named as in the menu (the
screen's opens on the day shown); the organiser is told to make a Venue
screen link under Settings, and a link that can't make links that the
organiser makes it.

**Who's up now** (roadmap item 7, built 2026-10-14): on a flight marked
started and not finished, the box shows who's on now in large type (name,
club for a club's gymnast, and the routine), with a big **Next gymnast** and a
small **Back**. Before the first tap it shows who's first up; the marshal taps
Next gymnast as each gymnast starts. The order is the published running
order's: everyone's 1st routine in order, then everyone's 2nd in the same
order, for trampoline and for tumbling and DMT passes; a synchro pair does
one routine, so a synchro flight has one round and ends after its last pair
(`competitions.Rounds` says how many rounds a discipline has; a position
kept over two rounds before this is read as the pair's one). The rules (the order,
who's skipped, what's next and what's before) are `competitions.UpOrder`
(`competitions/upnow.go`); where the marshal has got is a
`competitions.Routine`, the gymnast on (by entry) and which routine (round 1
or 2), not a place in the order, so adding someone to the flight or taking
someone out while it runs leaves the marshal on the same gymnast. It is
stored per flight (by its ID) in `up_now` (migrations 32 and 34,
`store/upnow.go`: `MoveUp`, `ClearUp`, `UpNow`), with who tapped and when.
The form posts the gymnast and routine it showed (`entry` and `round`, empty
before the first tap), and `MoveUp` moves only from there, read and written
in one transaction: the same tap sent twice, or a tap from a page out of
date, is `ErrUpMoved` and quietly changes nothing (the page comes back
showing where the flight is). Should the gymnast on be moved out of the
flight, the page shows nobody on, and Next gymnast goes to the first in
their round who competes.
Scratched gymnasts, and entries no longer in the competition, are skipped both
ways (`upOrderOf` in `web/screenup.go` says who competes); one scratched after
being reached is shown struck through until the next tap. The routine is named
from the level (`competitions.RoutineNames`): "Set" for an exercise whose options are all set routines and
"Voluntary" for one whose options are all requirements, when the two
exercises differ; otherwise "1st routine" and "2nd routine" (two voluntaries,
mixed options, or a level that can't be read), "1st pass" and "2nd pass" for
tumbling and DMT, and just "Routine" for a synchro pair. With the flight's last routine on, the
area page shows **Finished** (as big) where Next gymnast was, with Back
beside it, and the bottom Finished goes. Next gymnast at the last routine
(a tap kept on a phone) changes nothing and says "That was the last routine in … Tap Finished once it's
done."; the box also says it's the flight's last routine. It never finishes
the flight. Back at the first gymnast (or before the first tap), and either tap
on a flight that isn't running, are ignored with a notice. **Undo** that takes
back the start clears where the marshal had got (`ClearUp`), so starting again starts from
the first; undoing a finish keeps it. Taps post to `/day/up` (organiser,
"everything", chair and timetable links), update in place like the other day
buttons, and aren't put in the history (one per routine would bury the rest).

<a id="check-in-rows"></a>**A check-in row** (2026-12-22, a second tap on
Here once scratched the gymnast). Its two buttons never move or change size,
so a second tap lands on the same button: the number and name on the first
line; the club (or the official's role), the state's chip, who marked it (cut
short with …, and first to give way) and **Undo** on the second; **Here** and
**Scratched** (or **Missing**) beside them, at the row's top. The one that's
marked is filled with a tick ("✓ Here", `aria-pressed`) and is a plain button
that sends nothing; the other is faded but in its place, and one tap changes
straight to it. Undo does what Clear did. A row's height is the same in every
state: **Notify**, offered only to someone not marked here, sits on the second
line where Undo goes and opens across the row (a missing official's **What if
they leave** is the one thing that adds a line). Under 600px the second line
takes the row's width beneath the buttons, and under 360px the two buttons go
side by side below it. While a tap waits for a signal the row is drawn the same
way (`markRow` in `static/js/taps.js`), and the script keeps the tapped row
where it is on the screen whatever appears above it (the count of taps
waiting, a notice, a scratch warning).

**Check-in and scratches** (built 2026-10-09): under each flight on the day
page, a folded **Check-in · 8 of 10 here, 1 scratched** lists the flight's
gymnasts in running order (entries since withdrawn are left out), a row each
([how a row looks](#check-in-rows)) with **Here**, **Scratched** and, once
marked, **Undo**. They post to `/day/checkin` (`entry`, `status` = `here`,
`scratched` or empty to clear, `day`), which stores one row per entry in
`checkins` (status, when, who; no row means not marked yet). The entry has to
be in a flight of the published timetable; a tap that changes nothing is
ignored with a notice, and each real change is in the history ("Checked in:
Ann Ryan (BUCS L3)", "Scratched: …", "Cleared check-in: …"). Organiser,
"everything", chair-of-judges and timetable links can use it.

A scratched gymnast is struck through, with "(scratched)", on the printed
marshal, chair of judges and score sheets, and their event on My competition
starts its status with "Scratched". They are not taken out of the running
order or the rota: the sheets still show where they would have been. If a
scratched gymnast also holds a seat on a flight that day (matched by person
key, so a scratched entry counts for the person), the top of the day page
lists them under "Ann Ryan is scratched" with **But officiates:** and their
seats on that day's flights ("Panel 2 · BUCS L4 · Execution judge"), and, for
links that can use the timetable, **What if they leave** opens the
[leave](officials.md#what-if-an-official-has-to-leave) tool for them and that day.

**Scratch warnings: officiating, competing and clearing** (built 2026-10-09).
`scratchWarnings` (`checkinpages.go`) flags each person with any entry
scratched, for the day shown, with up to two lists under their name:
**officiating** (their seats on that day's flights, as above) and
**competing** (their *other* entries, not scratched, that are in a flight that
day: "Tumbling Novice · flight 1 of 2 · Track 1 · 14:00", the flight's name,
area and warm-up time). A person with neither list isn't shown. Each list has a
button, **Still officiating** and **Still competing**, that posts to
`/day/clear` (`person` key, `kind` = `officiating` or `competing`, `day`). The
person must be scratched in this competition and the timetable published, or
it's refused with a 400; it stores a row in `scratch_clears` (migration 27: one
per competition, person and kind, with who and when), so the warning goes for
the whole competition, not just that day, and the history says "Cleared Ann
Ryan's scratch warning (officiating)". Clearing what is already cleared is
ignored with a notice and not recorded. Organiser, "everything", chair and
timetable links can clear.

Two things clear both kinds without the desk doing anything. **Checking in any
other entry** of the person ("here") clears them, computed from the check-ins
rather than stored, so taking that check-in back (Undo) brings the warnings
back. And the person can say so themselves: on **My competition**, if one of
their entries is scratched and they have officiating seats or other entries
(any day) whose warning isn't cleared, a box says "You're scratched from
Tumbling Novice. If you're still here for your other events, tell the
organisers:" with an **I'm here for the rest** button. It posts to
`/clubs/member/{token}/competitions/{id}/here` or
`/competitions/entry/{token}/here` (their own secret links, so no admin gate),
clears both kinds for that person as themselves, and goes back to My
competition with "Thanks: the organisers can see you're here." It only works
once the timetable is published, and only for someone scratched. Self-clears
aren't in the history, but the person drops off the day page's list.

**Panel check-in** (built 2026-10-09). Beside each flight's gymnasts' check-in, a
folded **Panel · 4 of 6 here, 1 missing** lists the seats that have someone in
them (empty seats are left out), a [row](#check-in-rows) each: the official's
name, their role, their state (**Here** or **Missing**, with who marked it) and
**Here**, **Missing** and, once marked, **Undo**. They post to `/day/officials`
(`person` key, `flight` key, `status` = `here`, `missing` or empty to clear,
`day`), which stores one row per person and flight in `official_checkins`
(migration 28: status, who, when; no row means not marked). The person must
hold a seat on that flight of the published timetable, or it's a 400; a tap
that changes nothing is ignored with a notice. Organiser, "everything", chair
and timetable links can use it, and the history says "Checked in official: Mary
(BUCS L3, Panel 1)", "Marked an official missing: …" or "Cleared an official's
check-in: …".

**Runs.** One panel judges an event's whole run, so a check-in is for the run,
not the flight tapped: `runOf` (`panelcheckin.go`) takes the flights of the
same event on the same area and day that are back to back (the same grouping
the rota uses for a run's judges), and the status is stored for every flight of
the run where the person holds a seat (seats that change between flights, a
recorder say, are only marked where they hold them). Each flight's list reads
its own rows, so marking Mary here on flight 1 of 2 shows her here on flight 2
too, and Undo on either takes both back.

**Missing → what if.** A missing official has **What if they leave** (for links
that can use the timetable), which opens the [leave](officials.md#what-if-an-official-has-to-leave)
tool for them and that day, as for a scratched official. **Here** on any flight
also counts as "here somewhere" for the scratch warnings: a scratched person
who is checked in for their panel has turned up, so both of their warnings go,
computed rather than stored (so Undo brings them back). **Missing** doesn't
clear anything. On the printed chair of judges sheets (`sheet=judges`) the
panel line puts " ✓" after the name of each official who is checked in for that
flight; the other sheets don't.

**Notify** (built 2026-10-09; from 2026-10-15 only once the flight's warm-up
has begun, by its planned time or its start, `warmUpStarted`). Next to each official who isn't checked in or is
missing, and each gymnast who isn't checked in (not one already marked here or
scratched), a folded **Notify** has two tick boxes, **Them** (ticked) and **Their
club** (only for someone who belongs to a club: a club member, or an entry that
came from a club; organiser-added officials and individuals have none), an
optional extra line (up to 300 characters) and **Send**. It posts to
`/day/notify` (`person` key, `flight` key, `as` = `official` or `gymnast`,
`them`, `club`, `note`, `day`, and `once`, a one-off id made each time the form
is shown) and sends a [desk message](messages.md#messages-from-the-organisers-desk)
at once, as the link that tapped it. The text is built for them:
"Mary should be at Panel 1 now to officiate BUCS L3 · flight 1 of 2 (Execution
judge)." for an official, or "Ann should be at Panel 1 now to compete in BUCS
L3 · flight 1 of 2, warm-up 09:14." for a gymnast (a synchro pair is named
together and both are told), with the extra line after it. The person has to be
on that flight (a seat, or an entry in it) or it's a 400; with neither box
ticked, or **Their club** only for someone with no club, nothing is sent and the
notice says so. **Their club** reaches only the club's comp sec and coaches, not
its members: the message's `staff` (below) holds the club, where `clubs` would
reach everyone. The page comes back with "Sent to Ann and their club. Sending to 3
people: 3 by email, 0 by push." (sent in the background, like any desk
message) and the history says "Notified Ann (and their club): should
be at Panel 1" (or "Notified Ann's club: …" for the club alone). The same form
(the same `once`) sent again within 10 minutes is a repeat: nothing is sent or
recorded, and the page comes back without a notice. The ids sent are kept in
memory (`sentForms` in `web/panelcheckin.go`), so a restart forgets them; one
that wasn't sent (the store failed, or the message limit) is forgotten at once,
so trying again works. Organiser, "everything", chair and timetable links can
use it.

# The venue screen

Built 2026-10-09, reworked 2026-10-14 for a TV across a hall (roadmap item
7). `GET /competitions/admin/{token}/screen?day=N` (default: today's index
by `todayIndex`, else the first day; `area=` any number of times for a screen
showing only those areas) is a page for a screen at the venue, from the
published timetable (`screenpages.go`, `views/screen.templ`,
`static/js/screen.js`). With no published timetable it says so. It has no
navigation: the competition name (and the day's name when there are several)
and a clock at the top, then any announcements, then the areas.

**Layout.** Each area has its own colour, by its place in the setup, the
same on every day and every screen (eight colours, taken in turn). An area
with nothing on and nothing starting within 30 minutes (or nothing more
today) is a slim strip along the bottom in its colour: "Next: … · warm-up
14:00" or "Finished for the day". The rest are cards that share the screen:
one row of up to four, else two rows (seven busy areas, as at ISTO, are two
rows of four). If every area is quiet they all keep their cards. A screen
stood on its end (a portrait TV) has fewer across and more down: one, up to
three busy areas, else two; its lists of names are always one column. Text scales with the screen's width, and fewer
cards get bigger text.

**Within a card.** With nothing on now, the whole card is what's next. With a
flight on, Now gets a little more of the card than Next (about 1.25 to 1):
above it in one row, beside it in two. The script (`screen.js`) fits the
cards in this order, so no name is ever cut off unseen:

1. It shrinks every card's text alike until nothing in any card overflows with
   each name on one line, down to a size still readable across a hall.
2. A part still too full shows fewer names and counts the rest in "+N more";
   then it leaves out the flight's times, the club and routine under who's on,
   and last those up next. Side by side, if that would lose those up next or
   still not fit, Now goes above Next instead, when that loses less.
3. The names then grow, up to 2.5 times, as big as their room allows without
   wrapping onto another line (a synchro pair may take two) or cutting a club
   down to a stub: at five areas, whole-card lists of single names are nearly
   twice the size. Parts of a kind grow alike, Next beside Now never grows
   more than Now, and nothing grows into the room of something left out.
4. Where a list still has room, it shows more of the names in its "+N more",
   in running order, at the size already chosen; "+N more" counts what's still
   left, or goes. Nothing else changes size. A card is sure of 4 to 16 names
   (by how many areas are busy); the page sends up to 32 of a flight's
   (`screenMostNames`), those over hidden for this step. Without JavaScript,
   and on a phone, they stay hidden.

A name too long for its row wraps rather than being cut off, a synchro pair
between the two of them. On a phone the screen is a page to scroll, so
nothing is shared or grown.

Each card has:

- **Its band:** the area's name and, when `Lateness` measures one, "Running
  15 min late" (hours and minutes from an hour: "Running 1 h 5 min late"),
  "On time" or "5 min early". The lateness is information only: every time
  on the screen is the timetable's, so a late or mistaken Started tap never
  moves a warm-up time.
- **Now:** chosen by `nowOn`, a pure function of the schedule, the recorded
  times and a moment. In order: the flight on that area marked started and
  not finished (the latest started, if several); else a flight that hasn't
  been marked at all and whose time has come, labelled "not started yet".
  With nothing marked on the area that day, that's the flight whose time
  window contains now (the plan, exactly). Once the area's times are being
  marked, it's the earliest unmarked flight whose time has come, however
  late, so an area running late never goes blank while it has flights left.
  Else the name of a block covering now (a block with no areas is on all of
  them); else "—". Planned windows and blocks only count on the day shown;
  times marked count whatever date they were marked, as on On the day's
  pages, so a flight marked finished is never shown as next (a start tried
  out before the day shows until it's taken back with Undo or Correct the
  times). A flight marked started says where it is beside "Now": "Now ·
  Warming up" until Warm-up over is tapped, then "Now · Competing" (also
  once who's up has reached a gymnast without it). Under it, the flight's gymnasts
  in running order with their clubs (none for those entering on their own),
  scratched ones struck through.
- **On now** and **Up next**, only for a flight marked started and only
  once the marshal has tapped **Next gymnast** for it: who's on (name, club,
  routine) in large type and the next two to go, skipping the scratched and
  running on from the 1st routines into the 2nd (synchro has no 2nd) (`screenUp` in
  `web/screenup.go`, `views/screenup.templ`). They take the place of the
  flight's list of names. Before the first tap, or if the gymnast reached
  has since been scratched, the card shows the list instead: the screen
  doesn't guess.
- **Next:** the following flight that hasn't been started or finished, with
  its warm-up time from the timetable and its gymnasts and clubs; with
  nothing on, the first that starts after now, or the first unmarked one once
  the day's times are being marked (a tap on any area). "Finished for the day"
  when there's nothing more: a flight not started stays to come on a day being
  marked, however late, and only a day with no taps at all goes by the plan.

**Running numbers.** Every gymnast has a running number: their place in the
published flight (`No` on the views), shown before their name on the venue
screen, in On now and Up next, in the On the day check-in and the marshal's
box, on the member's published timetable and on the printed marshal and score
sheets. It's their place in the flight as published, so it never changes when
someone ahead of them is scratched or withdrawn: "5" means the same gymnast on
every page.

**Keeping it current.** The script fetches the page every 30 seconds and
swaps in the new content. If a fetch fails (the venue's wifi drops), the last
good screen stays up, and after 75 seconds a black line says "Not updated
since 10:42: check the screen's connection". The clock ticks every second
from the server's time, in Irish time, whatever the TV's own clock says. A
new version of the app reloads the page once. Without JavaScript, the page
reloads itself every 30 seconds.

**Announcements.** On the Desk messages page, **On the venue screen** puts
a line across the top of every venue screen ("Lunch extended by 15 minutes",
up to 160 characters) for 15 or 30 minutes, an hour, or until someone takes
it down. Phones aren't told. The page lists what's up, by whom and until
when, each with **Take down**. They show even before the timetable is
published, latest first, one at a time: with several, each shows for 8
seconds in turn, counted ("2 of 3"), so they never push the areas down
(`static/js/screen.js`). The history records each one put up and taken
down. The links that can send desk messages can do this too, and a [message
to everyone](messages.md#a-message-to-everyone) can put itself up. A competition
keeps its latest 50 announcements, shown or not (`store.MaxScreenNotices`;
`store/screennotices.go`, `web/screennotices.go`).

A new kind of link, **venue screen** (`store.LinkScreen`), can `GET` this
route and nothing else. Organiser, "everything", chair and timetable links
can open it too, and their On the day page has a **Venue screen** link at the
top. The organiser makes the link on the Settings page.

# Offline

Venue wifi is often poor, so a person's own pages still open, as last seen,
when the connection drops. Every competition page registers the service
worker (`/sw.js`), which keeps a copy of each page opened on that phone: the
competition pages under `/clubs/`, `/competitions/` (admin pages included) and
`/notify/`, and the app's static files. Pages are **network first**: the live
page when the server starts answering within about four seconds (from
then the page comes through however slowly, as it would without the worker),
else the copy last opened, else a short page saying this one hasn't been
opened on this phone before. A page with no copy to fall back to gets about
15 seconds before that short page, which has a **Try again** button that
reloads. A page is kept only once all of it has
arrived, so a page cut off partway leaves the older copy. Static files are kept as first fetched (their addresses change
with each version), and keeping a file's new version drops its older ones. A
page kept before an update still asks for the older version, so when the
network fails the newest kept copy of that file is used instead: an older page
opened offline gets the newer styles and scripts rather than none. Only successful pages are kept, never what a form
posted, and at most 60 pages per phone, the oldest dropped first.
A copy is dropped after 30 days (by the date the server sent it), and when
the server answers 404 or 410 for its page (a link replaced or deleted), so
a phone doesn't keep an admin or helper page for good. The
calculator's own pages and the rest of the site are left to the network.

Only pages are kept (responses with a `text/html` content type), not files
under the same addresses such as a coach's certificate (photo or PDF), a CSV
or a calendar: those are sent `no-store` and are never kept, and fetching one
drops any older copy of its address. Updating the worker also drops any such
file kept before this change (`trimPages` runs on activate), so certificates
go from phones as they pick up the new worker. A copy rebuilt from a kept body
loses its `Content-Encoding` and `Content-Length` headers, as the body is
already decoded; the offline note is added only to a page, and any other kept
copy is served as it is. The test is `testdata/swtest.mjs`.

While the phone is offline, a banner at the top of each page says "You're
offline: this is the page as it was when last opened", with the day and time
the server made it (Irish time, e.g. "Saturday 14:05"). It goes when the
connection comes back; a page that is still the kept copy then needs a
reload. A page that has just come from the server never shows it, whatever
the phone says: Safari can go on saying it's offline after a change of network
(2026-12-22). When the copy is shown because the server was slow, not because the
phone is offline, the banner says "This is taking a while to load, so here's
the page as it was at Saturday 14:05. If you just sent something, it may still
be on its way: Try again to see."; Try again reloads the page.

Taps on the On the day page made without a connection are kept on the phone
too, and sent when it's back, at the time they were tapped: see [taps without
signal](#on-the-day-flights-started-and-finished).

The copies stay on the phone, in its browser's cache for this site; nothing
secret leaves it. The server still marks these pages `no-store`, which keeps
the browser's ordinary cache from holding them; the service worker's cache
ignores that on purpose. Clearing the browser's data for the site (in its
settings) clears them.
