---
type: Feature
title: Officials and the rota
description: Who offers to judge or help, their qualifications and levels, and the rota that gives every panel seat to someone who can be there.
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [Officials](#officials)
- [Officials rota](#officials-rota)
- [What if an official has to leave](#what-if-an-official-has-to-leave)

# Officials

**Officials** (under Timetable in the menu) lists everyone who can judge or help, and what
each discipline's panel needs. The People list can be searched by name and
filtered by club, what they can do (judge, chair, recorder, marshal), the
discipline and level they can judge (a level shows everyone who judges it or
a harder one), and qualified or not. The search and filters stay while the tab
is open, so ticking someone qualified keeps the list as it was, back at their row with a notice saying so
([lists of people](../../architecture/rendering.md#lists-of-people-search-and-filters)).

- **Offers** ([ADR 0017](../../../docs/adr/0017-judge-levels-by-role.md)). On
  their page, a member says what they can do at each competition: judge a
  discipline, and help as a recorder or marshal. Judging a discipline takes
  its HD and synchronisation seats at any level; execution, difficulty and
  chair are each **no**, **any level** or **up to** a level, so someone can
  judge difficulty at a level they don't judge execution at (a new offer
  starts as execution and difficulty at any level, not chairing). Offers
  from before (one level and "can chair") read as HD only; tumbling and DMT
  have no HD, so there they read "Judge Tumbling (no role chosen yet)" and
  give no seat: not Judge under Can do, not under Can judge, not counted in
  the panel's cover, until the judge picks a role. Synchro has no
  row of its own: trampoline's judges judge it ("Trampoline and synchro"),
  each synchro event by the hardest trampoline level it pairs, so chairing
  up to ISTO Advanced is chairing ISTO Intervanced/Advanced's synchro, and
  synchronisation, like HD, at any level (`Offer.For`). A role offered "up
  to" a level the competition no longer has (renamed, or taken away) is
  taken at no level, and the offer shows **Says up to T2, which isn't a
  level any more: ask them, or set it** on the organiser's Officials page,
  on the judge's own page, and as the reason in the seat dropdown's ask; a
  seat they hold is reported like any seat someone can't take. Offers aren't
  rewritten by themselves when a tumbling or DMT level is renamed (or an
  own trampoline level replaced by a copy of another name), but the
  organiser is asked **after saving** the events: "You renamed T2 to Tier 2.
  7 judges said they can judge up to T2. Carry them over to Tier 2, or leave
  them for each judge to set again?" (several renames at once, a tick each,
  none ticked). A rename is a line changed in place: as many levels taken
  away as put in between two that stayed (`competitions.RenamedLevels`); a
  level only removed, added or moved isn't one. Carrying rewrites "up to
  T2" for every role in every offer of that competition, in one transaction:
  members' own offers (so a club's next send keeps the name), the held
  copies, individuals' and added people's, and writes "Carried 7 judges'
  levels from T2 to Tier 2" in the history. Renames left are kept (up to 20,
  in `OfficialSettings.Renamed`, with the old name; a second rename chains)
  and the Officials page offers the same ask while some offer still names the
  old level; only the organiser's and everything links can carry. The
  organiser's
  **note to those offering**, if any, is above the form. The comp sec can correct it, or add one for a
  member who hasn't, and it goes to the competition with every send. An
  offer counts as something to send like an entry: one the organiser doesn't
  hold yet is **Not sent**, one that differs from what the organiser holds
  (or that was withdrawn since) is **Changed since sent**, else **Sent**
  (`offersUnsent`, comparing the offer with the organiser's copy in
  `officials`: `ClubHeldOffers`). The club page's "2 offers to send", the
  button's count, "All sent", the Judging and helping tab's chips and the
  member's own page (the same words, under their offer) all go by it, and the
  notice says what went: "Sent 1 entry and 2 offers to judge or help".
  Judging qualifications and certificates aren't copied with the offer: the
  organiser reads them from the member's, so they don't count as a change. An
  individual offers on their entry, one offer for the competition: made on
  any of their entries there (for the same gymnast), it's the same on each
  (`store.sameGymnast`), and withdrawing one entry moves it to another.
  When their last entry is withdrawn, or the organiser removes all their
  entries, the offer goes (a removed entry's comes back if it's put back;
  one held for changes keeps it). A club member's offer is the club's, sent
  apart from their entries, so removing their entry doesn't touch it.
- **Judging qualifications** ([ADR 0014](../../../docs/adr/0014-judges-qualifications.md)):
  beside the offer, **Your judging qualifications** lists a judge's, each
  with its certificate, with **Add a judging qualification** (one from the
  built-in list, `competitions.JudgeQualifications`, and a photo or PDF,
  as a coach's) and Remove. A member's are kept with them at the club
  (`judge_qualifications.member_id`; the comp sec can add them too, on the
  member's offer), an individual's with their entry. On **Officials** each
  official shows theirs, the certificates opening for the organiser and the
  timetable link; where only those marked qualified judge, someone offering
  to judge a discipline with no qualification in it is flagged ("No judging
  qualification for Tumbling"), and the judge sees whether they're approved.
- **People the organiser adds:** judges or helpers who aren't entering, with
  or without a club.
- **Panels:** each discipline's starts as the FIG Code of Points' (a Chair of
  Judges Panel, 6 execution and 2 difficulty judges), plus a recorder and a
  marshal, all changeable. Trampoline and synchro can add HD (horizontal
  displacement) judges where no machine measures it; none by default. Synchro starts
  with 2 synchronisation judges (the Code's §18.1 leaves synchronisation to
  a machine, which student competitions don't have), any of its judges able
  to take the seat; set 0 where a machine measures it.
- **Who may judge what:** anyone as they offer (the default), or only people
  the organiser marks qualified (for every judging seat). The rule of judging
  only levels below one's own is gone (migration 52 moved competitions with
  it to the default); the organiser can write a **note to those offering**
  instead (up to 500 characters, with the panels), shown above every offer
  form. "Up to" goes by the **order of levels**, easiest first: built-in
  levels by their rank (BUCS lists its levels hardest first, so they're
  turned round), a coach's own levels after them, and tumbling and DMT's as
  typed. The organiser moves any level up or down on the Settings page;
  competitions from before the order (migration 8) are put in order when read
  until a level is moved. The page shows how many can judge and chair each discipline.
- The [officials rota](#officials-rota) puts them on panels
  around their own turns.

# Officials rota

Planning the timetable also fills each event's panel from the people who've
offered (roadmap: competitions 4): once for all of its flights, so everyone
in it is judged by the same people ([ADR 0006](../../../docs/adr/0006-one-panel-per-event.md)).
A seat goes to someone free for the whole event. The organiser can let
**recorders change** or **marshals change** between an event's flights
(each on its own, both off by default, on the officials page); those seats
are then filled flight by flight.

- **Never in two places:** no one officiates while competing, or on two
  panels at once. Each seat goes only to someone who may take it: under the
  judging rule, HD and synchronisation judges who judge the discipline,
  execution and difficulty judges and chairs up to their level for that role,
  recorders and marshals who offered. Judges who could take execution or
  difficulty are kept for those seats over HD where there's a choice.
- **As far as it can:** clubs share judging their own gymnasts fairly (each
  time costs a club more than the last), the work is spread, a panel stays
  together on its area from one event to the next, helpers who could judge
  are kept for judging, and someone about to compete gets rest first.
- **Rules about people,** each a must or a prefer: someone in a role at an
  event ("Mary is Chair of judges at Elite Women"), someone not officiating
  (at an event or at all), someone officiating on a day only between two
  times. A must keeps that person for that seat, off any flight at the same
  time. Changing these rules asks you to **Assign officials again**, not to
  plan again.
- **The report:** seats no one could take, a seat for the whole event it's
  on (counted, with the panels they're on: "11, on 3 panels"), **seat
  problems** (an amber chip on the Officials line, "1 seat problem", and the
  list **Problems with the seats** open below it): manual changes that break
  the rota (someone officiating while competing, in two places, or in a role
  they can't take), and seats whose holders can't have them any more
  (`Schedule.HolderBreaks`): gone from the officials ("Chloe Clarke isn't an
  official any more (HD judge, BUCS L6 Women)": they withdrew, the organiser
  removed their entry, or their club stopped sending their offer), or no
  longer offering the seat's role ("…: their offer: …"), a line for the
  flights they hold it for. Then rules not kept, times each club judged its
  own, and the busiest officials. A seat keeps the name its holder had when
  given it (`Duty.Name`), so they're named after they've gone, here, on the
  panel (an amber "Not an official any more" or "Can't take this seat" by
  their name, and "1 seat problem" on the folded panel), and on the
  published timetable's pages until it's published again. The organiser's
  **Entries** page lists the same holders gone or changed, under "1 seat
  problem on the timetable", linking to the timetable's Officials check.
- **Manually:** give any seat to anyone who's offered, or empty it; the change
  goes on the event's other flights the same person had that seat for. The
  dropdown lists first those who can take the seat chosen beside it (by role
  and level) and are free for the flights it runs across ("Can take this
  seat, free then"), then those who can but are busy then, competing, on
  another panel, kept off by a must or short of must rest ("Can take this
  seat, but busy then"; `Schedule.SeatsBusy`, worked out once for each run
  of flights, sent as `#seat-busy`), then the rest ("Can't take this seat"),
  to choose anyway. In the dropdown's search, a green ✓ Free, amber ◷ Busy
  or grey ✗ Can't beside each name (the word only where the list is wide
  enough); the seat's own holder counts as free. The
  ask then says why ("Ann can't take the execution
  judge seat at FIG AG3: their offer: Judge Trampoline (execution up to BUCS
  L3, and HD)", or "they aren't marked qualified").
  **Assign officials again** starts the rota afresh, keeping the flights;
  it asks first on a page of its own, as what was changed by hand is lost.
- **Coaches** aren't checked (the owner's decision, 2026-10-19): the
  planner doesn't keep a coach's gymnasts apart, and nothing reports a coach
  needed on two areas or coaching while they compete.
- **Printed:** each flight's panel on the marshal and chair of judges sheets;
  the recorders' **score sheets** (asked 2026-10-08, as ISTO records scores
  online and on paper): a landscape page a flight, its panel named, a row
  per gymnast (or pair) in running order, and for each routine a column per
  execution judge, D, each HD and synchronisation judge the panel has,
  penalty and total, then the total and place, all left to fill in. The
  organiser prints them; an official on a flight's panel can also open that
  flight's sheet on their phone (**Score sheets for your panels**, beside
  their duties, once published), which goes back to My competition, for a
  member and someone entered on their own alike. And the **officials rota**, each person's
  duties in time order, one line
  for an event ("Friday 09:30–15:15 · Panel 2 · BUCS L7 Men · all 5
  flights · Execution judge").
- **Published,** members and gymnasts entering on their own see their duties
  on their page.
- **Flights where judges are free:** planning prefers times when enough of
  an event's judges aren't competing to fill its panel, for each flight and
  for the whole event, counting both the flights being placed and those
  already beside them.

# What if an official has to leave

**What if an official has to leave?**, linked from a planned timetable,
takes who (anyone with a seat), the day and time they go, and whether for
the day or the rest of the competition, and fills each seat they'd have had
from then without saving anything (`Schedule.Left`), unless kept in the
draft as for a delay. Each seat is filled for
the rest of its event's flights they'd have had, by one person. A seat goes
to someone free for all of them (not competing or on another panel then, allowed the role at that event
and by the must rules about people), or is reached by moving others round, at
most three moves: someone on that panel up a role, or someone across from a
panel at the same time, their seat filled in turn. Free means, too, not on
duty for blocked time then, and, where rest is a must, not too soon before
or after their own turn. Someone free taking the seat comes first; failing
that, the fewest moves, and of as many moves, the chain whose last seat the
most free people could take (recorder or marshal before HD or execution,
before chair). Among those free, the least busy that day goes first, then
someone who's had the role elsewhere in the timetable, then the least busy
over the competition (`sortForSeat`; the same order for **Before you change
it**'s someone free for the seat). Whoever moves (from another seat on the
panel or another panel) must themselves be free for the seat they take,
ignoring the one they give up, and gives up their own seat's real stretch,
not the leaver's flights. Only flights still under way or to come at the
leave time (`Leave.ahead`) have anyone moved off them: a flight that has
ended is never changed. A seat that stays with its event's whole run (chairs
and judges always; recorders and marshals unless the organiser lets them
change between flights, `OfficialSettings.Stays`; the leave takes the
settings in `Leave.Settings`) is given up by a mover for all of the run still
to come, so one person refills it and an event is never left with two
chairs; a stretch that starts part way is named "from flight 2"
(`stretchName`). Until 2026-11-11 a mover from the same panel skipped the
free check, took the leaver's flights for their own seat, and a mover's
seat was given up only from the first flight overlapping the leaver's. Until 2026-10-19 the organiser chose
**easiest to fill** or **fewest changes**; easiest made three moves where one
free person could take the seat, so there's now one way. Each
seat shows the moves and who else was free for the last one; a seat no one
can reach is left empty. What the result would break that holds now is
listed above the seats, people in two places and rota breaks included
(`leaveBreaking`: all of `Breaks` and `RotaBreaks`, not `WhatIfBreaks` as for
a delay, so a wrong result can't be kept unseen). **What's changed since you
published** shows a seat changed on only some of an event's flights with
which ("..., from flight 2", "..., on flights 1 and 3").
