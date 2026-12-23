---
type: Feature
title: Copying, deleting and what's kept
description: A competition's set-up copied for another, a rehearsal copy, deleting a competition or a club and putting it back, and how long everything about people is kept.
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [Copying a competition](#copying-a-competition)
- [Deleting a competition, and putting it back](#deleting-a-competition-and-putting-it-back)
- [Deleting a club](#deleting-a-club)
- [What's kept and for how long](#whats-kept-and-for-how-long)

# Copying a competition

Built 2026-11-13 (migration 57). On **Settings**, **Copying**: the row
**Copy this competition** says "Its set-up, for another competition" and,
while the competition's days aren't over, "or with its entries, for a
rehearsal". **Copy** opens two buttons, **Copy its set-up** and **Make a
rehearsal copy**, each going to a page of its own (`GET .../copy?as=setup`,
`?as=rehearsal`) that lists what is and isn't copied and asks for the copy's
name ("ISTO 2027 (copy)", or "(rehearsal)") and first day (a year on for a
copy, today for a rehearsal); a competition over several days runs as many
from then. Only the organiser's admin link and an everything link copy; the
history says "Copied this competition's set-up to ..." or "Made a rehearsal
copy". Copying counts against the same limit as making a competition, and
the maintainer's **Competitions made** list and email say "Copy of ..." or
"Rehearsal copy of ...".

**A copy** (`store.CopyCompetition`, one transaction) is a new competition
with its own admin link, shown once as when one is made: the levels and
events with their settings, fees, late requests, who sends, officials'
settings and the timetable's Setup (days renamed for the new date's
weekdays where they were named for theirs; rules about an official
dropped). It holds nobody, starts private and has no deadlines ("Entries
close: not set yet"); going live waits for one.

**A rehearsal copy** has the people too: entries as the organiser has them,
the clubs, members, coaches and individuals the competition sees, coaches
sent and their approvals, officials and offers, judges' and coaches'
qualifications, both timetables, the what-ifs and payments. Not copied:
helper links, the history, messages and concerns, late requests, what was
marked on the day, notifications and feedback. Its people are rows of its
own (`clubs.rehearsal_id`, `individuals.rehearsal_id`, deleted with it),
every id new (one replacement over every copied value, person keys and the
timetables' JSON included), every link hash one no link has and every token
new, so no club, member, coach or individual link opens it and it's on none
of their pages. Its club and individual links open nothing, it can't go
live, and its admin link can't be added to someone's own page. Nothing is
emailed or pushed from it: the sender drops any delivery about it
(`notifier.notRehearsals`). Every page of it says "Rehearsal copy of ISTO
2027, made 13 November: nobody can see it but you, nothing is sent, and
it's deleted on 13 December." It's deleted 30 days after it's made
(`store.RehearsalDays`); Settings' **Rehearsal copy** row keeps it 30 days
longer, once, and **Delete the rehearsal copy** (typing delete) deletes it
sooner. A copy of the demo (671 entries, 25 clubs) takes about 0.16 s.

**A kept set-up.** At 120 days after its date a competition's entries and
everything about its people go (entries, clubs' copies, offers, officials,
coaches sent, links, history, messages, late requests, payments, the day's
marks, subscriptions), with its flights, what-ifs, the payment instructions
and the note to officials (free text, which could name someone), its club
and individual links, and the admin link on anyone's own page
(`store.keepSetups`). Its admin link then opens only a page saying "ISTO
2027 was on 3 to 5 April 2027. Its entries and everything about the people
in it were deleted on 3 August 2027; its set-up is kept for you to copy.",
with **Copy this set-up** and **Delete it**; any other page goes there. It's
deleted 3 years after the competition's date (`store.SetupKeptYears`).
Rehearsal copies and the sandbox's competitions are never kept: they go
whole.

# Deleting a competition, and putting it back

Built 2026-12-22 ([ADR 0004](../../../docs/adr/0004-server-storage-secret-links.md)
Decision 6): nobody holding the admin link can destroy a competition on
their own, and a mistake can be put right.

**Deleting** (Settings, the organiser's own link only, typing delete) closes
the competition at once and keeps everything for 14 days
(`store.DeletedDays`), then `DeleteExpired` deletes it whole, with no set-up
kept. If its own date (`delete_after`) comes sooner, it goes then. A
rehearsal copy and a kept set-up are still deleted at once.

**The organiser's link** opens one page whatever address under it is asked
for: when it was deleted and with which link, the day it goes for good, **Put
it back**, and **Ask for it to be deleted now**. A helper's link opens the
same page without the buttons, saying to ask the organiser. The venue screen
says "This competition isn't showing"; one already running changes to that
and comes back by itself.

**Put it back** returns it exactly as it was. For 14 days after, or until the
admin link is replaced, the organiser's entries page says it was deleted and
to replace the admin link if they didn't do it.

**Ask for it to be deleted now** needs a reason (up to 500 characters) and
deletes nothing: it tells the maintainer, and putting the competition back
cancels it.

**Everyone else** who opens it (club, member, coach, individual, partner and
sign-off links, calendars) reads "*name* was deleted by its organiser on 3
March. If that's a mistake, tell them: they can put it back until 17 March."
On club and personal pages its line stays, marked **Deleted**. A calendar
subscribed to has one all-day event saying so. The pages answer 410, so a
phone drops its kept copy, but the browser doesn't forget the link.

**Nothing is sent.** What was waiting waits. On putting it back, a message
less than an hour late still goes; an older one is marked as not sent, with
why, and changes not yet told are told as they then stand. An email's own
link to stop emails still works.

**The maintainer** is emailed when one is deleted and when one is asked to be
deleted now (`FEEDBACK_EMAIL`; at most 6 an hour for a competition, never a
link, and never the reason, which is on the page). Their page has **Deleted
competitions and clubs** when there are any: **Put it back**, and **Delete it now**
only where it's been asked for, asking first
([what to do](../../operations/deploy.md#someone-deleted-a-competition)).

History records all three, the maintainer's as Maintainer.

**In the code** (`store/deleted.go`, `web/deletedpages.go`), a deleted
competition is refused where links are looked up, so a new page is closed
without doing anything: `competitionBy`, `sharedLink`, `Store.Competition`
and `AdminLink` give a `*store.DeletedError`, which `failed` answers with the
page above, and `gate` answers for admin links (`deletedRoutes` are the two
it lets through). A query that lists competitions itself uses `notDeleted`,
and a write that starts from an id checks `there`. Only
`CompetitionEvenDeleted` reads one regardless.

# Deleting a club

Built 2026-12-23, the same way ([ADR 0004](../../../docs/adr/0004-server-storage-secret-links.md)
Decision 6): **Delete the club** (Settings, the club admin link only, typing
delete) closes it at once and keeps it for 14 days, then it goes for good,
with its members, their entries and routines.

- **The club admin link** opens the page to **Put it back**, as it was, or to
  **Ask for it to be deleted now**, with a reason. A link with a role opens it
  without the buttons. After it's put back, the club's page says for 14 days,
  or until the link is replaced, to replace the club admin link if they
  didn't delete it.
- **Members', coaches' and join links** say "UCD was deleted by its club admin
  on 3 March. If that's a mistake, tell them: they can put it back until 17
  March." (410, and the browser keeps the link.)
- **What it sent stays in each competition** meanwhile, unchanged, so putting
  it back loses nobody their place. The organiser's entries page says "1 club
  deleted", which, and until when, as does the competition's History; to take
  its entries out sooner, the organiser removes them. When the club goes for
  good they're marked [removed by the club](entries.md#removed-by-the-club), from the day
  it was deleted: whether that was after entries closed goes by that day too,
  so the wait never costs a fee. Anyone waiting for a place is offered it then.
- **The maintainer** is emailed, sees it on their page and can put it back, or
  delete it now if asked, as for a competition.

In the code (`store/clubdeleted.go`, `web/deletedclub.go`) every lookup of a
club, member or coach by a link gives a `*store.DeletedClubError`, answered by
`clubGate` for the club's links and `failed` for the rest. `deleteClubsDue`
(the expiry job) deletes those whose 14 days are up.

# What's kept and for how long

One public page, `/privacy` ("What's kept and for how long", `views/privacy.templ`),
has the whole table: for each kind of thing (a gymnast's entries, a gymnast
on their own, a club, entries and coaches a club has removed, a competition,
a rehearsal copy, messages and late requests, email addresses and phone
notifications, feedback, backups and logs, the sandbox) what's kept, who can
see it, and when it's deleted. It needs no link and no storage, and it's
linked from the foot of the home page and `/competitions`. Each page that
takes names or an address has a short note of two or three lines ending in a
link to it ([ADR 0004](../../../docs/adr/0004-server-storage-secret-links.md)
Decision 6): making a competition, making a club, joining a club, a club's
Settings, entering on your own (a gymnast's page too), asking a coach for a
certificate, Tell me about changes (email and phone), the Feedback form and
the sandbox's banner. The times are the code's: a competition's people 120
days after its first day (its set-up, with no names, 3 years), a competition
its organiser deletes 14 days later at most, a club 13
months after anyone last used it or 14 days after its club admin deletes it, a rehearsal copy 30 days, feedback 90 days,
a failed delivery's record 7 days. Where the code keeps something longer than
a note might suggest, the page says so (the emailed copy of feedback; backups,
about a week, and the copy made before an update, 14 days; the server's log,
90 days, with each page's address). A person's email and push subscriptions
go when they're removed from the club (or the club is deleted), and an email
nobody confirmed goes after 7 days (`dropSubscriptions`, in the expiry job
and in the removals). A competition can't be made or copied with a first day
more than two years ahead (`competitions.CheckDateAhead`), so 120 days after
it can't be decades away.
Change a note and the page together; `web/privacy_test.go` checks the key
phrases.
