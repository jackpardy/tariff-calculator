---
type: Roadmap
title: Roadmap
description: Where the project stands and what is left before the dry run, before ISTO 2027's entries open and before the day itself, with what waits on others, what is not planned, the standing decisions and a one-line list of what is built.
tags: [roadmap, competitions, clubs, planning]
status: current
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
stale_after: 2027-02-01T00:00:00Z
sources:
  - id: tramponline
    resource: https://www.tramponline.org/
    title: TrampOnline (online entries and scoring)
  - id: tscore
    resource: https://tscore.co.uk/wp/
    title: TScore (competition organiser and scoring)
  - id: brentwood
    resource: https://brentwood-trampoline.org/competitions/organisation-of-trampoline-competitions/
    title: Brentwood Trampoline, organisation of trampoline competitions
  - id: cop
    resource: https://www.gymnastics.sport/publicdir/rules/files/en_1.1%20-%20TRA%20CoP%202025-2028.pdf
    title: FIG Trampoline Code of Points 2025–2028
    author: org:fig
---

# Why and where it stands

The routine tools check a routine's tariff and requirements; the competition
tools now take a competition's entries, check every card, plan the timetable
and officials, and run the day, with clubs keeping their members, routines and
skills here. Scoring and results stay with TrampOnline,[^tramponline] which
these tools complement rather than replace. The aim is to run the Irish
Student Trampoline Open (ISTO) in April 2027 on them
([ADR 0005](../docs/adr/0005-multi-discipline-timetabling.md)). Everything is
phone first, plainly worded and built on one engine, so rules live only in Go
([rendering](architecture/rendering.md)).

# Dates

| When | What |
|---|---|
| Not fixed yet | The dry run (first planned for late 2026; no date or pass mark set) |
| 2027-01-01 | BUCS and BG national rule sets due for review ([BUCS](requirements/bucs.md), [BG national](requirements/bg-national.md)) |
| Early 2027 | ISTO's entries open (exact date not confirmed) |
| February 2027 | ISTO's timetable drafted |
| March 2027 | A full rehearsal of the day (date not confirmed) |
| Last two weeks before ISTO | Fixes only |
| Early April 2027 | ISTO (exact date not confirmed) |
| 120 days after its date | A competition's entries and everything about its people are deleted; its set-up is kept to copy (sooner if the organiser chooses) |
| 14 days after it's deleted | A competition its organiser deleted goes for good (sooner if they ask, or if its 120 days are over) |
| 3 years after its date | A kept set-up is deleted (sooner if the organiser chooses) |
| 30 days after it's made | A rehearsal copy is deleted (once 30 days more; sooner if the organiser chooses) |

# Now: before the dry run

