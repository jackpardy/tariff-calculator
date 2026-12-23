---
type: Feature
title: Opening, closing, limits and fees
description: "What an organiser sets for a competition: its levels, when it goes live, when entries, changes and sign-offs close, late requests, limits and waiting lists, and entry fees."
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [Going live](#going-live)
- [A new level from the new-competition form](#a-new-level-from-the-new-competition-form)
- [When entries, changes and sign-offs close](#when-entries-changes-and-sign-offs-close)
- [Late changes](#late-changes)
- [Limits and waiting lists](#limits-and-waiting-lists)
- [Entry fees](#entry-fees)

# Going live

A new competition starts **private** (roadmap 2026-10-07), unless the form
says to open entries now or at a set time. While it's private the organiser
sets it up; the club and individual links already show its name, date and
when entries open ("Entries open Monday 1 February 2027, 09:00", or
"Entries aren't open at the moment"), so they can be shared early, but
nothing can be entered, sent, changed, withdrawn or signed off
(`store.ErrNotOpen`). The dashboard's **Go live now** opens entries, or a
date and time opens them then (before the deadline); **Make private (pause
entries)**, on the Settings page, stops them again, keeping the entries
already made. Entries are open while the competition is live and before
its deadline (`Competition.Open`); the time is `live_at`, empty while
private. Competitions made before this went live when they were made.

# A new level from the new-competition form

The form's **Your own levels** group (the levels saved in this browser,
`static/js/competitions.js` `newCompetition`) is always shown, and first of
the levels, as feedback was that it was missed below the built-in ones
(2026-12-23). With no own
levels it says "Levels you make on the Requirements page appear here." and
has a **+ New level** button after the list; it opens by default when there
are none or it holds a level ticked.

**+ New level** keeps the whole form as a draft in `sessionStorage`
(`FormDraft` in `static/js/sets.js`: every field, the own levels ticked, and
the page to return to; nothing goes in the URL), then opens
`/requirements?new=level`. The Requirements page opens a new level editor at
once. When a draft is pending its head says "Making a level for your
competition · Back without saving" (back puts the form back with no new
level; Close does the same; both ask about unsaved changes first), and
saving the level records its id in the draft and returns to the
form. `?new=level` with no pending draft just opens a new level editor;
without it the page is as before.

Back on the form the draft is put back and cleared, the new level is ticked,
every group holding a ticked level opened, the own levels scrolled into view, with "Added <name>." above the form.
A draft older than a day, or kept for another page, is ignored and cleared.
`FormDraft` takes any form and return URL, so the competition Settings page
can use it too. A refused form (problems listed) keeps its own levels ticked:
`create` echoes the names of those posted (`CompetitionForm.Custom`, as the
group's `data-ticked`) and the script ticks the matching levels.

# When entries, changes and sign-offs close

Three times (roadmap 2026-10-08), set on the Settings page: **entries
close** (the deadline: no new entries after it), **changes to entries
close** (changing, withdrawing or sending again entries already made,
offers to officiate) and **coaches' sign-off closes** (signing off, naming
a coach for approval). The last two can be later than the deadline, by the
end of the competition date; empty, they close with it
(`Competition.ChangesClose`, `SignoffsClose`; `store.open` checks each
change against its own). After the deadline a club's **Send** sends only
entries the competition already has. A coach's sign-off now goes straight
onto the competition's copy too, where it's the entry the coach signed, so
it doesn't need sending again. The pages say "New entries closed …
Changes to entries until … Coaches' sign-off until …". Late changes open
once changes close.

An entry the organiser accepted late (let in, or changed) can still be
signed off after sign-offs close, until it is (2026-12-23, `takesSignoff`;
`MemberEntry.LateAccepted`): it's in the coach's **Sign off the 1 waiting**,
and its page says "Sign-offs have closed, but the organiser accepted this
late, so it can still be signed off." The rest stay closed. Where the
competition approves coaches, a gymnast on their own can name their coach
then too, from when they ask (`Store.LateUnsigned`).

What the club saved but never got to send is not the entry. Once the
competition no longer takes it from the club (`unsentClosed` in
`web/unsent.go`: a change after sending, once changes have closed; an entry
never sent, once new entries have closed), the member's page, the comp sec's
Entries row and the coach's list show what the competition holds (level,
routine, checks, sign-off, as the organiser has them: `heldAs`), with a line
under it: "You changed this to BUCS L4 on 6 Feb, but it wasn't sent before
entries closed. The competition has BUCS L3." (the comp sec and coach read
"Gus changed this …"; "before changes closed" where changes close later). An entry
never sent says "You saved this on 1 Feb, but it wasn't sent before entries
closed, so it isn't in the competition." and its status is "Not sent, not in
the competition" (stopped, `entryUnsent`), with **Ask to enter late** under it
where late entries are allowed ([late requests](#late-changes)). Where late
changes are allowed the usual "Ask for a late change" link is there. The unsent version is kept, and
is the entry again, to send, if entries reopen. Neither counts as "to send".

With changes open later than the deadline, a brand-new entry is refused on
the member's page and the comp sec's form for them (409 "Entries have
closed", as for an individual's link; `SaveMemberEntry` refuses it unless
the competition holds a copy), and the forms aren't offered; so is a change
to an entry never sent. A change to an entry the competition holds still goes.
`Store.Send` returns what it sent and what it left out (`SendResult`: `Closed`
for new entries closed, `Removed` for those the organiser removed), and the
notice is built from that: "Sent 1 entry to X. 1 wasn't sent: entries have
closed for new entries. 1 was removed by the organiser, so it wasn't sent."

# Late changes

Late requests (late changes, roadmap 2026-10-08; late entries, threads and
sign-off as asked 2026-11-11). Once changes to entries close (the
competition live), clubs and individuals can ask for the changes the
organiser allows; once new entries close, they can ask to enter late. On
**Late requests** (under Entries in the menu, which counts those to decide)
the organiser ticks which kinds can be asked for, each with a fee charged
only if accepted: a **late entry** (a new entry; allowed unless turned off,
for competitions made before it too: `LateRule.Off`), a **level change** (a
different level, with its routines) or a **routine change** (new routines
at the same level; these two only once ticked).

**Late entries.** A member's entry saved but never sent says so with **Ask
to enter late** under it: one tap asks with the saved entry (`use=saved`).
A member with nothing saved in a discipline has an "Ask to enter late" link
to the entry form on the late request page; the comp sec's Enter a member
becomes **Ask to enter a member late** and opens the same form for the
member; a gymnast on their own enters through the entry link or their page
as usual, the form saying it asks to enter late and its button **Ask to
enter late**. Asking makes the competition's copy marked `asked`
(`store.Asked`: left out of the entries, counts, fees and timetable, like a
removed one) and the request with it (`AskToEnterLate`,
`AskToEnterLateOnOwn`). The member's, comp sec's and gymnast's pages show
it as "Asked to enter late" (chip "Asked late"). A club's member can ask
again while it's still to decide (it replaces the request, keeping its
thread); a gymnast's is their entry, not changed until decided. Accepted,
it comes in entered now (`entered_at`), so over a full level's limit it's
last on the waiting list, and joins the draft timetable as a level change
does; the late entry fee goes on the invoice as a line "Late entry: …".
Turned down, it stays out, with the reason; a turn-down ends that request
only. The same person can ask again, at the same or another level, as a new
request with a thread of its own (a club's member through the same copy,
`AskToEnterLate`; a gymnast from their request's page, **Ask again**,
`AskAgainOnOwn`); the one turned down stays in the list, and the new one's
row says "Asked before for BUCS L4, turned down 11 Nov: level is full". Late
changes were never one-shot: a new change can be asked for after one is
turned down.

**When the club removes the member** (2026-11-16). Late requests and
"removed by the club" were built apart, and now meet. Removing a member,
taking them out of the competition (their entries) or deleting the club
closes every late request still open on the entries concerned
(`withdrawLate`, from `keepEntries`): one the organiser has is **Withdrawn
by the club** (`store.LateWithdrawn`, state "Withdrawn by the club",
stopped), kept in the organiser's list with no fee, its thread closed with
"Withdrawn: UCD removed Ann Ryan", and its row saying "Withdrawn: UCD
removed Ann Ryan on 12 Nov (by Club admin); no fee." (the link that did it);
the history has a line too. A request still waiting for the club to send is
dropped, so the next **Send new and changed** doesn't send it. A late
entry's copy (asked, never in) goes, rather than becoming a live or a
removed-by-the-club entry; the withdrawn request stays, as `dropEntryRows`
leaves withdrawn requests and their threads alone. The asker and the club
read the same state on their pages. **Accept** is refused ("That entry is
out of the competition, or its member has been removed by their club…") for
an entry removed by the organiser or the club, or a member who has gone
(`ErrLateGone`). A request accepted before the club removed the entry keeps
its fee, since the change was accepted: its invoice line says "(accepted;
the club removed the entry afterwards)".

**Who sends** (2026-11-11). A club's member's late change or late entry
goes straight to the organiser only where the club lets its members ask
themselves (the club's Settings, **Who sends**: four ticks, all off until
turned on, migration 55: **Members can send their own entries**, **Members
can send changes to their entries**, **Members can ask for late changes**,
**Members can ask to enter late**). Otherwise it's kept as the member's
request (`LateClub`), "Not sent yet … Your club's competition secretary
sends it to the organiser.", out of the organiser's list, counted on the
club's page ("1 late request to send"), and goes with the comp sec's **Send
new and changed** (`SendLateRequests`). The comp sec asking for a member
sends at once. A member's own entry or change goes on saving where its tick
is on ("Entry saved and sent to …"). Whatever goes because of a tick is in
the club's history under the member's name, "(sent themselves)". The
organiser can override all four for their competition (Settings, **Club
members**: "Clubs send their members' entries: members can't send their
own"; `clubs_send`, decided in one place, `memberSends`): the club's page
for it and its Settings say so. A club member can still enter that
competition on their own through its individual link, as before: not
blocked. The comp sec, writing on a thread, is named "UCD competition
secretary" (or a role's holder); emails telling of a reply quote "Your
request". A member ("Ask for a late change" under each event), their
comp sec (on the club page's row) or an individual (on their entry) fills
in the entry form as it should be, with a note; the entry stays as it is
until decided, and a new request replaces one still waiting.

**Coach sign-off.** Every request reaches the organiser at once, signed off
or not. Where entries need a coach's sign-off, each row shows it in the
app's words (`signoffLine`: Waiting for sign-off; Signed off by Ann, read
live, so it changes as soon as the coach signs; a coach not approved has
the asterisk and counts as not signed off). The coach signs it off on
their coach page under "Late requests to sign off" (an individual's coach
through the sign-off link), seeing the card, approved where the
competition approves coaches. The organiser can tick **A late request
can't be accepted until a coach has signed it off** (the setting
`signoff_first`, renamed 2026-11-11; before, it held requests back from
the organiser): then Accept is greyed out with "It can't be accepted until
a coach signs it off: you can reply, or turn it down.", and a posted
accept is refused with that. Accepting carries the
request's sign-off onto the entry (both copies); one not signed off leaves
the entry needing sign-off, which the coach can give though sign-offs have
closed ([above](#when-entries-changes-and-sign-offs-close)). The checks say
which. **Ask for these to be
signed off again** (a removed coach's, below) reaches late requests the
coach signed too: each waits for another sign-off, with the reason on its
row, and accepting it doesn't bring the removed coach's sign-off back. A
member whose club doesn't let them send late requests, asking again while
theirs has gone to the organiser, can't replace it (`ErrLateSent`): the
page shows it and its thread and lets them answer; the comp sec changes it,
which replaces it. An accepted change of a pair's partner clears the
"may need a new partner" flag and the old partner's link
(`AcceptLateChange`); "has room" on a request counts only entries that
take a place, not those let in over the limit.

Each waiting request shows the organiser whether it can be fitted in
(`lateChecks`): the new card's problems; whether the new level is full,
and their place on its waiting list if so; and in the draft timetable,
the flight of the new level they'd join (the one with fewest entries, at
the end of its running order; `Schedule.PlaceChange`), how much later it
finishes, how many later flights move, and anything it would break (a
clash, a day running over). **Accept** (with an optional note) replaces
the entry on the competition's copy and the club's, needing checking and
signing off again; a level change joins the new level's waiting list if
it's full, or moves into that flight in the draft timetable, to publish;
and the fee goes on the club's or individual's invoice. **Not accepted**
(now **Turn down**) needs a reason, which whoever asked sees. Both show on
their pages, and notifications (cards) tell them.

**Replies.** Each request carries a thread (migration 54): a message to the
organiser of its own (a `concerns` row marked `late`, kept out of the
messages and concerns and the asker's sent messages), from whoever asked
(the member, the comp sec as the club, or the gymnast). Before deciding,
the organiser can **Reply** ("Can be entered if signed off by Friday"); the
asker sees it on the request's page (the late request page, linked as "Open
the request" from the status line on their pages) and answers with **Reply
to the organiser**. A club member's request is seen and answered by both
the member and the comp sec, each named on the other's. Whoever's thread it
is hears of a reply, and of the decision, by push or email as with message
replies (`tellSender`). Accepting or turning down closes the thread with
the note or reason; after that nothing can be added. Who sees and replies
follows who decides requests: the organiser's and everything links; the
narrower helper links can't open the page or post to it.

The asker's status line is a chip then a sentence: **Asked** (no sign-off
needed), **Waiting for sign-off**, **Signed off**, **Accepted** or **Turned
down**, e.g. "Late entry in BUCS L3, asked 10 Mar, 12:00: waiting for the
organiser, who can't accept it until a coach signs it off."

# Limits and waiting lists

On the Settings page, **Limits and waiting lists** sets how many
entries each event takes (empty: no limit), showing how many have entered
(roadmap 2026-10-08). Once an event is full, later entries wait, in the
order they first came in (`entered_at`: kept when an entry is sent or
changed again, reset if its level changes, so switching from a quiet
level doesn't jump the queue, and an entry the organiser let in over one
event's limit isn't let in over another's: `let_in` is cleared wherever
`entered_at` is reset for a new level, in `ReplaceIndividualEntry`, `Send`
and `AcceptLateChange`). `Store.Entries` marks each entry's place
(`Waiting`, from `markWaiting`); withdrawn entries take no place. A waiting
entry isn't counted, charged, printed, exported or timetabled (`live`,
`splitWaiting`). When one is withdrawn or removed, or the limit is raised,
the next moves up by itself; **Let in** takes one in over the limit
without moving anyone else. The dashboard shows "88 of 90 places" beside a
limited event and a **Waiting lists** box; the comp sec sees "Sent ·
waiting list, 3rd", and a member or individual "On the waiting list for
BUCS L1: 3rd". Notifications (cards) say when an entry goes on or comes
off a waiting list (BUCS L3: "in, off the waiting list", or "on the waiting
list (1st)"), whoever's action does it: every action that changes who is
live at a limited event opens the notification window first
(`notifier.moving`, or `changing` with `watching` for the organiser's own):
a gymnast's or a club's withdrawal (`WithdrawMemberEntry`, from the member
or the comp sec; `WithdrawIndividualEntry`), a gymnast putting one back
(`RestoreIndividualEntry`, which goes to the back), a club sending
(`Send`, which can change levels or take back entries), taking a member out
of a competition, removing a member, deleting a club (each competition it
was in), an individual changing their entry's level, and the organiser's
removing, holding, restoring, letting in, raising or lowering limits, and
accepting a late change. The person moved in, their comp sec and their
coach are told as for any change to a card, once, after the grace period; a
withdrawal put back within it tells no one. A gymnast's own withdrawing, or
putting it back, isn't told to them as "removed" or "back in". With limits
set, each entry let in this way is also added to the history as "Waiting
list: Ann Ryan · BUCS L3: in off the waiting list, a place came free"
(`Store.CameOffWaitingList`), and for a week after, their own page (a
member's, an individual's) says "Was on the waiting list; a place came free
on 12 Feb." (`waitingText`). New limits that
let entries in from a waiting list, or move entries in onto one, ask first
on **Before you change it** (`askBefore`, `views.AskFirst`), naming each
(`store.WithLimits` works out the places the new limits would give); the
notice after saving says what they did ("Let 13 entries in from the
waiting lists.").

Every page says where an entry stands in the same order (`stateOf` in
`web/entrystate.go`), the comp sec's: removed, on hold, not sent, on a
waiting list (unless changed since), changed since sent, checked, sent;
and "not sent, not in the competition" for an entry never sent once new
entries have closed.
Each page words it for its reader. So a checked entry on a waiting list
reads as waiting everywhere: a member's status line says "Sent by your
club", not "checked by the organiser". The demo limits
BUCS L1 to 12 and DMT Advanced to 17.

The public individual link takes at most 20 entries an hour from one
address (`enterLimiter`, asking to enter late included; a form with
mistakes uses none up); the 21st gets "Too many entries" (429). The
competition's 2,000 entries are the only other cap.

# Entry fees

**Fees** (under Entries in the menu, for the organiser and co-organisers;
roadmap 2026-10-08) sets what's charged: euro or sterling, an amount per
entry for each discipline offered (a synchro pair is one entry), an
optional fee once per club, and how to pay (printed on every invoice).
Removed, held and withdrawn entries aren't charged (`Fees.Invoice`), but for
an entry its club removes after entries have closed (2026-11-11): **Still
charge its entry fee** keeps its per-entry fee on the club's invoice ("Ann
Ryan · BUCS L3 (removed after entries closed)"), and **A fee for removing
it** charges an amount once for each, on a line of its own ("Removed after
entries closed: Ann Ryan · BUCS L3"; `Fees.RemovedLines`). Both are off
until set; the club fee isn't affected, removal before the close is never
charged, and whether it was after the close is kept on the entry when it's
removed. The club's ask before removing a member says what it will cost
("Their 2 entries at ISTO 2027 were sent and entries have closed: the
organiser charges €25 for each."). The
page lists each club, and each individual's entry, with entries, due, paid
and balance (the Paid chip once settled), and totals; the organiser records
each payment (**Record a payment**, opening the amount and note, with who
recorded it) and can remove one made by mistake (asked first, at the top of
Fees: it's typed again to put it back). An amount is whole and
cents, in digits ("12.50" or "12,50"; "1,000" is refused rather than read as
1, and so is "1e3"), a fee
up to 1,000 and a payment up to 100,000 (a club's whole bill) (`ParseMoney`, `ParsePayment`),
and a refund shows on the invoice as "Refunded … +€X". Each has an **invoice** to print: a line per entry and the club
fee, payments, what's left and how to pay. A club's comp sec sees "Fees:
€49 · €25 paid · €24 to pay" on each competition, with the invoice; an
individual on their entry. No money goes through the tools. The demo
charges €12 an entry (€15 synchro, €10 tumbling and DMT) and €25 a club,
with some clubs paid and some part paid.
