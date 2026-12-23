---
type: Feature
title: The timetable
description: "Making and publishing the timetable: setup, flights and their times, the organiser's own rules, moving things by hand, what a delay does, and the simulation."
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [The timetable](#the-timetable)
- [Flight times](#flight-times)
- [What if there's a delay](#what-if-theres-a-delay)
- [Simulation](#simulation)

# The timetable

**Timetable**, in the menu, plans the competition over the venue's days
(roadmap: competitions 3).

- **Days:** each with a name, start and strict end time, and the areas in use
  that day. A new competition starts with one day, 09:00–18:00.
- **Areas:** named panels, tracks and DMT beds, each for one discipline;
  synchro runs on trampoline areas too. A new competition starts with one area
  per discipline it offers ("Panel 1", "Track 1", "DMT 1").
- **Timings**, per discipline: warm-up per competitor (none to begin with),
  least warm-up (none), competing per competitor (5 for trampoline, 2.5 per
  synchro pair, 2 for tumbling and DMT), the changeover (10) and the largest
  flight, and **an event's own times** where an event differs (see
  [Flight times](#flight-times)). **Rest** between a person's flights (20 minutes), from the
  end of one to the start of the next one's warm-up, is a preference, or a
  must. Both rounds of an event are in one flight, so rest is only between
  events. **Men and women**: which levels ranked separately
  also fly separately.
- **Blocked time:** lunch, awards or an ad hoc event, on a day, at a fixed time
  or anywhere in a window, on chosen areas or all of them. Blocked time can
  need officials (a chair, judges, a recorder, a marshal): the rota staffs it
  from anyone who judges or helps. **Events can run across breaks** lets an
  event pause for blocked time on its area and finish afterwards; otherwise
  each event is all before a break or all after it (the default).
- **Rules,** each a **must** or a **prefer**: an event on an area, on a day,
  before another event, or apart from another (not at the same time).
- **Plan** splits each event into even flights, draws running orders (clubs
  spread where easy) and places each event's flights as one **run**, back to
  back on one area and day, so one panel can judge them all
  ([ADR 0006](../../../docs/adr/0006-one-panel-per-event.md)): never a person
  in two places, every flight inside its day's hours and around the blocks,
  keeping the musts; then as many preferences as it can (rest, the
  organiser's prefers). Flights are numbered in the order they run. It tries
  many orders and keeps the best: events a must ties to a day or area
  first, then the longest; what didn't fit goes first next time; and a
  break with a window (lunch between 12:00 and 14:00) at different times in
  it.
  Where a person's next flight that day starts less than twice the rest after
  their last, they go early in the first flight's running order and late in
  the second's (also when a flight is redrawn).
  A person is a member (by their member link) or, for individuals entering
  several disciplines, the person they entered as (ADR 0010); a confirmed
  synchro partner is the same person as their own entries. Records joined
  as one person ([one link, several roles](links.md#one-link-several-roles))
  are one person here too: a member who also enters on their own gets rest
  and clash warnings against themselves, and isn't put on a panel while
  they compete under another of their keys (coaching isn't checked). The
  keys saved in seats and rules stay as they were; only the
  working out sees them as one (`samePeople` in `web/personkeys.go`).
- **The report:** for each day, when its flights end, when it finishes
  (blocked time such as awards included) against its end, and the time free
  after the last flight that isn't blocked off for the whole venue (room for
  more flights; the simulation shows it too),
  what didn't fit (flights and blocks), anyone resting less than asked, and
  rules broken, and names that look like one person entered twice (the same
  letters ignoring accents and punctuation, or one letter apart in a long
  name). When something doesn't fit, it tries changes one at a time (another
  area, half a minute less competing per competitor, shorter changeovers,
  bigger flights, rest only preferred, events running across breaks, or an
  event capped at the most entries that fit, a flight's worth fewer at a
  time) and says which would fit everything. Where an event's run (all its
  men's, or all its women's, flights, which one panel judges on one day)
  is longer than any day's hours, no panel or quicker turn can place it:
  the report says so ("Novice takes 10h 50m in one run: the longest day is
  9h 00m") and also tries **men and women in separate flights for the
  event** (where they fly together) and **a longer day** (the longest, to as
  long as the run needs, to 23:59 at most). Two blocks of blocked time with
  the same name on one day are refused when the setup is checked, as a
  placed block is found again by its name and day.
- **Adjusting:** **Move event** moves all of a flight's event to another day
  or area, after what's there (clear of breaks unless events can run across
  them); **Earlier** swaps a flight with the one before it in its event;
  redraw a flight's order, move a gymnast to another flight or take them
  out, and place entries made since planning. On a flight's card these are
  buttons at least 40px tall, all inside the card however long the flights'
  names are: **Move a gymnast**, one a flight, opening who
  (the flight's gymnasts by running number) and where to (the other flights
  of its discipline, filled in by `static/js/fill.js` when it opens; the
  server refuses a flight of another discipline; left on "Choose a gymnast"
  or "Choose a flight", nothing changes), and **Move or redraw** opening **Redraw order**, **Earlier**, and a dropdown
  labelled **Move to** ("Move the event to", the days' areas its discipline
  runs on, filled in the same way) with **Move** or **Move
  event**. At the top of the timetable, a line of links to each day (or,
  for one day, its areas), with each day's own areas linked under its
  heading, since days can use different areas, and **Find a name**, which searches the
  running orders, the gymnasts not in a flight and the seated officials,
  hiding days, areas, flights and blocked time with nobody it finds and
  opening the Panel lists with someone. Each day has a button above the
  days (`dayPick`, the owner's choice 2026-10-19). On a phone they're tabs,
  one day shown at a time; on a wider screen each shows or hides its day,
  the days shown side by side, the row scrolling sideways when they don't
  fit (with room after the last, so it scrolls to the left edge as the
  others do; no snapping, which made small scrolls jump back), and the
  choice is kept in the browser. Where there's more to scroll the row
  fades out at that edge (a mask, `--fade-left`/`--fade-right`), in the
  page's side margin so it never covers what's in view, the fade stepping
  aside while it's scrolled and easing back once stopped; **‹** and **›** beside the day
  buttons move it an area at a time, for a mouse without sideways
  scrolling. The page opens on today's (on
  the competition's days, `todayIndex`) or the first; the others' flights
  wait in a template until shown, searched or gone to (the `#area` a change
  comes back to: `competitions.js`, `reveal`). A day's heading doesn't fold.
  A flight's **Move a gymnast** fills its gymnasts from the running order, and
  **Move to** its days and areas from one list (`place-options`), rather than
  each flight repeating them. Changing the setup marks the
  plan out of date until **Plan** again, except the timings, which time the
  flights again where they are ([Flight times](#flight-times));
  moves are rechecked and listed as
  problems: clashes, and an event whose flights aren't back to back on one
  area, or run either side of a break that isn't allowed (timetables
  planned before ADR 0006 show these until planned again).
- **Saying what a change breaks** (roadmap 9): moving an event, moving a
  gymnast, or giving someone a seat is first tried on a copy of the draft
  (`Schedule.Copy`, `askFirst` in `web/changecheck.go`). What it would newly
  break (`Schedule.Breaks` with the rota's `RotaBreaks`, before and after:
  `NewBreaks`, put in words by `BreakLines`) is shown on **Before you
  change it**, with up to three
  changes that break nothing new, each a button: another day and area for
  the event (each tried with `MoveFlight`), another flight of the same
  event and category for the gymnast, or someone free for the seat
  (`Schedule.FreeForSeat`, the same rules as filling a leaving official's
  seat). **Make the change anyway** posts the change again with `anyway=1`.
  A change that breaks nothing new is made at once; redrawing and Earlier
  aren't asked about. Moving a gymnast in or out of a flight with times of
  its own keeps them, and the notice says so.
- **Sheets:** marshal sheets (running orders to tick off) and chair of judges
  sheets (each gymnast's exercises and problems), one area to a page. On a
  phone a sheet's table (and the rota's) scrolls sideways in its own box,
  and the toolbar wraps, so the page doesn't and **Print / Save as PDF**
  stays on screen; printed, nothing changes.
- **Which timetable is printed** (2026-10-19, from the full audit): once
  published, every sheet, the panel timeline and `timeline.csv` are of
  `c.Published`, as On the day, the venue screen and people's pages are, so
  the paper matches the phones. With changes not published, a link that can
  change the timetable gets **Use the draft instead** (`draft=1`), which
  marks every page **Draft · not published** (the section, each flight's
  heading, the score sheet's repeating table head, the rota's head; the
  CSV's first line and file name) and links back with **Use what's
  published**. Before publishing it's the draft, marked, for anyone who can
  print; after, a chair of judges' link only gets what's published
  (`printedTimetable` in `web/timetableprint.go`). Delay, leave and the rota
  still work on the draft, as they write to it.
- **Panel timeline:** a page of the Timetable menu once it's planned
  (`/timetable/timeline`, `?officials=1` with officials), to look at as much
  as to print, not in the Print menu; a chair of judges' link prints it from
  the entries page as before. Time runs down at an even scale (a grid row a
  minute), so every area and day lines up by time. Two views:
  - **Panel timeline:** every day side by side, a column per area, each
    flight (warm-up to finish, how many gymnasts) and blocked time. Prints
    on A3 landscape, two pages for the demo's weekend.
  - **Timeline with officials:** a sheet for each day's area, with a column
    for the flight and one for each seat on its panel (Chair, D1, D2, HD1,
    E1…, Rec, Mar: as many of each as any of its flights has), a name to a
    cell ("—" for a seat no one could take). Each sheet runs over its own
    day's hours and prints a page each.

  Flights moved manually onto each other are outlined in red. Both download
  as CSV (`timeline.csv`): a row per flight or block on each area, in time
  order, with each role's officials and their clubs. A CSV starts with the
  mark that tells Excel it's UTF-8 (`newCSV`), so accented names read right.
- **Publish** shows clubs (each member's row), members and gymnasts entering
  on their own their flight, area, day, warm-up time and when competing
  starts. The competition
  keeps two timetables (roadmap 2026-10-07): the organiser's **draft**
  (`timetable`), which every change goes into (planning, moves, seats, a
  kept "what if"), and the **published** copy (`published_timetable`),
  which every attendee page reads (placements, duties, "My competition",
  personal and club timetables). With changes not published, the page says
  so, and **What's changed since you published** lists them by kind
  (`Schedule.ChangesFrom`, 2026-10-22): **Flights** added, moved, finishing
  later or taken out, and running orders redrawn; **Gymnasts** moved to
  another flight, added or taken out; **Panels**, a seat given to someone
  else (once for its event); **Breaks** moved, added or taken out; and
  **Setup** changed. It's open while there are 10 or fewer, folded once
  there are more, and each kind folds on its own. **Publish changes** copies the draft over, **Discard changes** copies
  the published one back, **Unpublish** takes it down. Discarding and
  unpublishing ask first, on **Before you change it**, never in a browser
  pop-up ([asking first](../../architecture/ui.md#asking-first)). So does
  publishing one that has someone in two places at once (competing or
  officiating), naming them, unless it's published that way already
  (`newTwoPlaces`). Timetables published
  before this became their own published copy (migration 14).
- **Changes at once** (built 2026-10-15): every change to the draft (setup,
  plan, a move, a redraw, a seat, a rota rule, a kept "what if", an accepted
  late change) reads, changes and saves it in one transaction
  (`store.UpdateTimetable`), so the organiser, a timetable helper and an
  accepted late change build on each other rather than one quietly undoing
  another. The timetable page's forms, and the delay and leave pages'
  **Keep** buttons, also post the draft's version (`version`:
  `Schedule.Version`, a hash of the draft as the page showed it). Forms name
  flights, gymnasts' flights, seats, days, areas, blocks and rules by their
  place in the draft, so one from a page opened before someone else changed
  the draft is refused with "The timetable changed since you opened this
  page; nothing was changed.", as is **Publish changes** (it would publish
  what nobody has looked at). A form without a version (not from these
  pages) isn't checked.
- **Flight IDs** (built 2026-10-15): each flight has an ID of its own
  (`ScheduledFlight.ID`, saved as `id`), given when it's planned (from the
  plan's seed) and kept by every change: moving its event, Earlier,
  redrawing, renumbering, a delay merging another into it. A flight made any
  other way gets a new one when the draft is saved (`Schedule.Identify`).
  What happens to a flight on the day is kept by its ID
  (`competitions.FlightKey`), so it follows the flight when the organiser
  moves or renumbers it and publishes again.
- **Re-planning keeps what's marked on the day** (built 2026-10-19, audit
  finding 6). A gymnast's check-in or scratch is kept by their entry, so it
  stays with them wherever their flight goes. Planning again makes new
  flights, but each takes the ID of the flight it was (`Schedule.KeepIDs`,
  against the published flights, then the draft's): first one of its event
  with the same gymnasts (in any order, on any day or area), so a flight
  that ran keeps its times and who's up; failing that, one of its event with
  the same number that nothing has happened to yet, so its panel's
  check-ins follow the seat where the person still has it. A new flight
  never takes an old flight's ID. Once the day has begun (something marked
  for a published flight: started or finished, who's up, a panel check-in,
  a gymnast checked in or scratched), the timetable isn't planned again
  (the owner, 2026-10-19: what's run has run, and a fresh plan starts from
  the first morning): Setup shows a note in place of **Plan again**, and a
  plan posted anyway is refused, nothing changed. Before then, **Plan again**
  asks once, on **Before you change it** (what was changed by hand is lost),
  with no browser pop-up first. Planning again keeps flights' own times
  where the flight is still there (`competitions.Replan`: each fresh flight
  takes its old flight's ID, by `KeepIDs`' rule, and own times before it's
  placed, so it's placed at that length, or left out where there's no
  room), and the ask names any it would drop (planned on a copy first); so
  does the notice after, and it says when some of it doesn't fit. Changes by hand (moves,
  seats, redraws) and the "what ifs" still work. **Publish changes** says
  first what a new draft would no longer show (`dayMarks.lost`): flights started or finished
  that aren't in it (their times and who's up are dropped, by name), panel
  check-ins for seats no longer in it (the flight's gone, or the person's no
  longer on it), gymnasts checked in or scratched who aren't in it, and
  those moved by hand to another flight, with **Publish anyway**. A gymnast
  moved to another flight has their check-in cleared when it's published
  (`movedFlight`; the owner, 2026-10-19): they check in again at the new
  flight. Moving or redrawing a whole flight keeps its gymnasts in it, so
  theirs stay. The dropped rows stay in the database, unseen. Moves,
  redraws, seats and a kept "what if" keep IDs, so they drop only what the
  change itself takes away. A page that only asks isn't recorded in History.

# Flight times

Built 2026-11-11. A flight is its **changeover** (clearing the area), then
its **warm-up**, then its **competing**, each rounded up to a whole minute
(ADR 0005 Decision 13, as amended).

- **Setup's timings** are a row for each discipline: **Warm-up per
  competitor**, **Least warm-up**, **Competing per competitor**,
  **Changeover** and **Largest flight**. Warm-up is the flight's gymnasts
  times the warm-up per competitor, never less than the least; competing is
  its gymnasts times the competing per competitor (all their turns). Under
  a discipline, **Add an event's own times** gives one of its events a row of
  its own (warm-up per competitor, least warm-up, competing per competitor,
  starting from the discipline's); its changeover and largest flight stay
  the discipline's, shown but changed on the discipline's row. **Remove**
  puts the event back on the discipline's. What counts is a flight's own
  times, then its event's, then its discipline's. Timetables made before
  keep their times: what was "minutes between flights" is the changeover,
  with no warm-up figures until the organiser sets them. Enter in a figure
  saves the form. On a phone the table is cards, an event's under its
  discipline's.
- **Three times for a flight,** in one wording everywhere: "Warm-up 09:50 ·
  competing 10:02 · finishes about 10:50". The timetable's flight boxes, the
  marshal's and chair of judges sheets, the score sheets ("warm-up 09:50 ·
  competing 10:02"), My competition and the organiser's page of a person
  (the event card, and each flight of the timetable on it), a gymnast's
  placement on their entry and the club's members list, On the day
  ("Planned: warm-up …"), the venue screen (what's on now in full; next as
  "Next · warm-up 10:45 · competing 10:57", left out of the quiet areas'
  strips), the officials' duties and rota sheet ("Friday 09:30–12:30 ·
  competing from 09:40 · …", the first flight's), the panel timeline (in a
  cell's hover text; the cell itself has no room) and its CSV (a **Competing
  from** column), the calendar (the event still starts at the warm-up, and
  its description says "Competing from 10:02"), and the message to a gymnast
  who isn't at their area. A flight saved before competing had a time of its
  own starts competing after its changeover (`CompetingStarts`), so every
  timetable shows a competing time. A gymnast's turns ("Routines at about …")
  are worked out from when competing starts and the flight's competing time,
  shared over the discipline's rounds (`competitions.Rounds`): two times, but
  a synchro pair does one routine and sees "Routine at about …".
- **Change the times,** in a flight's box on the timetable beside Move or
  redraw: **Warm-up** and **Competing** in minutes all told, each with "the
  averages give N" beside it, **Save times**, and **Back to the averages**
  once it has its own. A figure left as the averages give it stays on them.
  A flight with its own times says "its own times" in its box; Setup's view
  doesn't change. Its own times stay with it (by its ID) when it's moved,
  redrawn, published or planned again.
- **After planning, a change is tried on the draft as it stands**, for one
  flight's times and for Setup's timings alike (`tryTimes` in
  `web/owntimes.go`; `SetFlightTimes`, `SetTimes`). Later flights on the area
  move back only as far as they must, in order and around blocked time; none
  comes earlier. If nothing new breaks it's saved, saying what moved
  ("Times saved. 3 flights on Panel 2 start 5 minutes later.", or "Nothing
  else moved."), and the timetable isn't marked out of date. A new
  **Largest flight**, or men's and women's flights changed, needs the
  flights made again: the setup is saved and the timetable marked out of
  date, as other setup changes are. Before planning, the timings are saved
  as any setup change.
- **When it doesn't fit,** **Before you change it** says what it would newly
  break (as for a manual change, people in two places first), then **Plan
  again with these times** (what planning again does, in Plan again's
  words, and the flights whose own times it would drop), **Make the change
  anyway** (what it breaks then shows with the timetable's problems) or
  **Leave it**. Planning again with them saves the new figures (for one
  flight, its own times) and plans as Plan again does (`replan`: keeping IDs
  and what's marked on the day, then own times, then the officials).
- **Once the day has begun** there's no planning again: the ask offers only
  Make the change anyway and Leave it, saying why. A flight that has started
  or finished doesn't offer Change the times ("Correct the times is on On
  the day" in its place; posted all the same, it's refused), and Setup's
  timings leave started and finished flights as they are.
- **Drafts and notifications as now:** all of it changes the draft only.
  Publishing tells people whose warm-up or competing time moved, giving
  both ("now warm-up Saturday 10:20, competing 10:32, Panel 2 (was …)"). A
  notification baseline kept before competing times were told doesn't count
  as a change. A published timetable from before, whose draft gained
  competing times by being timed again, isn't "changed" for that alone
  (`sameTimetable`).
- Forms post the draft's version and are refused when stale; refusals and
  asks aren't recorded in History. The timetable helper's link may change
  the times; the other helper links may not.
- **The demo** gives DMT half a minute's warm-up a competitor, at least 5,
  with a 5-minute changeover, gives the first tumbling event its own times,
  and gives the timetable's first flight times of its own.
- **Warm-up over** (the second part, built 2026-11-11): one more tap for the
  marshal, between Started and Finished, when warm-up ends and competing
  begins, so the day measures the two apart. A running flight says Warming
  up or Competing on On the day, the venue screen, My competition and the
  organiser's page of a person; Correct the times takes the third time;
  lateness also says when competing began against the plan; and **Real times
  today** on the day's overview sets each discipline's real minutes a
  competitor beside Setup's figures. It can be skipped and is kept without
  signal like the other taps: see [On the
  day](the-day.md#on-the-day-flights-started-and-finished). The sandbox's morning taps
  it on most flights, and skips it on a few (and all morning on Track 1).

# What if there's a delay

**What if there's a delay?**, linked from a planned timetable, takes a day,
the areas held up (none for all), from when and for how long, and shows what
follows without saving anything (`Schedule.Delayed`), unless the organiser
taps **Keep this in the draft timetable** (below what follows), which makes it the draft, to
publish. A flight under way runs
that much later; the area's later flights shift back only as far as they must
(slack takes some of it), going round blocked time (a flight that wouldn't
finish before lunch waits for it to end, and says so). A shifted flight that
would run past the end of the day, or need someone (a gymnast or official) in
two places, moves to the earliest free slot on another area of its
discipline, no earlier than its published time and clear of the delay, and
only where the organiser's must rules let it (an event kept to its area, or
apart from another). An
event's flights stay together (ADR 0006): unless events can run across
breaks, the rest of an event's run waits for a break as one, and a flight
moves to another area with all of its event's flights still to come. No
flight comes earlier than it was: one already after a break stays where it
is when the flight before it works through the break. Flights
that have already run, or are under way when the delay starts, never move. A
time past midnight says so ("02:15 the next day", `ClockOver`), and a delay that
would have a flight finish after midnight can't be kept, as a flight has to
finish on its own day: the page says how many would, in place of the button
(`DelayReport.Keepable`, 2026-12-23). The
page shows each day's flights end and free time before and after, what no
longer fits, who's needed in two places, short rest before and after, and
each flight that changes (was, now, why). Above those, **This would break**
lists what the delay breaks that holds in the timetable now
(`Schedule.WhatIfBreaks` before and after, `NewBreaks`; the first six
shown, the rest folded), besides what the page shows already (past the end,
in two places): an official on a flight during blocked time they're on duty
for, the organiser's rules about events and about people, and, where rest is
a must, too little rest between someone's turns. Coaches aren't checked
(2026-10-19). `BreakLines` orders every "This would break" list (here, a
leave and **Before you change it**) by how serious: people in two places at
once first, then must rules, rest, past the end and runs apart, then
preferences; one person's lines of one kind fold into the first, with "and
3 more times".

The organiser can **ease** it on the held-up areas, from the delay: breaks
(lunch and other blocked time) wait (the default), **move later** keeping
their length, **start late** by up to some minutes, or are **worked
through**, each on that area alone (the rest of the venue keeps its break);
**shorter changeovers** (the changeover only); **quicker turns** (a
percentage less competing time per competitor; warm-up stays as it is);
**bigger flights** (an event's flights next to each other merge
up to a size, saving a changeover); and **running past the end** of the day by
up to some minutes. The page says what the easing is and what the delay
alone would have done.

# Simulation

**Simulate**, linked from the timetable, tries numbers against the venue
setup before entries arrive, or alongside them (ADR 0005 Decision 11). The
form starts from the competition as it stands (or from a scenario, to
change it). The scenarios come first, under a plain heading with a count;
once there are any, the form opens from **New scenario** (open to change
one):

- **Entries per event** (a synchro entry is a pair) and **gymnasts in all**:
  fewer gymnasts than the entries' places means some enter several
  disciplines. Stand-ins fill the biggest discipline first, then the rest go
  to gymnasts already entered, in turn, never twice in one discipline.
- **Clubs** the gymnasts and judges come from, round in turn.
- **Officials:** people who can judge each discipline (any level) and how
  many of them can chair; **how many people** those judges are (someone
  judging trampoline and synchro counts once); how many of the judges also
  **compete** (spread across the gymnasts, those who don't chair first); and
  **recorders and marshals**.
- **Judges each club must bring**, per discipline: so many judges (so many
  of them able to chair) for every so many of the club's competitors in it,
  rounding up (9 at 1 per 8 is 2), a synchro pair counting as two. With any,
  the clubs' judges come from it and the judges above are only the
  organiser's own, with no club. Each discipline's quota is filled by its
  own judges, so a club brings their sum (4 trampoline and 2 tumbling judges
  is 6 people). A percent of the clubs' judges, spread through them all, can
  also judge every other discipline as well as filling their own quota (but
  chair only in their own). A competing judge
  is a gymnast of their own club where it has one.

Stand-ins are planned with the real setup, panels and rota (`PlanStaffed`,
then `Rota`), as the real timetable is, and the result kept with the
scenario: entries and gymnasts, each day's last flight and finish, what
doesn't fit (by event) with a change that would fit it, the judges clubs
brought, seats no one could take, and gymnasts with less rest than wanted. Scenarios sit side by side;
one planned with an earlier setup, panels or events says so until **Run
again**. The last 8 are kept, apart from the timetable (migration 9), so
planning never touches them. Coaches aren't simulated, and stand-in judges
judge any level, so a real day can be tighter.
