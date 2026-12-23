---
type: Feature
title: Competition entries
description: What organisers, club competition secretaries, members, coaches and gymnasts entering on their own see, from entering a competition to the day itself — entries and their problems, fees, limits, late changes, officials, the timetable and rota, helpers' links, notifications, one link for several roles, and on the day check-in, who's up, desk messages and the venue screen.
tags: [feature, competitions, clubs, coaches]
generated: { by: claude-code/cli, at: 2026-10-06T11:00:00Z }
sources:
  - id: adr-0004
    resource: ../../docs/adr/0004-server-storage-secret-links.md
    title: ADR 0004 — Server storage with secret links, no accounts
    author: human:jackpardy
---

**Live on tariff.pardy.ie since 2026-10-06**, at `/competitions`; the
routine tools link to it (Competitions and clubs). This is card collection, the first item on
the [roadmap](../roadmap.md). Storage, links, clubs, video proof and coach
sign-off are decided in ADR 0004.[^adr-0004]

It's built from storage (`store`), checking (`competitions`), and the pages:
the routes, an entry's card and the entry form (`comppages.go`); creating a
competition and its settings (`compsettings.go`); the organiser's dashboard
and each entry (`dashboardpages.go`); individual entry and sign-off
(`individualpages.go`); clubs, members and sending (`clubpages.go`); and
coaches (`coachpages.go`), with shared helpers in `helpers.go`
([routes](../architecture/http-routes.md#competition-pages)). Their views
are `views/competitions.templ` (the layout and shared parts),
`dashboard.templ`, `entry.templ`, `cards.templ` and `partner.templ`.
`/competitions` lists the links a browser has. The pages are on only where
`DATA_DIR` is set ([competition storage](../operations/deploy.md#competition-storage)).

**Contents**

- [The organiser (competition admin link)](#the-organiser-competition-admin-link)
    - [The menu and the Settings page (roadmap 2026-10-14)](#the-menu-and-the-settings-page-roadmap-2026-10-14)
    - [All people (roadmap 2026-10-14)](#all-people-roadmap-2026-10-14)
    - [Helpers' links, history and concerns (ADR 0009)](#helpers-links-history-and-concerns-adr-0009)
    - [Messages to the organiser (ready for the dry run)](#messages-to-the-organiser)
    - [Feedback about the app (ready for the dry run)](#feedback-about-the-app)
    - [When entries, changes and sign-offs close](#when-entries-changes-and-sign-offs-close)
    - [Late changes](#late-changes) (late requests: late entries too)
    - [Limits and waiting lists](#limits-and-waiting-lists)
    - [Entry fees](#entry-fees)
    - [A new level from the new-competition form](#a-new-level-from-the-new-competition-form)
    - [Going live](#going-live)
    - [Dashboard](#dashboard)
    - [One entry](#one-entry)
        - [Removed by the club](#removed-by-the-club)
    - [Printing and export](#printing-and-export)
    - [Removing and holding entries](#removing-and-holding-entries)
    - [Video proof](#video-proof)
- [Events and synchro (ADR 0005, step 2)](#events-and-synchro-adr-0005-step-2)
- [Searching lists of people (roadmap item 6)](#searching-lists-of-people-roadmap-item-6)
- [Officials (ADR 0005, step 3)](#officials-adr-0005-step-3)
- [Officials rota (ADR 0005, step 5)](#officials-rota-adr-0005-step-5)
- [Timetable (ADR 0005, step 4)](#timetable-adr-0005-step-4)
    - [What if there's a delay](#what-if-theres-a-delay)
    - [What if an official has to leave](#what-if-an-official-has-to-leave)
    - [On the day: flights started and finished](#on-the-day-flights-started-and-finished)
    - [The venue screen](#the-venue-screen)
    - [Messages from the organisers' desk](#messages-from-the-organisers-desk)
    - [Simulation (ADR 0005, step 6)](#simulation-adr-0005-step-6)
- [Coaches (coach link)](#coaches-coach-link)
- [The club's comp sec (club admin link)](#the-clubs-comp-sec-club-admin-link)
    - [Club roles and links (ADR 0015)](#club-roles-and-links-adr-0015)
- [A member (personal link)](#a-member-personal-link)
- [One link, several roles (ADR 0010)](#one-link-several-roles-adr-0010)
    - [Entering on your own: one page](#entering-on-your-own-one-page)
- [My competition (roadmap: competitions 5)](#my-competition-roadmap-competitions-5)
    - [Personal and club timetables](#personal-and-club-timetables)
- [Notifications (ADR 0008)](#notifications-adr-0008)
    - [Offline](#offline)
- [Built from](#built-from)

# The organiser (competition admin link)

The tariff sheet is only one of the organiser's views: the printable one. The
organiser's first need is an **overview of every entry with its problems**.

## The menu and the Settings page (roadmap 2026-10-14)

Every page of the organiser's section has a **menu** under its title (the
shared `pageMenu` in `views/menu.templ`, built by `orgMenu` in
`web/menus.go`): **Entries** (Entries, People, Late requests, Coaches when coaches are
approved, Fees), **Timetable** (Timetable, Officials, Simulate, and once the
timetable is planned the two "what if" pages), **On the day** (once the
timetable is published: On the day, Desk messages, Venue screen) and
**Settings** (Settings, History). Late requests and Coaches show a count of
what waits; the menu works that out on every page. It shows only what the
admin link may open (ADR 0009): a cards link sees Entries (with People); a
chair of judges adds the day's pages, and finds the printed sheets in the
entries page's **Print** menu; the timetable team adds Timetable and Officials. The
menu is left off printouts, the CSV, invoices, cards and the venue screen. The
bar scrolls sideways on a phone if it must; there a section's badge is only
its number, so the four sections fit at 375px.

**Settings** (`GET /competitions/admin/{token}/settings`, in `web/settingspages.go`)
holds what used to fold away on the entries page, in groups with a list of
jump links at the top: Links (helpers' links for the organiser, the club
link, the link for entering on their own), Entries and deadlines, Limits and waiting
lists, Events and levels (trampoline levels, other events, order of levels, men and women), Sign-off
and coaches, Video, Going live, Telling people about changes (when people
can ask to hear), Entering on their own, Messages to you, and Admin link and deleting (the
organiser only). Each setting is a row saying how it's set, with **Change**
opening its form (`changeLine`, rendering.md "Settings and forms on a
page"); replacing the admin link and deleting each open a step before they
act, and **Make a link** opens the helpers' link form (a name names one link,
so reloading the page that shows a new link makes no other; removing one asks
first). A co-organiser's link
opens it without the links box, replacing the admin link or deleting. Each
form posts to its own route, which comes back to the Settings page with a
notice (moving a level comes back to `#level-order`, which opens its row); the history records them as
before. While the competition is private the entries page puts the **Go live
now** box first (under the admin link just after it's made), saying **Private:
nobody can enter yet**, when it goes live if a time is set, or, with entries
already made, **Paused: nobody can send or change entries**.

## All people (roadmap 2026-10-14)

**People** (under Entries in the menu; `GET /competitions/admin/{token}/people`,
`web/peoplepages.go`) lists everyone at the competition once, by name, under a
count ("441 people"). A person is one **person key**, whatever they do: a
member is `m:<member id>` whether they compete, judge or both; a gymnast
entering on their own is `i:<id>` for the person, kept on each entry (entries
from before [one link a person](#one-link-several-roles-adr-0010) keep
`i:<lower-cased name>`); a synchro partner nobody has
linked is `p:<entry id>`; an official the organiser added is `o:<official
id>`; a club's coach is `c:<coach id>`, the coach who signed the entry off
or else the member's coach, so renaming them or a sign-off typed
differently is still them (keys saved under the old `c:<club id>:<name>`
moved at migration 34); a coach an individual named, who has no record, is
`c::<lower-cased name>`. Keys are made and read only in
`store/personkey.go`. The list is built from the live entries (not withdrawn, not
on the waiting list), the officials and the coaches (those entries name, those a
club sent and those an individual named), so a coach with no entries yet is
there too. Keys of one person (a member who is a coach too, or who also
enters on their own) are one row and one page, with all their roles
([one link, several roles](#one-link-several-roles-adr-0010)); the page is at
the first key found, and another of their keys redirects to it.

Each row has the name (a link), the club ("On their own" for someone entering
without a club, nothing for an official with no club) and **what they do**: the
events they compete in ("Trampoline BUCS L7, Synchro BUCS L6/L7"), what they
offered ("Judge, Chair, Recorder, Marshal") and "coaches 6" (the gymnasts
they coach). The list can be searched by name and filtered by club and by what
they do (gymnast, official, coach; judging, chairing, recording or marshalling
makes an official), from the same pieces as the Officials list
([lists of people](../architecture/rendering.md#lists-of-people-search-and-filters)).
Its rows carry the shared row attributes, with the roles from `dirPerson.roles`
as the "does" values; the list is `id="people"`.

Each name opens `GET /competitions/admin/{token}/people/{key}`. The key is
escaped as one path segment (`url.PathEscape`, which leaves the colons and
escapes a slash, a question mark, a percent sign and a hash in a name); Go's
mux matches the escaped path and gives the handler the key unescaped. An
unknown key is a 404 ("Person not found"). The page is read-only and is the
person's own **My competition** page (`views.MyCompetition`) built by the
same code (`dayOf` in `web/mypages.go`, which the member's page and this one
both call), with the parts that are only for the person left out (notify, the
calendar, "I'm here for the rest", the score sheets link) and these added:

- **Who they are**: name, club, and a tag for each role.
- **Entries**: each event with its card status and a link to the entry, who
  coaches it (linking to the coach's page), and once the timetable is
  published their flight, place, rough times and check-in, as a chip (Here,
  Scratched or Not checked in).
- **Officiating**: what they offered and who sent it, which events they may
  judge under the judging rule, with the roles there ("BUCS L7 (execution,
  chair and HD)"), whether they're marked
  qualified where the rule asks, their seats (the published timetable's, or
  the draft's once planned) and whether they're here for their panels.
- **Coaching**: the entries they coach, each gymnast linking to their page,
  and where the competition approves coaches, how the coach stands.
- Scratch warnings (a scratched gymnast still down to officiate or compete),
  and the desk messages that reached them (to them, to their club, and for a
  coach, to the club's coaches and the gymnasts they coach).
- The timetable with them picked out, for anyone competing or on a panel.

Names link there from the dashboard's entry tables (a small "person" link
beside the name, and "partner" for a pair, since the name already opens the
entry), the Officials page's People table (the name) and the Coaches page (the
name). Any admin link that can see the dashboard can open the list and the
pages (`allowed` in `web/access.go`) except the venue screen link.

## Helpers' links, history and concerns (ADR 0009)

On the Settings page the organiser makes **links for helpers**, each
named (who it's for) and of a kind: **checking cards** (see the entries,
mark cards checked with notes, review videos), **marshals** (see
[below](#the-marshals-link); named **Marshals** unless given another name),
**chairs of judges** (run On the day, see the entries, print the chair of
judges, score and marshal sheets and the panel timeline, and send desk
messages), **timetable and officials** (plan, change and publish
them, Notify now, see the entries), **venue screen** (see
[the venue screen](#the-venue-screen); it can open that page and nothing
else, not even the dashboard or flagging a concern) and **everything but
links and deleting** (a co-organiser). Each is a secret link, kept as a hash and
shown once; **Remove** stops it. Up to 20. Every admin route goes through
one gate (`allowed` in `access.go`); pages show only what the link can do,
and say whose link it is.

**History** (`/history`) lists every change made through any admin link,
for the organiser and "everything" links only (it says what was paid and
what feedback was sent, which the narrower links can't see), latest first: when, which link (its name, "Organiser" for the admin link)
and what ("Marked a card checked: Ann Ryan · BUCS L3"); the latest 2,000
are kept. A change that was turned down isn't in it, however the notice
words it (a link with no name, a late change someone else decided first,
something already removed): a handler that refuses says so with
`noteRefused` (or `refuse`, which also redirects with the notice), and any
answer of 400 or more, or a page that only asks first, is left out too. The
club's history, under club links, is kept the same way.

<a id="the-marshals-link"></a>**The marshals' link** (`store.LinkMarshal`)
runs On the day and nothing else: the page and each area's, gymnasts' and
officials' check-in, Started, Warm-up over, Finished and Undo, who's up,
"still officiating" and "still competing", and correcting a flight's times
(and Feedback about the app, which every page has). No entries, people,
sheets, cards, concerns, desk messages (Notify on a row included), telling
everyone, or settings. It has no menu, names are plain text, and opening the
link, or any other page under it, goes to On the day; a change it may not
make is refused. Before the timetable is published it says so. On the day
links to no printed sheet, so the link prints none.

**Concerns:** anyone with an admin link that sees the entries can **flag a concern**, on an entry
or generally (**Flag a concern**, a button opening the form). They share a
list with [messages to the organiser](#messages-to-the-organiser): the
dashboard lists the open ones under a **Messages and concerns** heading with
a count chip (and a tile above the entries, linking down to them), with who
and when, and those resolved closed beneath
(with none open, one line opening to them); the organiser and co-organisers
mark each resolved, with a note of their own (messages also take replies,
below). Up to 2,000 a competition. The demo has helpers' links (printed by
`demo`), three cards checked, two concerns and a member's message, with the
organiser's reply and the member's answer.
The open ones naming an entry also show at the top of **that entry's page**,
under its sign-off, with who, when, the words and the replies, to every link
that sees them on the list, with **Reply** and **Resolve** for those that may,
coming back to the entry; its row on the list is tagged **Concern**. Resolved
ones are one line there.

## Messages to the organiser

People at a competition can tell its organiser something from their own
pages: a question, or something to put right. It's separate from
[feedback about the app](#feedback-about-the-app), which goes to the people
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
(`concerns`, [ADR 0009](../../docs/adr/0009-helper-links.md)), but
`concernViews` in `web/access.go` leaves messages out unless the link may
resolve.

**Named, never typed.** The form says who it's from, as the organiser will
see it, worked out from the link (`teller` in `web/tellpages.go`): "Ann
Ryan, a member of UCD", "Cara Byrne, a coach at UCD", "Club admin, UCD"
or, from a club link with a role, "Mary (Treasurer), UCD" ([club
roles](#club-roles-and-links-adr-0015)), or "Bea Byrne, entered on their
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

## Feedback about the app

Anyone on any page of the app can tell the maintainer what confused them,
at the moment it does. Feedback goes to the **maintainer**, not to each
competition's organiser (messages to the organiser are separate:
[Tell the organiser](#messages-to-the-organiser), and helper links' **Flag a
concern**). Built for the
dry run, it replaced the first version (migration 40), which the organiser
read on a Feedback page of their own; that page, its menu tab and its
Settings switch are gone, and what had been sent moved to the maintainer
(migration 47).

**The button.** A **Feedback** tab sits at the right edge of the screen,
half way down (on a phone a slimmer 20 px, with the page kept 8 px clear of
it, so it covers nothing, such as a card's ✕; 2026-10-22), on every page
drawn with the app's layout: the calculator's
pages (Routine builder, Compare, View, Tariff sheet, Requirements), the
competition and club pages of every link, home pages included, and the pages
before a link (making a competition or a club, joining one). Not the venue
screen, printouts (cards, invoices, the timetable's sheets, score sheets) or
downloads. Being at the edge, it's in reach wherever someone is on a page,
and clear of the bars along the bottom. It opens a short form over the page:
what happened or what they think (required, up to 2,000 characters) and,
optionally, a name or email for a reply (up to 200). Its look is its own
(`static/css/feedback.css`), the same on pages with Bulma and without.
`static/js/feedback.js` sends it without leaving the page and says "Thanks:
your feedback is sent."; without JavaScript the page comes back at
`#feedback-sent`, which shows the thanks.

**Full or Light.** The maintainer chooses what goes with each piece:

- **Full** (to start with, for the demo and the dry run, where everyone has
  been told): as the form opens, before it covers anything, a **picture of
  the screen** (what's in the window, not the whole page, drawn in the
  browser by the vendored modern-screenshot, loaded only then) and a **copy
  of the page** (its HTML with what had been typed, ticked and picked written
  in, without its scripts, gzipped where the browser can), plus every
  detail below. The form says so: "A picture of your screen and a copy of
  this page go with it, to the people who make the app only."
- **Light** (before real entries open): the details, without the dropdowns'
  names, and a picture only when they tick **Include a picture of the
  screen**, which shows it before it's sent, with anything marked
  `data-private` blurred. No copy of the page: Light never stores one, whatever
  the browser sends (`feedbackCapture`).

**What's private** (2026-11-13). Anything marked `data-private` (every link
box, `linkBox`; the email on Hearing about changes; the "your other link" box
when entering) is blurred in the picture in Full as in Light, and the copy of
the page has its input value or its text taken out (`copyPage` in
`feedback.js`, and again in `cleanSnapshot`, which doesn't trust the browser).
As a second net `cleanSnapshot` puts `{token}` for the token of any secret
link path (`/competitions/admin/…`, `/clubs/member/…`, `/site/…` and the
rest of the route table) in any attribute or text, which catches the Copy
button's `data-copy`, the hidden `data-…-link` spans and a link in a hidden
input. A bare token with no path in front of it, in an unmarked input, isn't
known and stays: mark such a field `data-private`. Pictures marked private
(a QR code would encode its link) lose their source in the copy; the app
shows no QR of a secret link today.

The **details** are what the browser says about itself, each bounded: its
window and screen size, user agent and language, whether it thought it had
signal, opened from the home screen, the app version and when the page was
made (a page kept offline is older), how far down they'd scrolled, taps
waiting for signal, the page's last script errors and failed requests (never
an address), the pages opened before in that tab (as patterns), and in Full
which dropdowns were open.

**What's kept** (`store/sitefeedback.go`): `site_feedback` has the words,
the reply-to, the role (Organiser, "Helper link: Chairs (chairs of
judges)", "Club admin, UCD" or "Mary (Treasurer), UCD" from a club's link,
Comp sec (from a competition's club link), Member, Coach, Individual, Synchro partner, An
individual's coach, Calculator, or Without a link, from the link it's posted
under, never from the form), the page as its **route pattern**
(`/clubs/member/{token}/competitions/{id}/day`, only a page the app has;
never the path, which holds the secret link), the competition it was sent
from and its name, the details as JSON and the time. The sender's link token
is taken out of the details and the copy wherever it appears. The picture
and copy are in `site_feedback_captures`, apart, so they can be deleted on
their own: they go by themselves after 90 days (with the rest of what
expires), or all at once from the maintainer's page. The feedback itself,
with its reply-to, role and details, goes after 90 days too (2026-11-13,
`DeleteOldSiteFeedback`, in the same job as the pictures), and each piece has
a **Delete** on the maintainer's page, asking first. The form says "What you
send is kept for 90 days, then deleted." Pictures and copies are left off
(the words still kept) past 500 MB of them or with the disk nearly full. The
app takes 300 pieces a day; an address sends 30 an hour from the pages
without a link and 200 an hour from links' pages (a hall's wifi shares an
address on a competition day), and one link takes 20 a day from anyone
(2026-11-13): the real per-sender limit. These refusals say so and aren't
counted in the app's 300. A picture is up
to 2 MB, a copy 3 MB as sent and 12 MB unzipped. A picture that isn't a
JPEG, PNG or WebP is left off.

**The copy, cleaned.** It's cleaned once, as it arrives (`web/snapshot.go`,
`cleanSnapshot`): no scripts, frames, objects or `<base>`, no `on…`, htmx or
Alpine attributes, no form action, every link going nowhere (`#`), only the
app's own style sheets (at their current version, so a copy from before a
deploy still looks right) and pictures, and a mark where they'd scrolled to.
As it's shown, the app's style sheets go into it (`inlineStyles`), so it
asks for nothing; it's served with a policy that runs nothing, sends no form
and loads nothing from elsewhere (`snapshotPolicy`: `sandbox`, `default-src
'none'`). The maintainer's page itself is sent with a policy that allows
only this site and `data:` pictures (`maintainerPolicy`), which the frame
inherits, and `cleanSnapshot` takes `@import`, `url()` of anything but a
`data:` address and `image-set()` out of a copy's `<style>`. On the
maintainer's page, `static/js/maintainer.js` fetches it as
its section opens into a sandboxed frame (`srcdoc`: the desktop app's
browser refuses a sandboxed frame's own requests), the frame the page's
whole height in a box the size of their window, scrolled to where they were.

**How it works** (`web/feedback.go`): every GET page registered under the
competition routes is noted (`notePage`), and the calculator's pages are
wrapped (`public`); for those, while the button is on, the request gets a
`views.FeedbackForm` and the layout draws it. A page under a link posts to
that link's own `/feedback` route, so the role is the link's; the loader
that finds the page's competition marks it (`feedbackAbout`), and for a
club's, member's, coach's or individual's link the competition is kept only
if they can see it. Any other page posts to `/feedback`.

**The maintainer's page** (`web/maintainerpages.go`) is at `/site/{token}`,
opened with a link made on the server (`tariffCalculator maintainer-link`,
[deploy](../operations/deploy.md#notifications)); making one stops the last
from working, and only its hash is kept. It lists what's not dealt with, or
**All**, newest first: the words, when, role, page, competition, reply-to,
the picture, **The page as they had it** and **Details**, with a **Dealt
with** tick. Above, as settings lines: the button on every page or not shown
anywhere, Full or Light (a setting on this page, kept in the database; Full
until changed, and the owner changes it to Light before real entries open:
[deploy](../operations/deploy.md#notifications)), and the pictures and
copies kept, with **Delete**.
Any other address under `/site/` is a page that isn't there.

With `FEEDBACK_EMAIL` set and email set up, each is emailed there too: the
words, competition, role, page, time, reply-to (as `Reply-To` when it's an
email address), a line of the details, and whether a picture and copy are on
the maintainer's page; never a link. The demo has two, from a member's My
competition and the chairs of judges.

**Competitions made** (2026-10-22, `web/competitionmade.go`): the
maintainer hears when anyone makes a competition. The maintainer's page has
a **Competitions made on the live site** line (**in the sandbox** on the
sandbox's), with how many and the newest, and **See them** opens the list,
newest first: each one's name, its (first) day and when it was made
(`store.MadeCompetitions`). It's every competition there is, but a sandbox
copy's, which its seed made; a deleted competition leaves it, for
[Deleted competitions](#deleting-a-competition-and-putting-it-back). With
`FEEDBACK_EMAIL` set and email set up, each one made is emailed there too,
"Competition made: *name*", saying it was on the live site, its day, when,
and the site's address. Nothing about who made it, and never a link. The
sandbox emails nothing ([ADR 0016](../../docs/adr/0016-sandbox.md)), so what's
made there is only on its own maintainer's page.

**Problems lately** (2026-11-13, `web/problems.go`): the maintainer's page
also has **Problems lately (3)**, which opens a list of the last 20 things
that broke since the app started, newest first: a panic, a page answered
500 for an unexpected error, a background job that failed. Each has what,
where (the route's pattern, never the address), when it was last seen and
how many times, and a panic its first stack lines. Error text has secret
links and email addresses taken out. The same things are emailed to the
maintainer, grouped and capped ([deploy](../operations/deploy.md#knowing-when-it-breaks)).
When emails are failing, a warning at the top says so.

## When entries, changes and sign-offs close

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

## Late changes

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

## Limits and waiting lists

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

## Entry fees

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

## A new level from the new-competition form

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

## Going live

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

## Dashboard

The entries come first: the search and filters, then one table per level
(event), each folding away under its heading, which says how many are shown
("12 of 96"); no list jumps to them, as they fold and the search finds
anyone. Open concerns are a chip at the top linking to them, below the
entries; then Print and Download CSV, Remove or hold, the concerns, and the
competition's facts and counts. More than three filters (`maxInlineFilters`
in `views/lists.templ`) sit under a **Filters** button saying how many are
on, on any list. The tables have a **Columns** menu (`static/js/tables.js`):
tick which columns show (the gymnast's always does), **Clip long text to one
line**, and drag a heading's edge to resize its column; kept in the browser
for every level's table, and on a phone (where they're cards) only hidden
columns count. Until the viewer chooses, the columns named in the tables'
`data-table-hidden` are hidden: Sent, so the rest fit a 1,300 px window
(two-word headings, a long club and the coach's chips wrap, a set is named
without its level: "option 2"), Coach and Checked in sight; measured at
1,198 px wide in a 1,198 px box at 1,300, 1,338 in 1,338 at 1,440. Any table that scrolls sideways fades at the edge
with more to see ([the shared look](../architecture/ui.md#scrolling-sideways)).
The Coach column is the coach's name, then **Signed off**, **Needs changes**
or **Waiting**, on one line; a coach not approved to sign off has an asterisk
instead, explained under the table (`views.signoffCell`).
Levels start folded, with one **Expand all** button (it reads **Collapse all**
once every level is open); the browser
remembers which were left open, and a search or filter opens the levels it
finds people in. A folded level's rows come in a `<template data-lazy>`, put in
the page when it opens or a search needs them (`competitions.js`, `lazyRows`;
`tables.js` then hides their hidden columns): every level's rows at once were
16,000 elements for a phone to lay out. Levels a filter opens come in the page. Finding entries (roadmap 2026-10-08), all in
the page's address so a view can be kept or shared:

- **search** (`q`): every word in the gymnast's or synchro partner's name,
  ignoring case, accents and punctuation (`competitions.NameMatches`);
- **filters**: club, coach (who signed off, else the member's coach; or
  none), checked, signed off, video (missing, to review, need more, OK),
  men or women, problems only (signed off or not has **Waiting for a
  coach** too);
- **sort**: by club (as stored), gymnast, latest sent or coach;
- **print and CSV what's shown**: a **Print** menu (Cards, Cards not
  checked, and for a link with the sheets but no timetable page the
  timetable's sheets) and **Download CSV**, above the search; the cards and
  the CSV take the same filters, and each open level has **Print this
  level's cards**. A level where men and women rank apart is two sections,
  "BUCS L7 · Men" and "BUCS L7 · Women" (2026-10-22), each with **Print
  these cards** (that category, `part=`), its rows without the category tag
  the heading gives; a limit on the level shows on both, for the level.

| Gymnast | Club | 1st exercise | 2nd exercise | Requirements | Problems | Video | Sent | Checked |
|---|---|---|---|---|---|---|---|---|
| A. Murphy | UCD | Set 1 | 4.6 | 5/5 ✓ | – | not needed | 3 Mar, 21:04 | ✓ |
| B. Kelly | DCU | Set 2 | 5.9 | 4/5 ✗ | Repeat (element 7) | missing | 4 Mar (changed since) | – |
| C. Ryan | On their own | 2.1 | 6.2 | 9/10 ✗ | Element 10 must land on feet. | provided | 5 Mar | – |

- **What needs doing**, as tiles above the list (`web/dashboardtiles.go`):
  messages and concerns open, cards with problems, entries waiting for a
  coach, not checked, on waiting lists, and the days until entries close.
  Each opens what it counts; one with nothing to do isn't shown, nor is one
  the link can't act on, and with nothing to do there's no row. The counts at
  the foot are only those no tile says (withdrawn, removed by the club,
  clubs).
- **A problem is a wrong card** (2026-12-22): a missing coach's sign-off is
  shown in the Coach column as **Waiting**, and isn't counted or listed as a
  problem on the organiser's pages or a coach's and club's lists. A member's
  or individual's own pages still say their entry needs signing off. The
  Problems column says what's wrong in a few words ("9 elements, needs 10 ·
  element 9 repeats", or the first and "+3 more"); the long words are on the
  entry's page and the chip's title.
- Each club's rows show when the club last sent its entries.
- Every column comes from the same checks as the
  [routine builder](routine-builder.md): [routine validation](../domain/routine-validation.md),
  [requirements](../requirements/framework.md) and the
  [level](../requirements/levels.md) carry-over between exercises.

## States and roles on the pages (one palette, step 2)

The pages the dry run leans on show each state with `views.StateChip` and
who did something, or whose it is, with `views.WhoChip`
([one palette](../architecture/rendering.md#states-and-roles-one-palette)),
and no Bulma colour for a state (buttons keep theirs):

| Page | States | Roles |
|---|---|---|
| On the day | each area's lateness (amber late, green on time or early, grey not started or not measured); each flight not started, under way, running late (under way in an area running late) or finished; each gymnast not yet, Here or Scratched, and each official not yet, Here or Missing; the Check-in and Panel headings count who's here (green once everyone is here or out) and out; a panel's seat no one is in, "Needs someone" | |
| Dashboard | Checked; problems (amber, with how many); video missing, provided, OK or need more; sign-off signed off, waiting, needs changes or coach not approved; Withdrawn; and under Removed and on hold, Removed, On hold, and changed and sent again | the coach who signed off; an individual's entry, "Gymnast · on their own" |
| One entry | Checked; the video review | |
| The comp sec's entries | not sent grey, sent or on a waiting list blue, changed since sent or on hold amber, checked green, withdrawn or removed red (sent again after a hold, blue); problems and missing video amber; the sign-off | the coach who signed off |
| A member's or individual's disciplines, and their competitions list | the same states in a word or two; problems; timetable published; a message from the organisers | |
| The rota (timetable) and Officials | a seat with no one; every seat filled; everything fits; a gymnast moved since | on the timetable a seat's name links to their page instead (2026-10-22: a chip on every seat crowded the panel); on Officials, who offered: a gymnast if they compete, else the organiser's own (added on the Officials page) or a club's judge (`seatRole`) |
| A coach's entries | how many to sign off; problems; the sign-off, as on the comp sec's; can't sign off (not approved) | the coach who signed off |
| My competition (and the organiser's page of a person) | each event Checked, N problems, or Sent; Scratched; check-in (Here, Not checked in) | |
| Tell me about changes | an email On, or waiting for you to confirm it | |
| Every entry card (step 3: the organiser's, the comp sec's, a member's, an individual's, a coach's sign-off page) | the sign-off, as on the rows (signed off, waiting, needs changes, coach not approved); No problems found | the coach who signed off |
| Late requests (an entry's row, the comp sec's rows, asking for one) | Asked, Waiting for sign-off or Signed off (in progress), Accepted (done), Turned down or Withdrawn by the club (stopped), as the chip before what it is | |
| An individual's competition page | checked by the organiser; fees paid | |

A chip opens what it's about where the link has a page for it
(`views.WhoLink`; 2026-10-16): on the organiser's entries a coach's chip
opens their page in People, and on the comp sec's a problems chip opens the
entry, with its problems, and a coach's chip their row on the club's Coaches
page (`coach-<id>`, picked out for a moment).

On the day, a panel now lists its empty seats too, once anyone has a seat on
it (`panelOf`); the counts are worked out on the page from the rows
(`checkinCount`, `seatCount`). `views/status_test.go` fails if these
templates show a state in Bulma's colours again.

## One entry

Both exercises are shown side by side, as in the builder's Levels mode: the
elements, FIG notation, tariff, flags (repeats, transitions, interruptions,
carry-over) and each requirement with ✓ or ✗. Two buttons follow.

An element's name is the catalogue's, or the coach's own words; one the
catalogue has no name for is described from its parts if it has no
somersault ("Full Twist To Back"), and is "Custom Skill" if it's more
complicated than that, its FIG notation beside it saying what it is
(decided 2026-10-15). Names are worked out again for elements saved
without one. A * marks an element that meets one of the
requirements, explained under the table. A set routine performed as written
names each element in the set's own words ("Seat landing"), as its Set
routine line does. The validation's flags read as sentences
(`skills.ElementNotes`): "Element 10 must land on feet.", "Element 4 takes
off from front, but element 3 lands on back.", on the card's rows and in the
problem lists gymnasts, comp secs, coaches and the organiser see. The buttons:

- **Mark checked**, with an optional note. The note is shown to the club's comp
  sec and the member. **Mark checked and next** opens the next entry still
  to check that the entries page's search, filters and sort show (`listed`,
  `nextToCheck`), in its level first. An entry opened from the entries page
  carries them in its address (`listQuery`: the filter keys and `sort`; the
  page's script adds a search typed since, `data-list-carry-links`), its
  forms post them back, and **← Entries** goes to the list as it was at
  `#entry-<id>`, where the script opens the entry's level and picks out its
  row (`backToEntry`). Removing or holding entries comes back filtered too.
- **Print card.**

If the competition asks for video, the entry also lists the skills that need
it, the member's link for each exercise (opens in a new tab) with its note,
and **Video OK** or **Need more** (with a note back to the club).

The organiser never edits a routine. A problem goes back to the club as a note.
The club fixes it and sends it again.

An entry the club sent for a member who has since withdrawn it is marked
**Withdrawn** and isn't counted or printed. It goes when the club sends
everyone's entries again: the organiser only sees what the club sends (ADR
0004 Decision 2). The comp sec can withdraw a member's entry too, from the
member's entry page.

### Removed by the club

What a club removes stays with the organiser (2026-11-11, migration 56).
When a club removes a member (or goes for good, 14 days after its club admin
[deletes it](#deleting-a-club) or when its record expires), the
competition's copy of each entry it sent for them is kept, marked **Removed
by the club** (`entries.club_removed_at`, with who did it, from the club
link's name, and whether it was after entries closed), before or after the
deadline. It's out of the competition as a withdrawn entry is
(`Entry.Withdrawn`): not counted, put in a flight (it comes out of a draft or
published timetable the way a withdrawal does), printed, in the CSV's rows or
charged (but see [entry fees](#entry-fees)). It stays listed, with the gymnast's name,
club, level and routine as last sent: on the organiser's entries with a
**Removed by the club** chip and its own count ("2 removed by the club"), on
its own page ("Removed by the club. UCD removed Ann Ryan on 11 Nov, 14:02,
by Club admin, after entries closed …"), on **People** (their page lists
what the club removed, linking to each entry) and in the **History** ("UCD
(Club admin)": "Ann Ryan · BUCS L3: removed by the club, after entries
closed"). One removed after entries closed is listed on the dashboard as
needing attention. Sending everyone's again leaves it (only withdrawn copies
go), and before the deadline the club can enter and send a replacement as
usual. The same name joining again is a new member; the removed copy stays.
A synchro pair's entry whose partner is removed (or taken out of the
competition, below) stays in, but is flagged (`entries.partner_gone`, and the
entrant's own `member_entries.partner_gone`): the organiser sees "Adam Brown
was removed by UCD on 11 Nov: this pair may need a new partner" as a problem
on its row (so the problems filter finds it) and its page, and the dashboard
lists it as needing attention ("1 pair may need a new partner"), whenever it
happened; the entrant and their club see "Your partner Adam Brown is no
longer a member of UCD: tell the organiser, or change your partner" (taken
out: "… was taken out of this competition by UCD: …"). It clears when the
entrant names another partner (on the competition's copy once the club sends
it), or the entry goes, or an accepted late change names another partner, or
the organiser taps **Mark as dealt with** on the entry's page (`POST
…/entries/{id}/partner-dealt-with`, in the history). The history says so too. A partner has no way to
withdraw their side of a pair (they only confirm it), so there's nothing
else to flag.

A club's member's offer to judge or help goes with them too: removing a
member (or deleting the club) takes back their offers (`keepOffers`,
`officials.taken_back_at`), so the official stays, out of every rota and
seat (`Officials` leaves them out, so a seat they held shows in the
timetable's seat problems as a withdrawn offer's does), but listed under
**Offers taken back by their club** on Officials, on **People** (on their
removed row: "BUCS L3 · removed by the club · offer taken back by the club")
and their page ("Their offer to judge or help (marshal) was taken back by
the club on 11 Nov, 14:02, by Club admin: they're in no rota or seat."), and
in the history ("X: offer to judge or help taken back by the club"). A
member who offers again and is sent is an official again.

**Taking a member out of one competition.** On the club's Entries page for
a competition (links with Enter and change entries), **Enter a member** and
**Take a member out** sit side by side, each opening its form under both
(2026-12-22). The second says "They stay in the club. You're asked before
anything changes." and chooses a member with entries or an offer there and **Their
entries**, **Their offer to judge or help** or **Both** (`POST
…/competitions/{id}/take-out`); the member stays in the club. It asks first
("Take Y out of Student Open?": what comes out, that sent entries stay with
the organiser marked removed by the club, that they're taken off any seats,
and, after entries close, what the organiser charges, as for removing a
member). Entries taken out are **Removed by the club** (no longer the
member's, so they can be entered again while entries are open), charged
after entries close as removed ones are; the offer is taken back as above.
As withdrawing, it works only while changes to entries are open: after
that the page says "Changes to entries have closed, so the club can't take
anyone out of this competition now: tell the organiser, or remove the member
from the club.", and a post is turned down. A member withdrawing their own
entry or offer is unchanged (their entry reads Withdrawn). Entries already removed or held by the
organiser stay as they are. Copies removed before migration 56 (a member
removed earlier, `member_id` empty) still read as withdrawn, and live
entries of a club deleted earlier stay live.

When a club removes a coach (or goes for good), each competition they were
sent to keeps them on its **Coaches** page (`competition_coaches` no longer
cascades from `coaches`), marked **Removed by the club**, with their name,
club, approval as it was and the kinds of qualification sent; their
certificates go with the club's record, and the row says so. Their
sign-offs keep counting: no entry changes by itself. They can't sign
anything now (their link is gone). Where they signed entries still in the
competition, their row offers **Ask for these to be signed off again**
(organiser and co-organiser links): asked first, naming the entries (and
saying so if sign-offs have closed), it takes the sign-off from each, on the
competition's copy and the member's own (`AskSignoffAgain`), so each waits
for a coach's sign-off again with the reason shown to the club, the
gymnast, their coaches and the organiser: "Signed off by Ann Byrne, who is
no longer one of UCD's coaches: the organiser has asked for another coach to
sign it off." Those who asked to hear about changes to the card are told.
Another coach signing it off clears the reason.

An entry someone made on their own and withdrew is kept, marked withdrawn
(`removal = 'withdrawn'`, `store.Withdrew`): left out of everything counted,
printed or timetabled as a removed entry is, but still on their page with its
links working, saying so, with **Put it back** until entries close (at the
back of any waiting list). The organiser sees it under **Removed, withdrawn
and on hold**, without Restore: only they can put it back. Its sign-off link
says it was withdrawn, and the coach they named goes, with the certificate.

## Printing and export

- The [tariff sheet](tariff-sheet.md) (competition card) with its details
  filled in from the entry: gymnast, club, level, competition and exercise.
- **Print all** for a level, a club, or the entries not checked yet: one card
  per page, ready for the judges' table. A selection of more than 100 cards
  (`cardsAtOnce`) over more than one level lists its levels instead, each
  with its cards and a link to print it (a level of more than 100 in parts by
  category, `part=Men`), and **Every level on one page** (`all=1`); a level's
  page has **Other levels** and **Next: …**. All 899 of the demo's cards on
  one page were 3.9 MB and 112,000 elements, freezing a phone.
- **CSV** for the scoring system (name, club, level, tariff per exercise,
  problems counted and listed; checked and withdrawn are "yes" or "no"). A
  single PDF of all cards is the cards page saved as PDF from the browser's
  print dialog.

## Removing and holding entries

Each row of the dashboard has a tick box (and each level's header ticks the
whole table, so filtering by club takes a whole club). Under **Remove or
hold entries** the organiser chooses:

- **Remove**: the entry is taken out and can't be sent or changed again
  (a club's Send skips it; an individual's page can't change it) until the
  organiser **restores** it.
- **Hold, asking for changes**: taken out until the club or gymnast changes
  it and sends it again; it then shows "Changed and sent again: waiting for
  you", and **Accept back in** returns it.

Either way there's an optional reason, shown to the club, the gymnast or
both (an individual always sees theirs). Removed and held entries are left
out of `Store.Entries`, so out of every count, card, CSV, timetable, rota
and "My competition", and listed at the end of the dashboard under
**Removed and on hold**, to restore or accept. The club page and the
member's and individual's pages say what the organiser did ("Removed by
the organiser", "On hold: the organiser asks for changes", "On hold:
changed, send it again", "Changed and sent again: waiting for the
organiser") with the reason where it's for them.

## Video proof

When creating the competition, the organiser chooses whether video proof is
needed: **none**, **for some skills** (described like a requirement, e.g. "any
triple" or "tariff 1.5 or more") or **whole routine**. Videos are links (an
unlisted YouTube video, a Drive file shared with anyone with the link, Vimeo,
Dropbox or OneDrive), never uploaded, and never played inside the app (ADR
0004 Decision 10).[^adr-0004]

# Events and synchro (ADR 0005, step 2)

A competition offers **events**: a discipline at a level.

- **Trampoline** levels as before; **synchro** levels, where a pair does one
  routine, the level's voluntary (its second exercise, or its only one),
  checked like a trampoline routine; and **tumbling** and **DMT**
  levels the organiser names, which are a level only, not checked yet. The
  organiser picks them when creating the competition and can change synchro,
  tumbling and DMT on the Settings page.
- **Changing the trampoline levels** (2026-11-30): Settings, Events and
  levels, **Trampoline levels** ("4 levels: 3 built-in, 1 your own"), first
  in the group, opens the creation form's ticks: **Your own levels in this
  competition**, each own level the competition holds by name, ticked (the
  competition keeps its own copy, so they show even where the browser no
  longer has them); **Your own levels**, the browser's others; then the
  built-in levels, with those offered ticked. The browser's are filled by `static/js/competitions.js`
  (`ownLevels`, which fills the new-competition form too), always shown with
  **+ New level**: as on the new form, the form is kept (`FormDraft`, with
  Settings' own path to come back to), the level made on the Requirements
  page, and back on Settings the Trampoline levels row is open as it was
  left, the new level ticked and "Added Club open." said. Where the browser
  has a copy of a held level that differs, **Use my latest copy** sits
  beside it ("(now called Club starter)" if renamed). A held level is the
  browser's if it came from it: own levels are now copied in with their id
  in the browser (`Level.Own`); one copied before, or from another browser,
  matches by name. Copies are compared with keys sorted and empty values
  left out. `POST .../levels` (`setLevels`, `Competition.WithLevels`,
  `Store.SetLevels`) keeps the organiser's order for levels that stay, a
  replaced level in its place, and places new ones as when creating; it is
  refused, with a notice, when `Validate` refuses it (no level in any
  event, say) or two levels share a name. Entries stay where they are: in a level taken away, each shows
  "the competition doesn't offer the level" until moved or removed, and the
  notice counts them by level as the events' change does; at a level with a
  new copy they're checked against it at once, and the notice says how many
  now show problems and how many did before. Coaches' sign-offs and the
  organiser's checked marks are kept (the owner's decision). A replaced
  level of another name is a **rename**: the men and women split and the
  timetable's separate flights, events' own times and rules follow it
  (`Split.Follow`, `Setup.FollowLevels`), a level taken away is split and
  timed on its own no more (a rule about it stays, to be seen), and judges'
  offers that name the old name are asked about as for tumbling and DMT
  ([ADR 0017](../../docs/adr/0017-judge-levels-by-role.md)). The level's
  entries move with it, in the same transaction as the levels
  (`Store.SetLevels`): the competition's copies (club and individual), the
  members' own copies (so a club's entries stay "sent") and late changes
  still to decide; sign-offs and checked marks are kept, and the history
  isn't rewritten. Its limit follows too. The notice says "Club novice is
  now Club starter: its 4 entries moved with it." A rename also renames the
  event in the stored timetables, the draft's and the published copy's, in
  the same save (`Store.FollowLevels`, `Schedule.FollowLevels`: flights,
  unplaced flights, the setup's times, rules and separate flights, and the
  simulated timetables' counts); it's the same level, so it needn't wait for
  a publish. What's kept by a flight's ID (times, check-ins, who's up) stays.
  **Tumbling and DMT renames** (2026-12-05) do the same: on Events, a line
  changed in place is a rename (`Competition.TypedRenames`, by
  `competitions.RenamedLevels`, the rule judges' offers already used): as
  many lines taken away as put in between two that stayed, so "Novice" typed
  over as "Starter" is one, and so is the only line typed over; a level
  taken away and another added elsewhere, or a level only moved, isn't. Its
  entries move in the same transaction as the events (`Store.SetEvents`,
  the same three kinds of copy, matched by discipline, so DMT Novice stays
  when Tumbling Novice is renamed), its split and limit follow
  (`Competition.FollowEvents`, by event name, `EventsRenamed`), and its
  flights in the draft and published timetable and the setup's separate
  flights, times and rules follow (`Store.FollowLevels`); sign-offs and
  checked marks are kept. The notice says "Tumbling Novice is now Tumbling
  Starter: its 2 entries moved with it.", and judges' offers are asked about
  as before. Flights for a
  level taken away (here or on Events) are left alone: the Flights card lists
  them as a problem ("3 flights are for BUCS L5, which is no longer offered:
  move or remove its entries, then plan again", `Schedule.NotOffered`), the
  notice adds "The timetable has 3 flights for BUCS L5: ...", and the
  officials report no seat problems, empty seats or broken rules for them
  (`Schedule.SetOffered`, set when the competition is read; assigning
  officials again skips their panels).
- A gymnast can enter **several events**: a member's competition page has a row per
  discipline (enter, change, withdraw each on its own), the club page and
  dashboard list each entry under its event ("Synchro BUCS L3", "Tumbling
  Novice"), and an individual enters each discipline separately.
- **Synchro pairs** can be any two gymnasts, and a gymnast can be in two
  pairs in the same event with different partners, so being confirmed into
  a second pair isn't a problem (confirmed by the owner, 2026-10-17). The entry names the partner and
  shows a **partner link** to send them; the partner confirms who they are
  with their own member page or entry link (or as having no other entry), so
  the timetable can later check their clashes. Where links are saved in their
  browser, the page offers them, starting on "Choose who you are" and leaving
  out the synchro entry itself (saved under the pair's names, which the page
  gives as `data-saved-self`). Whoever entered the pair can't confirm it as
  the partner, with their own page or another of their entries
  (`ErrOwnPair`): only the partner can. Naming a different partner
  needs a new confirmation. Once confirmed, the pair's entry shows under
  **Synchro as a partner** on the partner's page (member or individual),
  their coach's (unless they already see the entrant) and their club's comp
  sec's (unless the entrant is their own member), whether or not that club
  is entered (`PairEntries`): as checked, with its sign-off, sent or not,
  and once published, the flight. Only the entrant's side changes it. Both
  gymnasts' entries carry the pair-level warning the dashboard gives
  ("… compete individually, so as a pair they do BUCS L4 in synchro").
- **Paired synchro levels:** the organiser can pair synchro levels into one
  event, one a line ("BUCS L1 + BUCS L2" makes "Synchro BUCS L1/L2"),
  flighted, ranked, judged and timetabled as one. Each pair says which level
  they're doing ("BUCS L1/L2 (doing BUCS L1)", kept as the entry's
  `choice`), and their routine is checked against it. Pairings are set when
  creating the competition or on the Settings page; entries made before
  a level was paired need re-entering in its event.
- **A pair's level:** a pair does the level they both compete at
  individually, or the easier of two a level apart (by the competition's
  order of levels); more than a level apart, they usually can't pair. Once
  the partner has confirmed and both have individual trampoline entries, a
  synchro entry at another level is flagged on the dashboard, first among its
  problems ("A (BUCS L3) and B (BUCS L4) compete individually, so as a pair
  they do BUCS L4 in synchro, not BUCS L3").

# Searching lists of people (roadmap item 6)

Every list of people has the same search and filters, from one set of shared
pieces ([how](../architecture/rendering.md#lists-of-people-search-and-filters)).
"Find a name" looks at a name's letters only, ignoring case, accents, spaces
and punctuation, the same in the browser as on the server, so "marykate"
finds Mary Kate and "oneill" finds O'Néill; the count says how many are
shown, and Clear shows everyone again. Each filter's choices say how many
they would leave given the search and the other filters ("UCD (12)"),
greyed out when that's nobody (but the one chosen); the filters chosen are
chips after the count ("Club: UCD ×"), each taking its filter off. A
withdrawn entry is listed, marked, but counted nowhere: not in "N of M", a
level's count or what a choice would leave (`ListRow.Uncounted`), as it isn't
in the total. All
people can also be narrowed by the level someone can judge, so a judge from
a club for a level is found, or plainly not there. The lists are the dashboard's
entries, All people, Officials, the organiser's Coaches, the desk's People I
pick, the club's Members, Coaches and each competition's entries, a
coach's own entries, and the names on the timetable and On the day. On the dashboard the filters work on the server, so its
Print menu's cards and Download CSV follow them (a level's own
**Print this level's cards** button is inside the open level), and the search
also narrows the entries as it's typed and opens the levels it finds them in.

Names are listed in the order people expect, ignoring case and accents
(`competitions.CompareNames`): Aberdeen before ATU Sligo, DCU before DkIT,
Éabha before Tadhg. The store sorts members, coaches, officials, clubs and
entries this way after reading them, and the pages' own sorts (club filters,
the dashboard's sort, people) use the same compare.

# Officials (ADR 0005, step 3)

**Officials** (under Timetable in the menu) lists everyone who can judge or help, and what
each discipline's panel needs. The People list can be searched by name and
filtered by club, what they can do (judge, chair, recorder, marshal), the
discipline and level they can judge (a level shows everyone who judges it or
a harder one), and qualified or not. The search and filters stay while the tab
is open, so ticking someone qualified keeps the list as it was, back at their row with a notice saying so
([lists of people](../architecture/rendering.md#lists-of-people-search-and-filters)).

- **Offers** ([ADR 0017](../../docs/adr/0017-judge-levels-by-role.md)). On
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
- **Judging qualifications** ([ADR 0014](../../docs/adr/0014-judges-qualifications.md)):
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
- The [officials rota](#officials-rota-adr-0005-step-5) puts them on panels
  around their own turns.

# Officials rota (ADR 0005, step 5)

Planning the timetable also fills each event's panel from the people who've
offered (roadmap: competitions 4): once for all of its flights, so everyone
in it is judged by the same people ([ADR 0006](../../docs/adr/0006-one-panel-per-event.md)).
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

# Timetable (ADR 0005, step 4)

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
  [Flight times](#flight-times-roadmap-15)). **Rest** between a person's flights (20 minutes), from the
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
  ([ADR 0006](../../docs/adr/0006-one-panel-per-event.md)): never a person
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
  as one person ([one link, several roles](#one-link-several-roles-adr-0010))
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
  flights again where they are ([Flight times](#flight-times-roadmap-15));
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
  pop-up ([asking first](../architecture/ui.md#asking-first)). So does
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

## Copying a competition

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

## Deleting a competition, and putting it back

Built 2026-12-22 ([ADR 0004](../../docs/adr/0004-server-storage-secret-links.md)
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
([what to do](../operations/deploy.md#someone-deleted-a-competition)).

History records all three, the maintainer's as Maintainer.

**In the code** (`store/deleted.go`, `web/deletedpages.go`), a deleted
competition is refused where links are looked up, so a new page is closed
without doing anything: `competitionBy`, `sharedLink`, `Store.Competition`
and `AdminLink` give a `*store.DeletedError`, which `failed` answers with the
page above, and `gate` answers for admin links (`deletedRoutes` are the two
it lets through). A query that lists competitions itself uses `notDeleted`,
and a write that starts from an id checks `there`. Only
`CompetitionEvenDeleted` reads one regardless.

### Deleting a club

Built 2026-12-23, the same way ([ADR 0004](../../docs/adr/0004-server-storage-secret-links.md)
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
  good they're marked [removed by the club](#removed-by-the-club), from the day
  it was deleted: whether that was after entries closed goes by that day too,
  so the wait never costs a fee. Anyone waiting for a place is offered it then.
- **The maintainer** is emailed, sees it on their page and can put it back, or
  delete it now if asked, as for a competition.

In the code (`store/clubdeleted.go`, `web/deletedclub.go`) every lookup of a
club, member or coach by a link gives a `*store.DeletedClubError`, answered by
`clubGate` for the club's links and `failed` for the rest. `deleteClubsDue`
(the expiry job) deletes those whose 14 days are up.

## A replaced admin link

Built 2026-12-23. Whoever has an admin link can replace it, which locks out
everyone else who has it, its owner too. So **a replaced admin link says so**,
a competition's or a club's, whatever address under it is asked for: what it
was for, when it was replaced and with which link, and to ask whoever replaced
it for the new one. It opens nothing else (410), and the browser keeps it,
with **Remove this link from this device**
([as on the list](#removing-a-saved-link-from-a-device)). Links added to someone's own page say
the same.

**Locked out?** on that page tells whoever runs the app: what happened, and a
name with an email or phone number, both needed. It's kept as
[feedback about the app](#feedback-about-the-app) (its limits, its 90 days),
marked "Locked out". They check whose it really is and make a new link on the
server ([how](../operations/deploy.md#a-lost-organiser-or-club-admin-link)):
nothing on a page can make one.

**The maintainer** is emailed each time an admin link is replaced (never a
rehearsal copy's), and each time someone says they're locked out, at most 6 of
each an hour for one competition or club; never a link, nor what was written.
Their page lists the **Admin links replaced** in the last 90 days, each with
the command that makes a new one.

In the code (`store/replacedlinks.go`, `web/replacedlinks.go`) `replaced_links`
keeps the old link's hash until its competition or club goes, and `gate` and
`clubGate` look there for a link they can't find.

## Flight times (roadmap 15)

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
  day](#on-the-day-flights-started-and-finished). The sandbox's morning taps
  it on most flights, and skips it on a few (and all morning on Track 1).

## What if there's a delay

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

## What if an official has to leave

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

## On the day: flights started and finished

Once the timetable is published, **On the day** (a button on the entries
page, and `/day` under the admin link; the
[marshals' link](#the-marshals-link) opens here) is where the marshal or chair of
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
use the timetable) opens the [delay](#what-if-theres-a-delay) page with the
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
[leave](#what-if-an-official-has-to-leave) tool for them and that day.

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
that can use the timetable), which opens the [leave](#what-if-an-official-has-to-leave)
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
is shown) and sends a [desk message](#messages-from-the-organisers-desk)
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

## The venue screen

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
to everyone](#a-message-to-everyone) can put itself up. A competition
keeps its latest 50 announcements, shown or not (`store.MaxScreenNotices`;
`store/screennotices.go`, `web/screennotices.go`).

A new kind of link, **venue screen** (`store.LinkScreen`), can `GET` this
route and nothing else. Organiser, "everything", chair and timetable links
can open it too, and their On the day page has a **Venue screen** link at the
top. The organiser makes the link on the Settings page.
## Messages from the organisers' desk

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
[lists of people](../architecture/rendering.md#lists-of-people-search-and-filters)). The **Message** is up to 500
characters, and **Ask them to come to the organisers' desk** starts it with
"Please come to the organisers' desk." (the message can then be empty). The
form is resolved to person keys (members `m:<id>`, individuals by person
`i:...`, organiser-added officials `o:<id>`) and, for a club, the club's
id; nothing is sent if there is no one to send it to.

<a id="a-message-to-everyone"></a>**Everyone** (listed first, but not
chosen to start with) reaches everyone that a message to each club entered,
to all officials and to each gymnast on their own would reach, each address
told once; its audience is "Everyone". It asks first, on the page ([Asking
first](../architecture/ui.md#asking-first)), saying how many: "It goes to 25
clubs and 6 gymnasts on their own.", with what was typed kept in the form; the
button reads **Send to everyone**, with that beside it. With no one entered or
offered to officiate it is greyed out. Only with Everyone is there **Show it
on the venue screen too**, as other messages may be about one person: the
same words go up as an [announcement](#the-venue-screen) for 15 minutes (the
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
without the club's members (the On the day [Notify](#on-the-day-flights-started-and-finished)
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
[deploy](../operations/deploy.md#notifications)); pushes aren't capped.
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

## Simulation (ADR 0005, step 6)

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

# Coaches (coach link)

Where a competition requires it, each entry needs a coach's **sign-off**
(ADR 0004 Decision 11).[^adr-0004]

- The comp sec adds the club's coaches on the club's Coaches section; each gets a coach
  link (shown once; **New link** replaces it). Each coach **signs off
  routines** or not (ADR 0007 Decision 3; new coaches do): one who doesn't
  sees their members' entries, checked, but has no sign-off buttons, and a
  sign-off from them is refused.
- Once a member's change can't be sent (see "When entries, changes and
  sign-offs close"), the coach's page for the entry shows and signs off what
  the competition holds (`heldAs`). Under it, apart, are the line saying the
  change wasn't sent, a collapsed "What Gus changed it to, not sent" with its
  card, and, where late changes are allowed, a note that the member can ask
  for one. The form posts the held copy it showed (`held`: its id and when it
  was sent); the sign-off then goes onto the competition's copy only
  (`Store.SignOffHeld`), never the member's unsent version. A form without it,
  or from before the copy changed, is refused ("This entry changed since you
  opened this page; nothing was changed."). Before the close, or with nothing
  unsent, the page is as it was.
- **Qualifications** (ADR 0007 Decision 4): the comp sec gives a coach up to
  four, each from the built-in list (British Gymnastics levels 1–4 and
  Gymnastics Ireland levels 1–3, in trampoline, tumbling and DMT) with a
  certificate: a JPEG, PNG, WebP or PDF up to 3 MB, its type checked from
  its bytes. A club's certificates take 60 MB at most together, and so do
  those of the coaches a competition's individuals name; none is taken
  while the server's disk has less than 1 GB free. Each refusal is a plain
  notice. It's stored in the database with the coach, opened by the comp
  sec (served as its own type, `nosniff`, not cached), and deleted with the
  qualification, the coach or the club.
- **Approval** (ADR 0007 Decisions 2, 5–7): where entries need sign-off, the
  organiser can tick **Coaches must be approved** and set the lowest level
  accepted per discipline (default Level 2; synchro goes by trampoline's).
  Each competition that does lists, on the club page, the club's coaches who
  sign off, to tick and **Send** (members' coaches ticked at first), with
  the organiser's decision and note; changing a coach's qualifications
  shows "send again", and sending them again makes them wait again. The
  organiser's **Coaches** page lists them by club, with their certificates
  (opened only for coaches sent there), whether they meet each level, and
  **Approve**, **Not approved** or **Withdraw approval**, with a note;
  approving a withdrawn coach again asks whether their earlier sign-offs
  count, or only those from then (`counts_from`). Deciding comes back to
  the coach (`#coach-<id>`, `#named-<entry>`), the notice staying in sight;
  **Approve** for a coach sent with no qualifications asks first, in a box
  at the top of Coaches (the note typed kept), and the notice says so.
  **Withdraw approval** isn't asked about: its notice has **Undo**, which
  approves them again with their sign-offs before (`undo=coach-<id>`). Turning approval on where entries are signed off by
  coaches not approved asks first, saying how many entries that leaves
  waiting for a coach's sign-off (`waitingOnApproval`,
  `Store.UnapprovedSignoffs`). A sign-off records which
  coach gave it (`signed_coach`); it counts only while that coach is
  approved, worked out as entries are read, so nothing is erased. An
  unapproved coach sees why on their page and can't sign off; the
  organiser's entry shows "Signed off by Ann, who isn't an approved coach".
  The gymnast's, the comp sec's and the coaches' pages say the same, at once
  (2026-12-23, `memberSignoffCounts`, `MemberEntry.Unapproved`): **Waiting for
  sign-off** by Ann, with an asterisk explained under the table, and the entry
  waits for the club's other approved coaches again. Withdrawing an approval
  once sign-offs have closed, the notice says another coach can sign only the
  entries accepted late, unless sign-offs are let in later.
  Sign-offs from before this kept only a name: where it's exactly one of
  the club's coaches, it's theirs (migration 18) and counts once they're
  approved; otherwise it doesn't count at a competition that approves
  coaches.
- A member chooses their coach under Your details, or the comp sec does on
  the club's Members section. A coach sees their own members and every member without a
  coach; the club can let **every coach see every member**.
- **Going through those waiting** (2026-12-22): where a coach may sign off
  entries of a competition, its facts are followed by **Sign off the 6
  waiting →**, and the list starts with them under "6 waiting for you", the
  rest under "The rest" (the two headings go while the list is searched or
  filtered). The button opens the first with `walk=1`: after **Sign off** or
  **Not yet** the next opens, saying how many are left; **Skip this one** goes
  on without answering; after the last it's back to the list, saying that all
  are signed off, or how many skipped are still waiting. Without the button
  (sign-offs closed, a coach who doesn't sign off or isn't approved) the count
  is a chip as before. An entry opened from the list behaves as it did.
- The coach's page lists each competition's entries they see, with problems
  and sign-off, and how many are waiting. The coach and the comp sec count
  an entry's problems as the organiser does (`competitions.EntryProblems`):
  a synchro pair's levels and the card, not a missing sign-off, from the
  competition's copy while it's what the member has, else from the member's
  own. Opening one shows it checked, with
  **Sign off** and **Not yet**, and a note the member and comp sec see.
- A changed entry needs signing off again: the change clears the sign-off and
  a coach's **Not yet** (who said it and their note), so it shows waiting for
  sign-off, not "Needs changes". The sign-off goes to the
  competition with the entry when the club sends it.
- Unsigned entries can still be sent: the organiser's dashboard has a Coach
  column (**Waiting**, with a filter and a tile for those) and the CSV says
  who signed off.
- An individual's entry page gives a **sign-off link** to send their coach,
  who signs off under their name, without a coach page. Where the
  competition approves coaches (ADR 0007 Decision 8), the entry page first
  asks for **Your coach**: a name, a qualification from the list and a
  certificate, stored with the entry (deleted with it, or the competition).
  The organiser's Coaches page lists them under **Gymnasts on their own**, to approve
  as clubs' coaches are. Until approved, the sign-off link says why and
  can't be used; once approved, the coach signs off as the named coach,
  and the sign-off counts while they stay approved. Naming another coach
  waits for approval again.
- Printed cards fill in the **Coach** field: the coach who signed the entry
  off, or else the member's chosen or assigned coach.
- The coach's own page has one search and filters (`id="coach-entries"`, noun
  "entries") over the entries of every competition: by member's name, and by
  competition (only when there is more than one), level, problems, and
  sign-off (signed off, not yet, waiting). Each competition is a group that
  hides when none of its entries match. The page isn't a section, as each
  competition has its own heading
  ([lists of people](../architecture/rendering.md#lists-of-people-search-and-filters)).
- The organiser's Coaches page (coaches sent for approval) has the same
  search and filters (`id="coaches"`): by coach's name, club (or
  "Gymnasts on their own") and status (approved, waiting, not approved, approval
  withdrawn). Each club's box is a group that hides when none of its coaches
  match.

# The club's comp sec (club admin link)

The club's link is the club admin's, and the club admin makes a link with a
role for each person who helps ([club roles](#club-roles-and-links-adr-0015));
each sees these pages, offering only what their role can do. The pages have
a menu of four sections (roadmap 2026-10-13, finding your way round; the
menu is `views/menu.templ`, built for each page in `web/menus_club.go`;
Settings only for the club admin and a role with Club settings), each a page
of its own:

- **Competitions** (`/clubs/admin/{token}`, the default): a row for each
  competition the club is in (built 2026-10-15, like a member's list): its
  date, how many entries, and chips for how many are still to send, how
  many have problems, the timetable published and a message from the
  organisers. Each row opens the competition's own pages
  (`/competitions/{id}`), with its tabs under Competitions in the menu
  (`clubCompetitionMenu`): its name, facts and messages head each.
  - **Entries** (the competition's page itself): the club and calendar
    links, then a row saying how many are still to send (a state chip) with
    **Send new and changed** and, quieter, **Send all again**, then the same
    table as the organiser's, but for the club's members only. It shows the
    organiser's notes, which members are still missing a required video,
    and lets the comp sec edit an entry on a member's behalf (**Change**,
    under the member's name; the status wraps, so the table fits a laptop).
    The entries are a list section (`id="entries-<competition id>"`)
    searched by name and filtered by problems and by whether they're still
    to send.
  - **Coaches** (`/coaches`, only where it approves coaches): the coaches
    to send, ticked, each with where they stand.
  - **Judging and helping** (`/offers`): what members offer to officiate, each
    with **Change**.
  - **Fees** (`/fees`, only where it charges): what's left to pay as a
    chip, the invoice's lines and payments, how to pay, and **Print the
    invoice** (the printable invoice's Back returns here).

  The pages for editing a member's entry or offer are in this section too,
  with the competition's tabs; each names the member once, at its head, and
  goes back (and saving goes back) to Entries or Officiating.
  Sending, sending coaches and entering the club through its club link land
  on the competition's page.
- **Joining** (`/clubs/join/<token>`): a name the club already has (the
  same letters, ignoring case, accents and spacing) isn't joined at once: the
  page asks first, in place ("The club already has someone called Aoife
  Byrne", the name as the club has it; "It may be you: open your own page, or
  ask the competition secretary for a new link. Or it may be a different
  person with the same name: join anyway."), saying nothing more about
  the member and never their link; **Join anyway** makes the second member. A
  different name joins at once, whatever the phone already has. Just after
  joining, the member's page says it's saved on this phone and to send
  themselves its link, with **Copy my link** (2026-12-22; without JavaScript,
  and where the browser won't copy, the link is shown to copy by hand). One phone is
  often used for several people at a club (a parent joins each child, a coach
  handles several members), so this stays easy: a browser with pages saved at
  this club (member links saved with the club's one-way tag, `competitions.js`)
  shows, above the form, "On this phone at UCD: Aoife Byrne, Brian Byrne" with
  an **Open** for each, and the form under "Join as someone else"; with none
  saved the page is as it was. Links saved before the tag was kept aren't
  listed. A saved member link replaces another saved one only when it is the
  same member's (a new link from the comp sec); every other page stays, and
  two of one name are told apart by "(2)".
- **Members** (`/members`): the join link, the members (a coach to choose,
  and under each one's **More**: **Make a coach too**, **New link** for one
  who lost theirs, which ends the old one, and **Remove**) and the synchro
  entries other clubs' gymnasts made with them. Choosing a coach comes back
  to the member's row (`?at=<member>#member-<id>`), the notice ("Ciarán's
  coach is now Declan.") at the top and on the row, the list's search and
  filters kept for the tab as ever.
- **Coaches** (`/coaches`): the coaches (each with **More** for New link and
  Remove), their qualifications and whether they sign off; **Add a coach**
  opens the forms to add one, by name or from the members; **Who coaches
  see** is a setting row (every coach sees every member, or not).
- The Members list (`id="members"`) can be searched by name and filtered by
  coach (each of the club's coaches, or no coach), by whether the member has
  entries, and by whether they are a coach too. The Coaches list
  (`id="coaches"`; each coach's two table rows are one `<tbody>`, ruled off
  below, so "Signs off routines" and "Add a qualification" sit with their
  coach) can be
  searched by name and filtered by whether they sign off routines and whether
  they have qualifications. Both are sections that can be collapsed and start
  open ([lists of people](../architecture/rendering.md#lists-of-people-search-and-filters)).
- **Settings** (`/settings`, for the club admin and a role with Club
  settings): for the club admin, **Roles** and **Links**
  ([club roles](#club-roles-and-links-adr-0015)); then setting rows
  (rendering.md, "Settings and forms on a page"): who sees members' skills,
  the club's **History**, and for the club admin replacing the club admin
  link and deleting the club, each opening its form; when the club would be
  deleted if no one uses it, and (the club admin) who opens these pages from
  their own link, each with **Remove**
  ([one link, several roles](#one-link-several-roles-adr-0010)).

**How long a club is kept** (ADR 0011 Decision 7, built 2026-10-15): until 13
months after it was last used (`store.ClubRetentionMonths`, `KeptUntil`), so
a summer break doesn't lose it. Opening a page through the club's admin or
join link, a member's or a coach's link marks it used, at most once a day
(`markUsed`), so page loads rarely write; anything changed marks it at once
(`touch`). Competitions keep their own retention (120 days after their date,
then their set-up alone: [copying a competition](#copying-a-competition)),
and so do individuals.

On Members, **More**, **Make a coach too** beside a member (and on Coaches, a member to
choose) makes them a coach of the club as well: no coach link, their member
link opens the coach's page. Members shows them with a Coach chip, Coaches as
"A member too: opens from their member link".

**Replacing a link asks first** (audit 2026-10-16, built 2026-10-19): a
member's or coach's **New link** and **Replace the club admin link** post once
to show the section with a box saying the old link stops working at once,
wherever it's saved, what stays, and where the new one shows; its button
posts again with `anyway=1` to replace it (`askClub`), and **Cancel**
goes back to the row. No browser `confirm()`. Individuals have no way to
replace their own link. **Remove** on a member or a coach asks the same way
(2026-10-19): a member's entries go with them, a coach's members have no
coach until one is chosen ([asking first](../architecture/ui.md#asking-first)).

**Who signs off** (built 2026-10-19): an entry waiting for a coach's
sign-off (`whoSignsOff`) says who can give it: the club's coaches who sign
off routines and see the member, by name up to three ("Declan signs it off,
on their coach page."). Where no one can (no coach signs off, or the
member's own coach doesn't), it says why, and that it can still be sent;
the member is told to ask the comp sec, the comp sec gets a link to
Coaches. On the comp sec's Entries, a club with no coach who signs off gets
one notice above the entries (`NoSigner`) rather than a line on every row,
and rows say only when that member's coach doesn't sign off.

Each form returns to the section it's on, with its notice. The exceptions are
replacing the admin link, which shows the new link on Competitions (where it's
saved in the browser), and the new link made for a member or coach, which is
shown on that response only. Every page of the club's saves its admin link in
the browser when it's opened (`data-club-page`), as the organiser's dashboard
does (`data-competition-page`) and members', coaches' and gymnasts' pages do;
never on a page opened through someone's own link or a helper's link (a "~" in
the path). The new or replaced link is shown and saved too (`data-club-admin`).

## Club roles and links (ADR 0015)

Built 2026-10-21 (migration 50, `store/clubroles.go`, `web/clubaccess.go`,
`web/clubrolepages.go`, `views/clubroles.templ`). The club's link is the
**club admin**'s: it does everything, and only it makes, changes and
removes roles and links, sees every link, replaces the club admin link and
deletes the club. Its pages say, under the menu, that it's for setting the
club up, and point to **Settings → Roles** to make yourself a link with a
role (a club can call one "Comp sec") for every day. A link with a role
says whose it is ("You're using the link for Mary (Treasurer).").

**Roles** are the club's: the club admin names one and ticks what it can do
besides seeing the club. A club starts with none (Settings explains them,
with **Make a role** open); up to 10 (`store.MaxClubRoles`), one name each.
The permissions (`store.ClubPermissions`, `views.ClubPermissions`):

| Permission | Allows, besides seeing the club |
|---|---|
| *(every role)* See the club | Competitions and each one's entries, coaches sent and offers; Members and Coaches (looking); each member's routines and skills; timetables and calendars; the organisers' desk messages; Feedback |
| Enter and change entries | Enter a member, change or withdraw an entry, offers to help, late changes |
| Send entries | Send the entries, and the coaches to approve |
| Fees | Each competition's Fees tab and invoice |
| Manage members | The join link; a member's coach, New link, Remove; their judging qualifications |
| Manage coaches | Add a coach, make a member one, New link, Remove, Signs off, qualifications |
| Certificates | Open coaches' and judges' certificates (personal documents) |
| Talk to the organiser | Tell the organiser and answer the club's messages; hear about changes (Notify) |
| Club settings | The Settings tab: who coaches see, who sees members' skills, the History |

A role's **Change** renames it and sets its ticks, for every link with it at
once; **Remove the role** is offered only once it has no links (a role with
links is refused, saying how many). **Links** are for people: **Make a
link** takes a name (one link a name) and a role, and shows the link once
(kept as a hash, ADR 0004); each link listed is a setting row (its name,
role and when it was made) whose **Change** opens **Change role** (a
select) and **Remove**, which asks first and stops it at once. Up to 30
(`store.MaxClubLinks`). A link has the club admin's address shape
(`/clubs/admin/{token}`), so every page, bookmark and saved link works the
same; the store finds the club by either (`ClubByLink`, which says which
link; `ClubByAdmin` is the club alone). Entering the club in a competition
through its club link takes the club admin link or one whose role can enter
entries. The notice says what members can do then: add their entries, or from
when. Once entries have closed (2026-12-22) a club that's in already goes to
its page, and a new one is refused, unless the organiser takes late new
entries: it's then entered, and told members can only ask to enter late.

**Someone without a club** (2026-12-22) gets "New here?" first on the club
link, with **Create your club →** (`/competitions/club/{token}/new`), and
"Already have a club?" with the admin link box under it; with clubs saved in
the browser, those come first. The new club is entered at once and lands on
its page as any new club does: the notice to keep the admin link first, then
"*Club* is entered in *competition*" with a way to it. If entries have closed,
the competition has been paused since the form was shown, or its organiser has
deleted it, the club is still made and the page says it wasn't entered and
why. The same limit on making clubs applies.

**One gate.** Every route under `/clubs/admin/{token}`, those registered
under the shared roots too (late changes, timelines, calendars,
notifications, messages, feedback), is wrapped by `clubGate`, which looks
the link up once (handlers read it from the request, `clubAdmin`) and checks
`clubRoutes`: each route's permission, every role's (seeing the club) or the
club admin's alone. A route a role can't use is a 403 page: "This link
can't do that. Ask your club admin." A route left out of the table is the
club admin's alone, and `TestEveryClubRouteHasAPermission` fails; another
test tries every route with a role of each permission. Pages offer only what
the link can do (`views.ClubAccess`, kept in the request's context): no
Settings tab without Club settings, no Send without Send entries (where
sending stands, instead), no Fees tab without Fees, no Enter a member,
Change or late change without Enter and change entries, no join link,
coach select, New link or Remove on Members without Manage members, no Add
a coach, Signs off, New link, Remove or qualification forms on Coaches
without Manage coaches, no certificate links without Certificates, no Tell
the organiser or Notify without Talk to the organiser.

**Names go with what's done.** Feedback from a club link is saved as "Mary
(Treasurer), UCD" or "Club admin, UCD"; a message to the organiser and each
thing added to it as the same ([messages](#messages-to-the-organiser)).

**History** (`club_log`): each change made through any club link, when, who
("Club admin", or "Mary (Treasurer)") and what ("Withdrew Ann Ryan · BUCS
L3", "Sent the new and changed entries to Student Open", "Made a link for
Mary (Treasurer)"), worked out before the change (`describeClub`); asks,
refusals ("nothing was changed", "already") and deleting the club aren't
recorded, nor hearing about changes. The latest 1,000 a club are kept; Settings shows
the latest 50, with **See every change kept**.

**On a personal link** (ADR 0010): pasting a club role's link into one's own
page ties that role (tie kind `clublink`): their personal link then opens
the club as that role, with a tab named for it ("Treasurer"); the club
admin's link tied the same way opens the club admin's pages ("Club admin"
tab). Removing a link ends it on their page too.

# A member (personal link)

A member's pages are tabs (`memberMenu` in `web/menus_club.go`; skills will be
another, ADR 0011):

- **Competitions** (`/clubs/member/{token}`, the default): one row for each
  competition the club is in, with its date, the status line (for example
  "Not entered", "Saved, not sent yet", "2 entries"), a tag for problems on
  their cards, "Timetable published" and "Message from the organisers", each
  linking to the competition's page. Synchro entries others made with them stay
  here, above the list, because the competition may not be one their club is
  entered in. The page also holds a hidden `data-member-link`, so the link is
  saved in the browser on the first visit (as it is on every member page).
- **A competition's page** (`/clubs/member/{token}/competitions/{id}`): the
  facts, the one **My competition →** link (their flights and times, the
  timetables and calendars are all there), desk messages, Tell me about
  changes, each
  discipline's entry, officiating, and the judging offer. Each discipline is a
  row (discipline, level, status such as "Checked", "2 problems", "Not entered"
  or "Waiting list, 3rd") that opens to its card and forms; before they've
  entered any, a card with a button for each takes the rows' place. It's closed unless
  a form just posted had problems, or the notice is about it (the redirect after
  a save or withdrawal carries `discipline`). An open row ends with **Change
  your entry** and **Withdraw**, each a button opening its form (withdrawing
  is ticked to be sure, `withdrawForm`, as on an individual's entry). Saving, withdrawing and offering
  go back to this page; so do the late-change and timetable pages, and My
  competition links back to it ("← ISTO 2027: your entries").
- **Routines** (`/clubs/member/{token}/routines`; see
  [routines on your page](#routines-on-your-page-adr-0011)).
- **Your details** (`/clubs/member/{token}/details`): their personal link,
  their coach (a setting row, **Your coach**, with Change), and **Your other links**
  (a section: the roles as rows, and **Add a link** opening the form)
  ([one link, several roles](#one-link-several-roles-adr-0010)); choosing a
  coach and adding or undoing a link return here.

Each of their entries per competition: the level, the routine(s), the check
result, and whether it has been **sent** or **changed since sent**. Where the
competition asks for video, the entry says which skills need it ("Video needed
for: Triple Back") and has a field for a link per exercise, with a reminder to
make a YouTube video unlisted, not private. They can replace the level or
routine at any time until the deadline.

The entry form (`entryForm` in `views/entry.templ`, used by members, the
comp sec and individuals) has one Men or Women choice, shown only while the
chosen level ranks them separately; changing level keeps what's ticked, and an
existing entry opens with its own ticked.

**Yet to enter** (2026-12-22): while entries are open, a member with no entry
sees a card first, "You haven't entered yet", saying until when they can change
it, with one button for each discipline ("Enter trampoline", `enterCard`) that
opens its form in place. **My competition** shows once there's something of
theirs on it: an entry, a pair they're the partner in, a duty, or an offer to
judge or help. Entered in one discipline, it's listed first, and the others are
rows that open, as before. Closed, there's no button. A gymnast on their own
has a page only once they've entered, so theirs is as it was.

**What's in a set** (2026-12-22): under each choice of a set routine, on every
entry form, its skills in order, named as the Routine Builder names them with
their FIG notation (`setSkills`). They're always shown, so nothing moves as one
is tapped.

**To the Routine Builder and back** (2026-10-19, 2026-12-22): under each
voluntary's routine, **Open the Routine Builder →** opens
`/?back=<the form's address>?discipline=<d>` (`routineBuilder`; `builderBack`
takes only a path under `/clubs/` or `/competitions/`, and the page is then
`no-referrer`, `no-store`). The builder says which competition, level and
exercise it's for and checks against that level, the competition's own levels
too, without changing the requirements saved with the routine. **Use this
routine →** goes back with it chosen; an empty one can't be used. The form then
says "Meets ISTO Intermediate", or how many requirements aren't met
(`POST /entry-routine`), and **Change it in the Routine Builder →** opens that
routine.

The form is kept meanwhile as a **draft** (`EntryTrip` in
`static/js/routines.js`), so that a draft never replaces what's saved, or shows
on another person's form:

- **Where**: this browser only (`trampolineEntryTrips` in local storage), with
  every field of that one form. Nothing goes to the server.
- **Key**: a random id for the trip, which only the builder's address
  (`&trip=`), the way back (`#trip=`) and the form's place in the tab's history
  have. The form must also post to the same place, for the same discipline.
  The page opened any other way finds no draft.
- **Used** once, on coming back by the builder's button or the browser's Back.
  Leaving the form again without sending it keeps it for that same place in
  the history, so going back and forth works.
- **Dropped** when it's used, when the form is sent, or after a day.

## Requirements on your page (ADR 0013)

Built 2026-10-15 ([ADR 0013](../../docs/adr/0013-requirements-with-the-person.md);
`web/keptpages.go`, `store/kept.go`, migration 44, `KeptRequirements` in
`static/js/sets.js`). A person's own requirement sets (set routines among
them) and levels are kept on their page, whichever personal link (member,
coach, individual) they use: they belong to ADR 0010's person, up to 50 of
each, 64 KB each, and go with the person (`DeleteExpired` drops those of
people with no record left).

- **Save to my page** on the Requirements page, beside each of your
  requirements, set routines and levels, for each personal page saved in the
  browser, posts it (`POST <link>/requirements`, `items` a JSON list) by its
  id in the browser, so saving again changes it. It shows **On your page**
  from then on; saving it in the editor saves it there too, and **Delete**
  takes it off the page as well. A level's own requirements (`inLevel`)
  stay its own on the page too (the `in_level` column, migration 46), so
  they don't come back in Your requirements on another browser.
- **Reading them**: the Requirements page and the Routine Builder read each
  saved personal link's `<link>/requirements.json` on load and merge it into
  `SetStore` and `LevelStore`, the page's copy winning, each marked `kept`.
  **Check against** lists kept ones first under **Yours**, marked **On your page**. Without a
  signal, the browser's copies stand.
- **The Requirements tab** on a member's, coach's and individual's pages
  lists them (a set's rules and a level's exercises in words), with **Take
  off** and **Add from this browser** (those saved here not kept yet, in one
  go).
- **Following the person** (2026-11-11). Kept requirements belong to the
  person, not a link. Adding another of your links to your page moves what
  that page kept onto yours (`moveKept`, `store/kept.go`; the newer of two with
  the same kind and id stays; over the 50 limit all stay, and only new ones
  are stopped); taking a role off again leaves them where they are. A new
  link from the comp sec for a member or coach takes them to the new link,
  unless another of that person's pages still exists, which keeps them.

## Routines on your page (ADR 0011)

Built 2026-10-15 ([ADR 0011](../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decision 1; `web/routinepages.go`, `store/routines.go`, migration 37). A
member keeps routines on their page, on the server, so they open on any phone
and their coaches and comp sec see them. The routine builder still keeps its
own in the browser; nothing is copied unless the member asks.

- **Keeping one.** In the routine builder, **More** has **Save to my page**
  for each member page saved in this browser (`RoutineStore.memberLinks`,
  from `trampolineMemberLinks`; "Save to <name>" when there are several). It
  posts the routine to the member's link and opens their Routines tab. The
  Routines tab also lists the routines saved in this browser, ticked, to
  **Add to my page** at once (`keepRoutines` in `competitions.js`; hidden
  without the script or without routines). Each is posted as
  `RoutineStore.keepable` gives it: its browser id, name, skills without names
  or tariffs, what it's checked against (a built-in reference, or its own
  requirements as JSON, `SetStore.payload`) and its checks. One with the same
  browser id is changed rather than added. Empty routines are skipped, and
  ones that can't be read are counted in the notice. A member keeps up to 30
  (`store.MaxRoutines`), each up to 30 skills; past that the notice says how
  many didn't fit. The request may be up to 512 KB (`keepsRoutines`), more
  than other forms.
- **The Routines tab** lists them by name, each a row (skills, difficulty
  where it's scored, when it changed, and the coach's role chip, "left a
  note", when there's a note) that opens to
  its card, checked as the builder checks it, against its requirements, or the
  Code of Points only. **Open in the Routine Builder** is a share link
  (`/#share=j…`, `builderLink`) with the routine and its own requirements, so
  the builder's usual "Shared with you" adds a copy. **Rename** and **Delete
  from your page** (asking first) are under it.
- **Entering a competition.** Each voluntary's routine choice offers
  **Kept on your page** (from the server, `EntryForm.Kept`) as well as
  **Saved in this browser**; choosing a kept one posts its skills as a browser
  routine's are. The comp sec changing a member's entry gets the member's
  ("Kept on their page"), not only the routines in their own browser.
- **Coaches.** A coach's page has a menu, **Entries** (the page it always
  was, starting with the competitions), **Your details**
  (`/clubs/coach/{token}/details`, built 2026-10-15: their coach link and
  Your other links, as a member's and an individual's are; only on the
  coach's own link, as a member who coaches too has them on their member
  page) and **Gymnasts** (`/clubs/coach/{token}/gymnasts`, a `comp-stack`
  table): the members they see (their own and those without a coach, or everyone where the club says
  so), with how many routines each keeps, searchable and filtered by having
  routines and by whether they chose this coach. Each opens the gymnast's
  routines, checked, with **Your note** on each: the member sees it under
  the coach's role chip (`WhoChip(RoleCoach, name)`), and "written before the routine last changed" once it's
  older than the routine. A coach who doesn't see the member gets 404.
  Also on each routine, for the coach (built 2026-10-15):
  - **Skills not marked Can do.** The skills in it that no coach has marked
    Can do (the gymnast's own marks don't count), each once, matched with
    `TrampolineSkill.Equal` as marks are (`notMarkedCan`): an Attention chip
    in the row ("1 skill not marked Can do") and their names, by the club's
    name where it has one, with a link to the gymnast's Skills. The member
    isn't shown this.
  - **Check against a level the coach chooses.** A choice of the club's
    levels and the built-in sets, by group (`checkChoices`), sent as `GET`
    with `routine` and `against` (`club:<id>` or `builtin:<id>`): that
    routine opens checked against it, as the routine builder checks one,
    and its Open in the Routine Builder link carries it. Anything else
    shows the routine as it was checked.
- **A coach adding routines.** The coach's page for a gymnast has **Add
  routines from this browser** (the same list as the member's, unticked to
  start with, `data-keep-unticked`), posting to
  `/clubs/coach/{token}/gymnasts/{member}/routines` (`AddRoutinesAsCoach`,
  migration 43). The routine is the member's, kept with `added_by` (the
  coach's id) and `added_name`, and shows "added it" under the coach's role
  chip; the member renames or deletes it as their own. Adding the same
  browser routine again changes only the one that coach added, never the
  member's own (the update matches `added_by` as well as the source), and
  the member saving theirs never changes a coach's.
- **The comp sec.** Members shows "3 routines" beside a member who keeps
  any, opening them to look at (no note, no changes).
- Routines go with the member when they're removed, and with the club.

## Skills (ADR 0011)

Built 2026-10-15 ([ADR 0011](../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decisions 2 and 3; `web/skillpages.go`, `views/skills.templ`,
`store/marks.go`, migration 38). A member marks the skills they're
**Learning** and **Can do**; a coach who sees them marks them too.

- **Both marks show.** The gymnast's mark and a coach's are kept apart
  (`skill_marks.side`), so a skill can be Can do to the gymnast and Learning
  to their coach, and when both say Can do, both marks show it. Each is a
  role chip and a state chip from the one palette
  ([states and roles](../architecture/rendering.md#states-and-roles-one-palette)):
  `WhoChip(RoleGymnast, name)` or `WhoChip(RoleCoach, name)` ("You" for the
  viewer's own), then `StateChip(InProgress, "Learning")` or
  `StateChip(Done, "Can do")`, and when. Marked skills are listed as **Can
  do** (every mark says so), **Learning**, and **Marked differently** (the
  two disagree). Each side changes and takes off only its own mark; a coach's
  replaces another coach's.
- **Which skill.** A mark is found by its skill with
  `TrampolineSkill.Equal`, the app's one rule for "the same skill": a full
  twisting back marked in any shape is one item, while a tuck and a pike back
  are two. Marks are kept with the skill (`skill_marks.skill`) under an item
  id (`s:<id>`), so club skills and level items can be marks too later.
  Matching is pairwise ([open questions](../open-questions.md#code-to-restructure)).
- **The member's Skills tab** (`/clubs/member/{token}/skills`): their marked
  skills, each with **Learning**, **Can do** or **Take off** for their own
  mark; then **Mark a skill**: a search (the routine builder's,
  `catalog.Search`: a name or FIG notation), the skills in their kept
  routines, and the catalog by tab (`catalog.Categories`, each somersault in
  tuck, pike and straight), each with its marks if it has any. Marking
  returns to the tab, keeping the search.
- **Coaches.** Gymnasts shows how many skills each can do and, as an
  attention chip, how many the gymnast marked that no coach has marked the
  same ("2 to confirm"), with a filter for those. A gymnast's page links to
  their **Skills** (`/clubs/coach/{token}/gymnasts/{member}/skills`), where
  the coach marks skills the same way; **Confirm Can do** (or Learning) gives
  a skill the coach's mark in the gymnast's state. A coach who doesn't see
  the member gets 404.
- **The comp sec** sees "can do 3" beside a member with marks on Members,
  opening their skills to look at. On Settings, **Let every member see
  everyone's skills** (off to start with; `clubs.skills_open`): then each
  member's Skills tab lists the club's other members, each opening their
  skills to look at (`/clubs/member/{token}/skills/{member}`, 404 while it's
  off).
- Up to 500 skills marked a member (`store.MaxMarks`). Marks go with the
  member, and with the club.

## Club skills (ADR 0011)

Built 2026-10-15 ([ADR 0011](../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decision 4; `store/clubskills.go`, migration 39). A coach's page has a third
section, **Club skills** (`/clubs/coach/{token}/club-skills`), where any of
the club's coaches keeps the club's own skills, up to 200
(`store.MaxClubSkills`):

- **A name for a skill.** Search the catalog (`catalog.Search`) and give a
  skill the club's name ("Swivel Hips" for Seat Half Twist To Seat). It's
  kept as the skill with the name as its `custom_name`, the routine builder's
  own label for a skill, so it's still that skill: its marks are the skill's
  (found with `TrampolineSkill.Equal`), and naming it again renames it. On
  the club's pages the name shows in place of the skill's own: on Skills
  (with the skill's own name and notation beside it), in the notice after
  marking it, and on kept routines' cards (`displayName` shows a
  `custom_name`), unless the routine gave the skill a name of its own.
- **Something else to track** (a drill, a conditioning test): a name and an
  optional note, not for routines. Its marks are kept under its own item
  (`c:<id>`); marking one posts `club` (its id) instead of `skill`.
- Names are unique in the club, ignoring case. Each shows who added it
  (`WhoChip(RoleCoach, name)`). **Remove** takes something to track with its
  marks; a name only stops showing, as the marks are the skill's.
- On every Skills page, **Mark a skill** starts with **Your club's skills**,
  and a search finds them by their club name as well as the catalog.

## Club levels (ADR 0011)

Built 2026-10-15 ([ADR 0011](../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decision 5; `web/levelpages.go`, `store/levels.go`, migration 42). A club's
levels to track gymnasts against ("Club Grade 1"), in order, up to 50.

- **Written on the club's page** (2026-10-15, step 3 of the [requirements
  workflow](../roadmap.md)). The Levels section has **New level**, and
  **Start from a set routine** (2026-10-16), each competition's set routines
  by organisation, opening the editor with that set routine as the level's
  first item (`?set=<reference>`); and each
  level **Change** and **Copy as a new level**, opening the requirements
  editor on a page of its own (`web/leveleditor.go`): the kinds of rule a
  level tracks (a skill or kind of skill, several of a kind, a link: this,
  then this, each by a different skill), the club's own named skills first
  in every pick list ("Your club's skills", read back by the club's name for
  them), and **Save level**, which saves it straight to the club (a new one
  last; a change in place, `Store.UpdateClubLevel`). One copy, on any phone;
  the ways in from the Requirements page below stay.
- **Written on the Requirements page.** A level is requirements in the usual
  format, written in the Requirements page's editor, unchanged. **Save** there
  closes the editor (`saveLevel`, `saveEditing` in `static/js/requirements.js`),
  scrolls to the saved row in its list and picks it out for a moment
  (`showSaved`, `comp-picked`); with problems found, or no name, or Save
  anyway declined, it stays open. Writing requirements for a level's
  exercise (**Use in this level**) keeps the level editor open. Each saved set
  of requirements there has **Save to club levels** for each coach's page
  saved in the browser (`RoutineStore.coachLinks`: `trampolineCoachLinks`,
  and the member links in `trampolineMemberLinks` saved with `coach: true`,
  from a member page whose link opens a coach's role too, ADR 0010), which
  posts it with the link to `POST /clubs/levels/save` (`saveToClub` in
  `requirements.js`) and opens the coach's **Levels** section. The server
  finds the coach's role from the link (`coachFromLink` in
  `web/levelpages.go`): a coach's own link, or a member's or individual's
  personal link with a coach's role, asking which club where there are
  several. Saving the same
  requirements again (the same browser id) changes the level. Rules that can
  be tracked from skills are kept: `count`, `separate` and `includes` (a
  skill, a kind of skill, a link), and `sequence` (a set routine); the rest
  (the number of elements, difficulty and others about a single routine) are
  left out, and the notice says how many.
- **The coach's Levels section** (`/clubs/coach/{token}/levels`): each level
  with its requirements in words (`requirements.Describe`), who saved it
  (`WhoChip`), **Open in the Requirements page** (a share link,
  `/requirements#share=j…`, to change it and save again), **Earlier**,
  **Later** and **Remove** (marks stay). The club's own skills to track
  (a drill, a handstand) are rules of the level like any other
  (`requirements.Track`, 2026-10-16), each where the coach put it, chosen in
  the editor as **One of your club's own skills**; the Levels page, the
  Skills pages and a shared level's link all keep that order (a shared
  level's rule points at its link's list of club skills, `store.SharedItem`,
  and at the other club's own once added). A level saved before keeps its
  list of club skills (`club_items`) after its rules, until it's changed in
  the editor, when they become rules at the end, to move. A level needn't be
  a set routine or any one kind of rule: a new one starts empty, and **Add a
  skill** (searchable) adds each skill picked, a trampoline skill, a kind of
  skill or one of the club's own, as a line of its own, so ten independent
  skills are ten picks; **Or add another kind of rule** adds the rest (several
  of a kind, a link, each by a different skill). On a club's level each line
  is folded to its name (a single skill reads as just its name, "Tuck Jump",
  there and on the Skills pages), with **Change** to open it; lines left open
  stay open as the editor redraws.
- **Progress, on every Skills page** (the member's, a coach's for a gymnast,
  the comp sec's and other members'): under **Levels**, each level with how
  many items each side has done (a gymnast chip, "2 of 5"; a coach chip) and
  its items, each worked out on each side apart:
  - a skill, kind of skill or number of them is worked out from that side's
    marks with the requirements engine (`requirements.Evaluate`, against the
    skills marked Can do as a list with no order): **Can do** when they meet
    it, **Learning** when they would with the skills being learnt too
    ("From the skills marked", no buttons);
  - a link or a set routine is marked as a whole, like a skill, under its
    own item (`r:` and a hash of the rule without its wording, so the same
    link in two levels is one item); a kept routine that already does it is
    named beside it ("Done in Drops"), for the coach to mark;
  - the club's own skills to track are their marks.
- **Filtering lists by level** (built 2026-10-15). The comp sec's Members
  and a coach's Gymnasts have a **Level** filter where the club has levels
  (`levelFilter`): for each level, **completed** (every item Can do on a
  coach's side) and **working on** (something marked on either side, not
  completed), grouped by level. Each member's standing is worked out as
  their Skills page does it (`levelStandings`: `store.ClubMarks`,
  `trackingOf` and `levelsProgress`), only for members with marks.

## Sharing club levels (ADR 0011)

Built 2026-10-15 ([ADR 0011](../../docs/adr/0011-club-routines-and-skill-tracking.md)
Decision 6; `web/levelshare.go`). Each level on a coach's Levels section has
**Share with another club**: a link (`/clubs/levels/shared#share=j` and the
level as base64url JSON: `{v: 1, level: {name, set, track: [{name, note}]}}`)
carrying its requirements and the club skills it tracks. No marks or
people's names go with it, and the fragment reaches the server only when
someone opens it.

- **Opening it.** The page (`GET /clubs/levels/shared`) has a script
  (`sharedLevel` in `competitions.js`) that reads the fragment and posts it
  (`POST /clubs/levels/shared`), which shows the level: its requirements in
  words, how many about a single routine aren't tracked, and the club skills
  it brings.
- **Adding it.** The coach chooses one of the coach pages saved in the
  browser (members' who coach too included), or pastes their link, and
  taps **Add to my club's levels** (`POST /clubs/levels/import`). The coach
  is found from the link by `coachFromLink`, as for Save to club levels: a
  coach's own link, or a member's whose person coaches too (ADR 0010),
  asking which club where there are several. The club
  gets its own copy, last, with no tie to the original
  (`store.ImportClubLevel`). Each club skill it tracks is the club's own of
  that name where it has one, a new one otherwise; a name the club gives a
  catalog skill isn't taken. It opens their Levels section, saying how many
  club skills it added.

# One link, several roles (ADR 0010)

Roadmap item 5, built 2026-10-14. A person's **records** are their club
memberships, their coaching for a club, and their entering on their own;
records with the same `person_id` are one person, and **whichever of their
personal links they open, tabs above the page** (Member, Coach, Club admin, a club role's name such as Treasurer ([ADR 0015](#club-roles-and-links-adr-0015)),
On your own, Organiser · competition, or a helper link's name · competition)
switch between their roles, each keeping its own menu. With one role there
are no tabs. The tabs are worked out for any page a personal link opens
(`withRoles` in `web/roles.go`, shown by the shared layout), so every page of
each role has them.

- **How the other roles open.** Links are kept only as hashes, so a page
  can't link to another of the person's links. Each role opens at its own
  paths with `{personal token}~{id}` in place of its token: the member, coach,
  individual or entry's id, the club's id for the comp sec's pages, the
  competition's or helper link's id for an admin link. Every lookup by token
  (`MemberByLink`, `CoachByLink`, `ClubByAdmin`, `AdminLink`,
  `IndividualEntry`, `IndividualByLink`) also accepts this, so all their
  pages and forms work unchanged. Such a page never shows itself as a link to
  keep or share; the personal link is the one to keep.
- **Adding a link.** On Your details (a member's, a coach's or an
  individual's), **Your other links** takes a pasted link: a member,
  coach or individual's page, an entry link, a club's admin link or a
  competition's admin or helper link. Pasting it proves they hold it, so
  there's nothing to approve. Their own link, one already there, a link that
  leads nowhere, and a join or entry link each get a plain notice. The box
  lists the other roles, each with **Undo**; it is only on the page of the
  link they hold, not one opened through it.
- **Personal links tie both ways; shared links one way.** Two personal links
  become one person, so each opens both. A club's admin link, or a
  competition's admin or helper link, may be held by several people: added to
  a personal page, it opens from there (with no more than it can do: a chair's
  link is still a chair's), but it never opens anyone's personal pages, and
  its pages have no tabs. It's kept against the record whose page it was added
  on, by the link's hash, so replacing or removing the link ends it; the comp
  sec (club Settings) and the organiser (Settings, under Links) see who has it
  and can **Remove** it.
- **Undo.** Undoing a personal role makes it a person of its own again; a
  shared link added on that record goes with it. Removing a member or coach
  ends what came through them. `shared_ties` has no foreign keys, so
  deleting a club or a competition, and the expiry of clubs, individuals and
  competitions, delete the ties to or from them (`dropTies`); deleting an
  entry deletes its check-in, late changes and concerns (`dropEntryRows`).
- **A new link from the comp sec opens only the club's records** (ADR 0010
  Decision 8, 2026-10-15). The comp sec sees the links it makes, so **New
  link** for a coach makes the coach a person of their own; for a member,
  the member and the club's coach who is the same person become a person of
  their own. The shared links added on those pages go. The person pastes
  their other links again to tie them.
- **The comp sec makes a member a coach too** (above): a coach record that is
  the same person, whose own link is never shown. Making that coach a link
  of their own (New link) takes them apart from the member first.

## Entering on your own: one page

A gymnast entering on their own has one personal page,
`/competitions/gymnast/{token}` (`web/gymnastpages.go`), like a member's
without the club: **Competitions** (each competition entered, with how many
entries), each competition's page and **Your details** (the link, and Your
other links). A competition's page (built 2026-10-15, as a member's) has the
facts, the My competition link, messages, Tell me about changes and their
officiating, then a row per discipline, with its status, that opens to all
of that entry (`entryBody`): checked, the flight, the organiser's notes,
the card, **Change the entry** and **Withdraw**, **Your coach** and the
sign-off link for their coach, fees and their offer to officiate; then
**Enter another discipline** while entries are open, opening on the first
discipline not entered yet. It's one of their pages (their tabs, **← the
competition** back to it, `GymnastEnterPage`): a tab for each discipline not
entered yet, a link to each entered one (its row, `?entry=<id>`), and their
name fixed, not a field. A second entry in one is refused with a link to
change that entry instead. Each row's forms post
to the entry's own address, `/competitions/entry/{token}`, whose GET now
redirects here with `entry=<id>` to open that row, so every entry link
already sent lands on this page; a change with problems shows this page with
the row and its form open.

- **Entering.** The competition's link for entering on their own asks for **your
  page's link, if you have one**, offering the pages saved in this browser
  (own pages, member pages, entry links). Given, the entry joins that person
  (a member's link makes them a person who also enters on their own); blank,
  it makes someone new with a personal link of their own. The entry opens at
  `/competitions/entry/{personal}~{entry id}`, on their page, with the
  personal link to keep (saved in the browser as `trampolineGymnastLinks`).
  Another discipline of the same competition is entered from their page,
  under the same link.
- **Entry links from before** still work: each opens its entry, now on its
  person's page (the menu, and back to the competition), and the same token
  opens that person's page at `/competitions/gymnast/{token}`. Migration 30
  made each existing individual entry an individual of its own, so no one
  gains access to anyone else's entries; the person joins their entries with
  **Your other links**.
- **Grouped by the person.** Each entry keeps its person's key for its
  competition (`entries.person_key`): new people get `i:<individual id>`,
  entries from before keep `i:<lower-cased name>`, so keys saved in
  timetables, desk messages, scratch warnings cleared and officials'
  check-ins still find them. A person's later entries in a competition take
  the key they already have there. When two people's links are joined and
  both have entries in one competition, they keep the key entered first, and
  what was saved under the other moves to it (unless someone else of that name
  from before still has it). Undoing gives the one leaving a new key. Your
  competition, the rota and seats, check-in, desk messages, calendars and All
  people group by this key, so a misspelling no longer splits someone and two
  people of one name stay apart (those from before stay as they were until
  joined).
- Individuals with no entries left are deleted 120 days after they were made
  (clubs are kept longer, ADR 0011 Decision 7).

# My competition (roadmap: competitions 5)

From a member's page for a competition or an individual's entry, **My
competition** opens one page for the day. It's one of their pages: their club
(or "Entered on your own") and name at the top, their tabs, a back link that
names the competition ("← ISTO 2027: your entries"), then **My competition**
with the competition's name and date, and their links: Your timetable, Club
timetable (a member's), Add to calendar, Club calendar (a member's) and Tell
me about changes. The page they came from has only the one link to it (and
Tell me about changes), not the timetables and calendars as well.

- Every event they're in that has reached the competition (a member's sent
  entries; an individual's entries, as one person; synchro as either
  partner), with its card's status as a chip: Checked, N problems (listed),
  or Sent ([the same words](../architecture/ui.md#the-same-words)).
- Once the timetable is published, their events come in the order they warm
  up (`byWarmUp`), any not in a flight last, each with its flight, area, day
  and warm-up, where
  they are in the running order ("3rd of 12"), and about when each routine
  is, worked out from the flight's timings (a guide only). While their
  flight runs, a chip beside it says **Warming up** or **Competing**
  (roadmap 15), and for a panel they sit on, a line at the top: "On your
  panel now: BUCS L3 · Panel 1 [Competing]" ("On their panel now" on the
  organiser's page of a person, which shows the same chips).
- What they officiate, and the flights they're in or on the panel of (and
  blocked time they have a seat in), by day and area, with their name in bold
  (`theirItems`). **Show the whole timetable** (`?timetable=all`) shows every
  flight, theirs open and outlined, and **Only yours** goes back: the whole of
  it made the page 11,000–13,700 px long on a phone. The organiser's page of a
  person does the same ("Their flights and panels").

## Personal and club timetables

Once the timetable is published (roadmap 2026-10-08), the panel timeline
(days side by side, a column per area, time running down evenly) is also
shown focused (`timelineFocus`):

- **Your timetable** (on "My competition"): the flights they compete in ("You compete") and the panels
  they sit on ("You: Execution judge") picked out in green.
- **Club timetable** (the comp sec's page, a coach's, a member's My
  competition): every
  flight with one of the club's gymnasts, named, or one of its people
  officiating ("Officials: Ann (E2)"; members, and the organiser's judges
  from the club), picked out.

The rest is faint, or with **Only these**, left out (blocked time stays).
Each prints like the panel timeline; notes are in each cell's hover text
too. Where a page has more than two of the timetables and calendars (a
member's My competition has all four), they're in one menu, **Timetables
and calendars** (`timelineLinks`), beside Tell me about changes.

**Add to calendar** (roadmap 2026-10-09): next to those links, the same
flights and duties as an iCalendar file (`calendar.ics`, `calendar.go`):
**Add to calendar** for a person (their flights, as a synchro partner too,
and the seats they hold) and **Club calendar** for a club (every flight one
of its gymnasts competes in and every seat one of its people holds, named;
the same rule as the club timetable). One event per flight and person, from
the warm-up to about the end, in UTC, with the area as the location and the
times in the description. The links are secret and stay the same, and each
event's UID is stable (competition, whose, flight, role), so a calendar app
subscribed to one picks up changes when the timetable is published again
(the file also asks for an hourly refresh). Before it is published the
file is a valid empty calendar, and fills in later. Only the published
timetable is used.

# Notifications (ADR 0008)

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
([deploy](../operations/deploy.md#notifications)); without them only push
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

## What's kept and for how long

One public page, `/privacy` ("What's kept and for how long", `views/privacy.templ`),
has the whole table: for each kind of thing (a gymnast's entries, a gymnast
on their own, a club, entries and coaches a club has removed, a competition,
a rehearsal copy, messages and late requests, email addresses and phone
notifications, feedback, backups and logs, the sandbox) what's kept, who can
see it, and when it's deleted. It needs no link and no storage, and it's
linked from the foot of the home page and `/competitions`. Each page that
takes names or an address has a short note of two or three lines ending in a
link to it ([ADR 0004](../../docs/adr/0004-server-storage-secret-links.md)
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

## Removing a saved link from a device

**Competitions and clubs** (`/competitions`) lists the links the browser has
saved, each with **Remove this link from this device** (2026-12-22). It asks in place
("The link keeps working elsewhere. If it's saved nowhere else, copy it
first." **Copy the link**, **Remove**, **Keep it**). Removing takes that link
out of every list the browser keeps (`removeLink` in
`static/js/competitions.js`), with what was noted under its address and the
offline copies of its pages. Nothing changes on the server, and opening the
link again saves it again. Taps not yet sent from the On the day page are
left.

## Offline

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

# Built from

- `views.TariffSheet` (`views/sheet.templ`) for printed cards.
- The view screen and level panel (`views/view.templ`, `views/routine.templ`)
  for one entry.
- `requirements.Evaluate`, `requirements.RequiredElements` and the shared level
  check (ADR 0004 Decision 4) for the table's columns.

[^adr-0004]: ADR 0004 — Server storage with secret links, no accounts
