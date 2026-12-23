---
type: Feature
title: Messages and notifications
description: Messages to and from the organiser, and the phone notifications and emails that tell people about changes.
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

**On this page**

- [Messages to the organiser](#messages-to-the-organiser)
- [Messages from the organisers' desk](#messages-from-the-organisers-desk)
- [Notifications](#notifications)

# Messages to the organiser

People at a competition can tell its organiser something from their own
pages: a question, or something to put right. It's separate from
[feedback about the app](site-feedback.md#feedback-about-the-app), which goes to the people
who make the app; each says so.

**Where.** A **Tell the organiser** row (`tellOrganiser` in
`views/my.templ`, one line with a **Write** button opening the form, like
a setting) at the bottom of a person's or club's page for the competition:
a member's page for it and My competition; the comp sec's Entries for it;
each competition on a coach's Entries; an individual's page for it (an
entry's link opens that page) and My competition. Not on home pages that
list competitions, the club link's page (whose sender isn't known), or any
admin page.

**Who reads them.** Only the organiser's and the co-organisers'
(everything) links see a message, its replies, the organiser's note on
resolving it and any count of it, because only they can resolve concerns.
The helper links (card checking, chairs of judges, timetable)
see the concerns helpers flagged, never the messages: they share a table
(`concerns`, [ADR 0009](../../../docs/adr/0009-helper-links.md)), but
`concernViews` in `web/access.go` leaves messages out unless the link may
resolve.

**Named, never typed.** The form says who it's from, as the organiser will
see it, worked out from the link (`teller` in `web/tellpages.go`): "Ann
Ryan, a member of UCD", "Cara Byrne, a coach at UCD", "Club admin, UCD"
or, from a club link with a role, "Mary (Treasurer), UCD" ([club
roles](links.md#club-roles-and-links)), or "Bea Byrne, entered on their
own". A club's messages are the club's (sent as `club:<id>`): every club
link that can talk to the organiser sees them and adds to them, and each
says who of the club sent it or added to it ("Mary (Team manager), UCD
added"; on the club's page "Mary (Team manager) added"). The name and the club's name are kept
as they were when it was sent. **About** is a list to tick, any number,
of their entries the competition has (sent): a member's or individual's own
(a synchro pair's too; an individual's in every discipline), a comp sec's
club's, or a coach's gymnasts' (those the coach sees); none ticked is the
competition generally. A comp sec's and coach's are grouped by event, each
with a whole-event choice ("BUCS L3 · all 8"), which greys out the entries
it covers (`static/js/tell.js`; without it the server drops them); past 8
entries the list has a search box (a gymnast or event, ignoring case and
accents). Posting an entry that isn't theirs, an event they've no entries
in, or (a member or individual) a whole event is a 404. The words are
required, up to 1,000 characters.

**Where it goes.** `POST {their page}/organiser` (one handler for every
kind of link, through `whose`) keeps it in `concerns` with the sender's
role, club and record (migration 48) and what it's about (`entries`,
`events`, migration 49), and comes back to the page it was sent from
saying "Sent to the organiser of Student Open, with your name." It shows on
the organiser's dashboard with the concerns, each entry linked ("all of
UCD's BUCS L3" for an event). Each sender can send 10 a competition in 24
hours (`MaxMessagesPerDay`); past that the page says so and suggests
speaking to the organiser.

**A thread, both ways** (migration 49, `web/replies.go`). On the
dashboard, a message from someone shows **Waiting for you** while the last
word is theirs (or **Replied**), who said it was received, and the thread
after it. The organiser and co-organisers can:

- **Received**: tells the sender they have it (once; a reply says so too).
- **Reply**: words the sender sees on their page.
- **Resolve**: with, optionally, a reply the sender sees and a note for
  themselves that only organisers see ("your note: …").

Each is in the history ("Said a message was received", "Replied to a
message", "Replied to a message and resolved it"). The sender is told of
each by push or email if they've asked to hear about changes on that page
(`tellSender`, the background sender; "The organiser of Student Open has
your message", "Reply from the organiser of …", with their message quoted),
and the notice says whether they were.

The sender sees their messages under **Your messages to the organiser** (a
line saying how many, and how many replied to) beneath the form: each with
its state (**Sent**, **Received**, **Resolved**), when, what about, and the
thread. **Add to this** (`POST {their page}/organiser/{message}`) adds
their words to the thread, only to their own (anyone else's is a 404); more
from them opens a resolved message again, waiting for the organiser. A
thread takes 50 additions (`MaxPosts`). With messages off, they still see
what they sent, without adding. A concern flagged from an admin link has no
sender, so no Received, replies or thread: only Resolve, with a note.

**The organiser's switch.** On Settings, under **Messages to you**, a
**Tell the organiser** line says whether members, coaches, comp secs and
gymnasts can send messages, with a button to stop them or let them again
(`POST /messages`, the organiser's and everything links). It's on for every
competition (migration 48 made the column the old Feedback button used,
`competitions.feedback`, into `competitions.messages`, on for all). Off,
the forms go and anything posted is refused; those sent stay on the
dashboard.

**Saying which is which.** The form ends: "Something wrong with the app
itself? Use **Feedback** at the right edge of the screen: that goes to the
people who make the app, not the organiser." On a page with the form, the
Feedback tab's panel says "This doesn't go to the competition's organiser:
for them, use **Tell the organiser** on this page" (on other competition
pages, without the pointer).

# Messages from the organisers' desk

Built 2026-10-09. **Desk messages** (a button on the entries page, a link at
the top of the On the day page, and `/desk` under the admin link) lets the
organiser, a co-organiser ("everything"), a chair of judges or a timetable
link send a message straight away, with no grace wait, or ask people to come to the
organisers' desk. Cards links can't use it.

**To** is one of: **everyone** (every club, coach, gymnast and official: see
[below](#a-message-to-everyone)); a **club**, chosen to start with (a select of the clubs entered: its comp sec,
coaches and members); **a flight** (a select of the published flights,
grouped by day and area, with **Its gymnasts** and **Its officials** to
tick, either or both: the gymnasts in it, with a synchro pair's partner,
and the people holding a seat on its panel); **all officials**; **one panel's officials** on a day (the people
holding a seat on that area's flights that day); or **people I pick** (a
list of every gymnast and official, searchable by name and filterable by club with
the shared search and filters, `id="desk-people"`; it sits inside the form, so
Enter in the search doesn't send the message, Clear is a plain button, and a
person hidden by the search stays ticked and is still sent;
[lists of people](../../architecture/rendering.md#lists-of-people-search-and-filters)). The **Message** is up to 500
characters, and **Ask them to come to the organisers' desk** starts it with
"Please come to the organisers' desk." (the message can then be empty). The
form is resolved to person keys (members `m:<id>`, individuals by person
`i:...`, organiser-added officials `o:<id>`) and, for a club, the club's
id; nothing is sent if there is no one to send it to.

<a id="a-message-to-everyone"></a>**Everyone** (listed first, but not
chosen to start with) reaches everyone that a message to each club entered,
to all officials and to each gymnast on their own would reach, each address
told once; its audience is "Everyone". It asks first, on the page ([Asking
first](../../architecture/ui.md#asking-first)), saying how many: "It goes to 25
clubs and 6 gymnasts on their own.", with what was typed kept in the form; the
button reads **Send to everyone**, with that beside it. With no one entered or
offered to officiate it is greyed out. Only with Everyone is there **Show it
on the venue screen too**, as other messages may be about one person: the
same words go up as an [announcement](the-day.md#the-venue-screen) for 15 minutes (the
first length the announcement form offers). If they're more than an
announcement takes (160 characters) the page says so before asking, keeping
what was typed, and nothing is sent or shown.

**Who it's for** (2026-12-22): a message to chosen people, or to a flight,
reaches their comp sec and coach too. On a page about others (a club's
competition page, a coach's page) it starts "**For Ann Ryan:**", or the first
few of those it was sent to, and so do the comp sec's and coach's emails and
pushes, so "Please come to the organisers' desk" isn't taken as for the whole
club. A person's own page, and a message to the whole club, has no "For".

**Who is told** (`notifier.tellDesk`, in `desk.go`): every confirmed
subscription (push, and confirmed emails; any topic, since it is urgent) that
covers someone it was sent to: a member's own; an individual's, if their key
is in it; the comp sec's, if the message is for their club or any of its
members, or its **staff**; a coach's, if it is for their club or its staff, or
any member who chose them. A message's **staff** is a list of club ids whose
comp sec and coaches (every coach of the club, whoever they coach) hear it,
without the club's members (the On the day [Notify](the-day.md#on-the-day-flights-started-and-finished)
button's **Their club**; the desk form itself doesn't use it).
Each address is told once, however many pages it was given on. Email has the
subject "Message from the organisers of *Competition*" (or "Please come to the
organisers' desk · *Competition*"), the text, how to find their page (open
it from the link they saved; Competitions lists the links saved in that
browser) and the off link; push has the competition's name as the title,
the text as the body and Competitions as the link. A push service that says the phone is gone
drops it. A mailer that is off simply sends none.

**Sent in the background** (built 2026-10-15; kept in the database since
2026-11-13): the request works out who is told, one delivery per address,
keeps them in the `deliveries` table (migration 58, `store/deliveries.go`)
as the message's round, and answers at once: "Sent to UCD. Sending to 214
people: 180 by email, 34 by push. Everyone sees it on their own page." (or
"No one it reaches has asked to hear by push or email."). If who to tell
can't be read or kept (a busy database, say), it says "Telling people by push
or email failed, so nobody was pushed or emailed." instead; the message is
still saved and on people's pages. The sender's four workers
(`web/sender.go`) take deliveries from the table, emails no faster than
`MAIL_PER_SECOND` (default 14, Amazon SES's production rate;
[deploy](../../operations/deploy.md#notifications)); pushes aren't capped.
Each email has 30 seconds, from dialling the mail server to its last answer,
and each push 15. A failure that may pass (no answer in time, the server
can't be reached, the mail server's "try later" 4xx answers, a push
service's 429 or 5xx) is tried again after 1, 2, 5, 10, 15 and 30 minutes:
seven tries over about an hour. One that won't pass (the address refused, a
push service's other 4xx, a phone that's gone, email not set up) fails at
once. Each failure is logged (the competition's id, the try and the error,
never the address's token or a page path). Change notifications, replies,
feedback and the confirmation email go through the same table. Under each
message the desk page shows "told 34 by push, 178 by email", then "· still
sending to 2" while any are waiting or being tried again, and "· 2 failed"
for those that couldn't be told (a gone phone counts as failed); reloading
the page updates it. The counts come from the table: what went is counted on
the message's round (`delivery_rounds`, kept with the message), so they
survive a restart; messages sent before 2026-11-13 keep the counts stored
with them (migration 41). A delivery sent is deleted at once (it holds
names); one that failed is kept, without its text, for 7 days. When the app
stops it lets what's being sent finish, for up to 20 seconds, and sends the
rest when it next starts; one cut off part way may be sent twice.

**On recipients' pages** (up to the latest 10, newest first, with when it was
sent and, within the last day, how long ago, e.g. "Sat 27 Feb, 10:42 · 12
min ago", as there's no read status; in a "Messages from the organisers"
box): My competition, the member's
competition section, the individual's entry page, the club page's competition
box and the coach page's competition box. A message shows on a page if its
people include that person (on a club or coach page: any of the club's
members, or the coach's members) or its clubs include their club, so people
who haven't asked to be notified still see it when they look. A message to a
club's staff shows only on that club's page and its coaches' pages
(`DeskMessage.Reaches` takes people, clubs and staff clubs), not on its
members' pages.

Messages are kept in `desk_messages` (the text, whether it asks them to come,
the audience in words such as "UCD" or "3 people", its person keys and club
ids as JSON, who sent it, when, and how many addresses were pushed and
emailed; the club ids of its staff as JSON, added in migration 29; how many
failed, added in migration 41); a competition keeps up to 500. The page lists them, latest first.
Each is in the history: "Sent a message to UCD", "Called Panel 2's officials,
Saturday to the desk".

# Notifications

Members (each competition on their page, and "My competition"),
individuals (their entry), comp secs (each competition on the club page)
and coaches (each competition on theirs) have **Tell me about changes**:
**On this phone** (push), and where the server can send email, an email
with the tick box "I'm 18 or over, or this is a parent's email"; each says
what about: **when or where** they (or their
gymnasts) compete, **officiating**, and **cards** (checked, a note from the
organiser, removed or on hold). A member and an individual hear about
themselves, a comp sec about every member of the club, a coach about the
members they coach. It's per competition, and deleted with it. An
individual's belongs to them, not the entry they asked on, so withdrawing
that entry leaves them hearing about their others (migration 35 moved those
made before).

- An email is sent a link to confirm it first; nothing else is sent until
  it's tapped (a button, so link checkers don't). The confirmation goes
  through the background sender like any other email (since 2026-11-13),
  within the cap; the form says "We've emailed ..." once it's kept to send,
  and "The email couldn't be sent" only if it couldn't be kept. At most 10
  confirmation emails an hour from one address, and 50 a day for one
  competition (kept in memory, so a restart forgets them). The email names no competition or
  club, as it goes to any address typed in: it says "a competition on
  tariff.pardy.ie", and the page its link opens names the competition.
- Before the organiser publishes or unpublishes the timetable, checks a
  card or changes its note, or removes, holds or restores an entry, or
  anyone does what moves an entry on or off a waiting list (see Limits and
  waiting lists: a withdrawal, a club sending or removing, a limit), what's
  live is kept as a **baseline** (unless changes are already waiting), due
  **10 minutes** later. The dashboard says when, with **Notify now**; **No
  wait on the competition's days** (Settings page) makes them due at
  once on those days.
- Every half minute the server compares each due baseline with what's live
  (`changes`): each entry's flight, area and warm-up time, each person's
  duties, and each card. Running orders, and anything changed and put back,
  tell no one. Each address gets **one email** for all of it, grouped by
  gymnast (the email says "There are changes at Student Open you asked to
  hear about", as not all are the organiser's; "Ann Ryan" then "- BUCS L5 Women · flight 2 of 3: now warm-up
  Saturday 10:20, Panel 2 (was Saturday 09:40, Panel 1)"), saying to open
  their page from the link they saved, with a link to Competitions
  (`/competitions`, which lists the links saved in that browser), and a
  link to stop the emails (also as one-click `List-Unsubscribe`), which
  stops every email to that address for the competition. No email
  or push links to the person's page itself, and no notification keeps its
  path: it holds their secret link (ADR 0004; migration 33 cleared those
  kept before 2026-10-15). The emails and pushes go through the same
  background sender as [desk messages](#messages-from-the-organisers-desk),
  sharing its table, its four workers, its retries and its cap on emails a
  second. A competition's changes are cleared only in the transaction that
  keeps that round's deliveries (`store.ToldChanges`): if working them out
  fails (a busy database, say), nothing is cleared and the next half-minute
  tries again; if the app stops after, the deliveries are still in the table
  and sent when it starts. Nobody is told twice and nobody is forgotten.
- Under the Notify now line, the dashboard (for the links that can use Notify
  now) says how the latest round went: "Your last changes went out Sat 14
  Mar, 14:42: 30 sent · still sending to 2", and "3 couldn't be sent", which
  opens who (whose subscription it was and how, e.g. "Ann Ryan, by email",
  "UCD's comp sec, by push"; never the address) and why in plain words ("the
  address was refused", "tried 7 times: the mail server didn't answer in
  time", "their phone no longer takes notifications from this site"). A
  round's counts are kept 7 days.
- Emails are sent quoted-printable, so a paragraph typed as one long line
  never makes a line longer than SMTP's 998 bytes; a name in `MAIL_FROM` and
  the subject may have accents.

Email goes by SMTP when `SMTP_HOST` and `MAIL_FROM` are set
([deploy](../../operations/deploy.md#notifications)); without them only push
is offered.

**Push** (ADR 0008 Decision 3) needs nothing set up. `static/js/push.js`
registers the service worker (`/sw.js`, the site's whole scope), asks to
show notifications and subscribes with the app's VAPID public key, made on
first use and kept in the `settings` table; the page keeps the browser's
endpoint and keys (up to 5 phones a person a competition) and lists them,
"This phone" for the one in hand, each with **Turn off**. Only push
services' addresses are taken (Google, Mozilla, Apple, Microsoft), so the
server posts nowhere else. A batch's push says the one change, or "3
changes for Ann Ryan and Bea Kelly. Tap to see them.", and opens
Competitions; it's encrypted for the browser (RFC 8291, `aes128gcm`) and signed
(RFC 8292, ES256), on the standard library. A push too long for one message
(about 4 KB) has its text trimmed to fit, ending "…". A push service
answering 404 or 410, or keys no browser can have made, drops the phone; any
other failure leaves it (tried again or counted as failed, as above). On an iPhone or iPad, push works only from the home
screen (iOS 16.4+): the page says to add it first (Share, Add to Home
Screen); the web manifest has no `start_url`, so the home screen opens the
person's own page.