The dry run tries the core tools with about 20 people from 3 clubs: entries
first, then a half day on the tools. It has no date and no pass mark yet, and
setting them is the next thing. What else is left is mostly the owner's, on the
server (see [the owner's, on the server](#the-owners-on-the-server)), and trying
on real phones what hasn't been
([open questions](open-questions.md#not-yet-tested-on-a-real-phone)).

# Next: before ISTO's entries open

1. **Check ISTO's 2027 levels with ISTO.** They're [built in](requirements/isto-2027.md)
   as the maintainer reads the info pack; [three things it doesn't say](open-questions.md#istos-2027-levels)
   are ISTO's to answer. The live sandbox has 2025's until it's reset.
2. **Switch feedback from Full to Light** on the maintainer's page, before real
   entries open ([deploy](operations/deploy.md#notifications)): the owner's.
3. **BUCS's and British Gymnastics' rules** reviewed for the new season, from
   2027-01-01 ([BUCS](requirements/bucs.md), [BG national](requirements/bg-national.md)).
4. **Hand-off to scoring: to be decided.** Clubs used to enter by hand on
   TrampOnline and ISTO exported a CSV of the entries; TrampOnline has a bulk
   upload tool, but how it works isn't known yet (the owner, 2026-11-13).
   Waiting on a sample of that format.
5. **Timings learnt from the day**: **Real times today** sets each
   discipline's real minutes beside Setup's
   ([flight times](features/competitions/timetable.md#flight-times)); better
   defaults for tumbling, DMT and rest between turns follow from the dry run.
6. **Two small faults** (found 2026-12-23): once sign-offs have closed, an
   unsigned entry's page still says a coach signs it off on their page; and
   moving flights by hand can show times past midnight, like 24:30.

# Then: before the rehearsal and ISTO

- **The March rehearsal** on a [rehearsal copy](features/competitions/copying-and-deleting.md#copying-a-competition)
  of the real competition with its entries, at the venue if possible, with a
  script standing in for the crowd, and 15 minutes with the app switched off to
  practise the paper fallback.
- **A page for the day's runbook**: restart, restore, roll back, hold
  deploys.
- **A way to hold deploys** over a competition weekend.
- **For the weekend**: a 4G/5G router for the organiser, marshals and chairs
  (and a cable for the venue screen); everyone's times by push and email the
  night before, so their page is saved on their phone; the server scaled up
  (charged by the hour; keep the disk size so it can scale back; a minute or
  two offline, so the day before).
- **Nothing but fixes** for the last two weeks.

# After ISTO

- **Results history**: import TrampOnline and TScore results CSVs for
  personal bests, progression and next year's levels; where a level does two
  voluntaries, the higher score ranks and both tariffs are kept for ties.
- **Club tools not yet built**: a session planner (trampolines, gymnasts and
  time give a turn rotation with spotters, needing no storage), and judge and
  coach practice (tariff and notation quizzes, card checking with planted
  errors, execution building on [execution judging](domain/execution.md)).
- **A member moving club** taking their routines, marks and progress (for
  now they stay with the club).
- **Archive a competition** once it's over: kept, read only, out of the way
  (noted 2026-10-19; not designed).

# Ideas, not decided

Raised in the reviews of November and December 2026, or by people trying the
app. None is promised.

- **A new link by email** for someone who has lost theirs, where they've given
  an email.
- **A club adding a member** who has no phone, without a link.
- **Marking a skill to be left out** of the builder's checks.
- **On the day**: a marshal changing the running order; one tap for a flight
  that's done.
- **Long lists on a phone**, and the venue screen with five or more busy areas.
- **A sandbox of your own** ([ADR 0016](../docs/adr/0016-sandbox.md) Decision 7).

# Waiting on others

- A past ISTO timetable with flight sizes and run times.
- TrampOnline's entry and bulk-upload formats.
- ISTO's score sheets.
- The coaching and judging qualification lists.
- ISTO 2027's venue, fees and closing dates.

See [open questions](open-questions.md) for the detail.

# The owner's, on the server

As of 2026-12-23. The steps are in [deploy](operations/deploy.md).

- **Email**: Amazon SES, with DKIM, SPF and DMARC
  ([steps](operations/deploy.md#notifications)). Until then nobody is told of
  changes by email, nor the maintainer of a problem.
- **Backups**: a copy kept off the server, and a practice restore.
- **An uptime check** from outside, on `/healthz`.
- **The stop timeout** set to 40 seconds, so the database closes cleanly on a
  deploy (the app itself waits at most 35).
- **The referrer policy** pull request in the server's repository, to try on
  the server and merge.
- **Before sending anything out**: reset the sandbox, if what visitors have done
  to it shows (its dates look after themselves).

# Not planned

- **Checking tumbling and DMT cards automatically**: likely not (the owner,
  2026-11-13); those entries are a level only and say so.
- **The difficulty judge helper** (tapping elements as performed against the
  card): too hard to make reliable on the day.
- **The routine suggester**: a legal, high-tariff routine isn't necessarily
  one a gymnast should compete.
- **The committee handover kit**: documents, not software.
- **Replacing TrampOnline's scoring**: complement it instead.
- **A coach per discipline, and synchro signed off by both coaches**: only if
  clubs ask.
- **Splitting an event by routine**: only if ISTO's timetable needs it
  ([ADR 0006](../docs/adr/0006-one-panel-per-event.md)).
- **The builder redesigns A to F**: overtaken by editing a skill in its card.

# Decisions that still hold

- **Secret links, no accounts**; personal data kept to names and clubs, and a
  competition's entries deleted 120 days after it
  ([ADR 0004](../docs/adr/0004-server-storage-secret-links.md)).
- **Complement TrampOnline for scoring**, keeping replacement possible.
- **Plain wording and phone first** everywhere ([the shared look](architecture/ui.md)).
- **One engine for rules**, in Go ([ADR 0003](../docs/adr/0003-requirements-framework.md)).
- **One panel for a whole event**, its flights back to back on one area
  ([ADR 0006](../docs/adr/0006-one-panel-per-event.md)).
- **Coaches aren't checked for being in two places** (2026-10-19: their
  lines flooded the list).
- **An approved coach may sign off any discipline**, and their own entry
  (2026-12-22).
- **A gymnast may be in two synchro pairs** in one event, with different
  partners; never flagged.
- **A synchro pair does one routine** on the day.
- **Clubs kept 13 months after last real use**
  ([ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md)).
- **Club roles from one club admin link**
  ([ADR 0015](../docs/adr/0015-club-roles.md)).
- **Keep the name**: competition and club tools stay on `tariff.pardy.ie`; a
  broader name can come later.

# Done

Dates are when built, where known.

## Routine tools

- [Changing a skill in its card](features/routine-builder.md#changing-a-skill-in-its-card), its head showing the change (2026-10-22, 2026-10-23).
- [Requirements written beside the routine](features/routine-builder.md#requirements-and-checks), each rule Met or Not met, and a Check against picker with search (2026-10-16).
- [The routine tools in the competition pages' look](architecture/ui.md#the-routine-builder-and-the-requirements-page) (2026-10-22).
- [A quiet link from the routine tools to the competition and club pages](features/routine-builder.md#the-page), worded for a browser with saved links (2026-11-13).
- [Skill names and search](domain/skill-catalog.md): twisting singles to triples named, found by the names people type (2026-10-19).
- [Execution judging rules](domain/execution.md) (2026-10-07).

## Requirements and levels

- [ISTO's 2027 levels](requirements/isto-2027.md), 1 to 7 and Disability 1 to 3, with 2025's kept as an archive (2026-12-24).
- [A skill picked in the rule editor, and rule kinds named by what they mean](requirements/framework.md#the-editor) (2026-10-15).
- [Requirements and levels kept with the person](features/competitions/members.md#requirements-on-your-page) ([ADR 0013](../docs/adr/0013-requirements-with-the-person.md), 2026-10-15).
- [Club levels](features/competitions/clubs.md#club-levels) edited on the club page, starting from a set routine (2026-10-15, 2026-10-16).
- [Club skills](features/competitions/clubs.md#club-skills) and [sharing club levels](features/competitions/clubs.md#sharing-club-levels) (2026-10-15).
- [Changing the trampoline levels](features/competitions/entries.md#events-and-synchro) after creating, with the latest copy of an own level (2026-11-30); the timetable follows a rename and reports flights of a level taken away (2026-12-05).

## Entries and clubs

- [Card collection and checking](features/competitions/entries.md#dashboard), live at `/competitions` (2026-10-06).
- [Synchro events](features/competitions/entries.md#events-and-synchro): paired levels, a pair at the wrong level flagged (2026-10-07).
- [Going live](features/competitions/opening-and-closing.md#going-live) (2026-10-08).
- [Approved coaches](features/competitions/clubs.md#coaches) ([ADR 0007](../docs/adr/0007-approved-coaches.md), 2026-10-08).
- [Removing and holding entries](features/competitions/entries.md#removing-and-holding-entries) (2026-10-08).
- Finding your way round the [dashboard](features/competitions/entries.md#dashboard): levels folded, search, filters, sort (2026-10-08); synchro partners see the pair's entry (2026-10-08).
- [Helpers' links, history and concerns](features/competitions/links.md#helpers-links-history-and-concerns) ([ADR 0009](../docs/adr/0009-helper-links.md), 2026-10-08).
- [Video proof](features/competitions/entries.md#video-proof) by link.
- [Menus and the Settings page](features/competitions/entries.md#the-menu-and-the-settings-page) and [All people](features/competitions/entries.md#all-people) (2026-10-14).
- [One link, several roles](features/competitions/links.md#one-link-several-roles) and [entering on your own](features/competitions/members.md#entering-on-your-own) ([ADR 0010](../docs/adr/0010-one-link-several-roles.md), 2026-10-14).
- [Search and filters on every list of people](features/competitions/entries.md#searching-lists-of-people) (2026-10-14; counts and chips 2026-10-19).
- [Routines on your page](features/competitions/members.md#routines-on-your-page) and [skills](features/competitions/members.md#skills) ([ADR 0011](../docs/adr/0011-club-routines-and-skill-tracking.md), 2026-10-15).
- [Club roles and links](features/competitions/links.md#club-roles-and-links) (2026-10-21).
- Joining with several people on one phone: the join page lists the phone's pages at the club, a known name asks first (2026-11-11).
- Who sends: four club settings for members sending their own, and the organiser taking only what clubs send ([late changes](features/competitions/opening-and-closing.md#late-changes), 2026-11-11).
- [Removed by the club](features/competitions/entries.md#removed-by-the-club): removed members and coaches stay visible to the organiser, sign-offs can be asked for again, a pair whose partner has gone is flagged, a member can be taken out of one competition (entries, offer to judge, or both), and fees for removal after entries close (2026-11-13).
- [Copying a competition](features/competitions/copying-and-deleting.md#copying-a-competition): its set-up for another, or with its entries as a private rehearsal copy that sends nothing and is deleted after 30 days; a finished competition's set-up kept for 3 years (2026-11-13).
- [Deleting a competition, and putting it back](features/competitions/copying-and-deleting.md#deleting-a-competition-and-putting-it-back): kept 14 days, closed to everyone; the organiser or the maintainer puts it back, and only the maintainer can delete it sooner, when asked (2026-12-22).
- [Deleting a club](features/competitions/copying-and-deleting.md#deleting-a-club) kept 14 days the same way, and [a replaced admin link](features/competitions/links.md#a-replaced-admin-link) that says so and lets whoever is locked out tell the maintainer (2026-12-23).
- The organiser's [entries page](features/competitions/entries.md#dashboard) leads with what needs doing; a sign-off still to come isn't a problem, and concerns show on the entry they're about (2026-12-22).
- [Entering made easier](features/competitions/members.md#a-member): the Routine Builder and back without losing the entry, an Enter button, and set routines' skills on the form (2026-12-22).
- Clubs, coaches and saved links made easier: [sign off the waiting](features/competitions/clubs.md#coaches) one after another, [a new club from a competition's club link](features/competitions/links.md#club-roles-and-links), Copy my link on joining, [Remove from this device](features/competitions/links.md#removing-a-saved-link-from-a-device), Tick all levels, and Take a member out beside Enter a member (2026-12-22).

## Fees, limits, late requests

- [Entry fees](features/competitions/opening-and-closing.md#entry-fees) (2026-10-08).
- [Limits and waiting lists](features/competitions/opening-and-closing.md#limits-and-waiting-lists) (2026-10-08).
- [Late changes](features/competitions/opening-and-closing.md#late-changes) (2026-10-08), [closing later than new entries](features/competitions/opening-and-closing.md#when-entries-changes-and-sign-offs-close) (2026-10-09).
- Someone let in from a waiting list is told, whoever's change made the place (2026-11-13).
- [Late requests](features/competitions/opening-and-closing.md#late-changes) to enter, with replies and the coach's sign-off showing (2026-11-11); an unsent change after closing shows what the competition holds (2026-11-11).

## Timetable and officials

- [Officials](features/competitions/officials.md#officials), [the rota](features/competitions/officials.md#officials-rota), [the timetable](features/competitions/timetable.md#the-timetable) and [simulation](features/competitions/timetable.md#simulation): every step of ADR 0005 (2026-10-07), the panel timeline (2026-10-07).
- One panel per event ([ADR 0006](../docs/adr/0006-one-panel-per-event.md), 2026-10-08); drafts and publishing (2026-10-08).
- [Personal and club timetables](features/competitions/members.md#personal-and-club-timetables) and [My competition](features/competitions/members.md#my-competition) (2026-10-08).
- [What if there's a delay](features/competitions/timetable.md#what-if-theres-a-delay) and [what if an official has to leave](features/competitions/officials.md#what-if-an-official-has-to-leave), with their missing checks (2026-10-16); an official leaving puts no one in two places (2026-11-11).
- Saying what a manual change breaks, with fixes (2026-10-16); re-planning keeps what's marked on the day (2026-10-19).
- Judges' qualifications ([ADR 0014](../docs/adr/0014-judges-qualifications.md), 2026-10-16) and levels by role ([ADR 0017](../docs/adr/0017-judge-levels-by-role.md), 2026-10-22); seat problems and who's free for a seat (2026-10-22).
- A judge's level that has gone: the offer takes that role at no level and says so (2026-11-11); renaming a level can carry judges' levels over, if the organiser chooses (2026-11-13).
- [Flight times of their own](features/competitions/timetable.md#flight-times): warm-up and competing apart, an event's own, a flight's own (2026-11-11).
- Recorders' score sheets (2026-10-08).

## The day

- [Flights started and finished, check-in, scratches and panel check-in](features/competitions/the-day.md#on-the-day-flights-started-and-finished) (2026-10-09); check-in keeps the flight open (2026-10-14).
- Taps without signal and Correct the times (2026-10-15); kept across a restart (2026-11-11).
- The Warm-up over tap and Real times today (2026-11-11).
- [The venue screen](features/competitions/the-day.md#the-venue-screen) (2026-10-09), its changes and who's up (2026-10-14); a synchro pair does one routine (2026-11-11).
- [Offline pages](features/competitions/the-day.md#offline) and add to calendar (2026-10-09).
- Easier to run: check-in buttons that don't move, [the marshals' link](features/competitions/links.md#the-marshals-link), [a message to everyone](features/competitions/messages.md#a-message-to-everyone), bigger names on [the venue screen](features/competitions/the-day.md#the-venue-screen) and the timetable's forms kept in their cards (2026-12-22).
- [States and roles in one palette](features/competitions/entries.md#states-and-roles-on-the-pages) (2026-10-15).

## Notifications, feedback and messages

- [Notifications](features/competitions/messages.md#notifications) by push and email ([ADR 0008](../docs/adr/0008-notifications.md), 2026-10-08); email waits on the server's set-up.
- [Messages from the organisers' desk](features/competitions/messages.md#messages-from-the-organisers-desk) (2026-10-09).
- Sending in the background ([ADR 0012](../docs/adr/0012-sending-in-the-background.md), 2026-10-15); emails and pushes kept in the database until sent, tried again for an hour, with time limits and counts on the dashboard (2026-11-13).
- [Feedback about the app](features/competitions/site-feedback.md#feedback-about-the-app) (2026-10-15; split from messages 2026-10-20; competitions made 2026-10-22).
- Feedback made safe for real entries: other people's links and emails left out of its pictures and copies, deleted after 90 days (2026-11-13).
- [What's kept and for how long](features/competitions/copying-and-deleting.md#whats-kept-and-for-how-long), one public page that every page asking for names links to (2026-11-13).
- [Messages to the organiser](features/competitions/messages.md#messages-to-the-organiser) with threads (2026-10-21); shown only to the organiser's links (2026-11-11).

## Operations

- Storage live on the self-hosted server, backed up nightly ([competition storage](operations/deploy.md#competition-storage), 2026-10-06).
- Faster and smaller pages (2026-10-15, again 2026-10-19; [load test](operations/deploy.md#load-test), [compression](architecture/static-assets.md#compression)); lighter pages for phones (2026-10-19).
- The cleanup audit's fixes ([report](audits/2026-10-cleanup.md), 2026-10-15) and the full audit's (2026-10-19), including [one look](architecture/ui.md).
- [The sandbox](features/sandbox.md) ([ADR 0016](../docs/adr/0016-sandbox.md), live 2026-10-22).
- [CI building the image](operations/deploy.md#ci) the server loads (2026-10-23).
- The November audit's fixes: the vulnerability check, stopping and panics, uploads given 90 seconds, history leaving out refusals, requirements following the person (2026-11-11).
- [Browser tests made reliable](architecture/testing.md#browser-tests-how-to-wait) (2026-11-11).
- [An email when it breaks](operations/deploy.md#knowing-when-it-breaks) (once email is set up), and [a copy of the database before each migration](operations/deploy.md#a-copy-before-migrating) (2026-11-13).
- [A lost organiser or club admin link](operations/deploy.md#a-lost-organiser-or-club-admin-link): the maintainer's `find` and `new-admin-link` commands (2026-11-13).
- [Tests started from a migrated copy](architecture/testing.md#the-test-kit): the race job went from about 13 minutes to about 4 on a laptop (2026-12-06).
- [Every page usable on a phone](architecture/ui.md#fields-and-taps-on-an-iphone), the organiser's too, with what only Safari on an iPhone does (2026-12-22).
- Small faults found by the November and December reviews: [publishing](features/competitions/timetable.md#the-timetable) that asks about someone in two places, club links after closing, and nine smaller (2026-12-22).
- Three more of the November audit's faults: [signing off what's accepted late](features/competitions/opening-and-closing.md#when-entries-changes-and-sign-offs-close), delays past midnight, and clubs seeing a withdrawn approval (2026-12-23).
- The server's access log no longer keeps secret links; pages take turns so memory stays level in a burst, and the [load test](operations/deploy.md#memory-in-a-burst-6-december-2026) passes there with 800 people (2026-12-06).
- The documents gone through: the competitions page split into eleven, and their links checked in CI (2026-12-23).

[^tramponline]: TrampOnline (online entries and scoring)
