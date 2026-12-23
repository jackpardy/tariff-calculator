---
type: Feature
title: Feedback about the app
description: The Feedback button on every page, what goes with a piece of feedback, and the maintainer's own page.
tags: [feature, competitions]
generated: { by: claude-code/cli, at: 2026-12-23T12:00:00Z }
---

# Feedback about the app

Anyone on any page of the app can tell the maintainer what confused them,
at the moment it does. Feedback goes to the **maintainer**, not to each
competition's organiser (messages to the organiser are separate:
[Tell the organiser](messages.md#messages-to-the-organiser), and helper links' **Flag a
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
[deploy](../../operations/deploy.md#notifications)); making one stops the last
from working, and only its hash is kept. It lists what's not dealt with, or
**All**, newest first: the words, when, role, page, competition, reply-to,
the picture, **The page as they had it** and **Details**, with a **Dealt
with** tick. Above, as settings lines: the button on every page or not shown
anywhere, Full or Light (a setting on this page, kept in the database; Full
until changed, and the owner changes it to Light before real entries open:
[deploy](../../operations/deploy.md#notifications)), and the pictures and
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
[Deleted competitions](copying-and-deleting.md#deleting-a-competition-and-putting-it-back). With
`FEEDBACK_EMAIL` set and email set up, each one made is emailed there too,
"Competition made: *name*", saying it was on the live site, its day, when,
and the site's address. Nothing about who made it, and never a link. The
sandbox emails nothing ([ADR 0016](../../../docs/adr/0016-sandbox.md)), so what's
made there is only on its own maintainer's page.

**Problems lately** (2026-11-13, `web/problems.go`): the maintainer's page
also has **Problems lately (3)**, which opens a list of the last 20 things
that broke since the app started, newest first: a panic, a page answered
500 for an unexpected error, a background job that failed. Each has what,
where (the route's pattern, never the address), when it was last seen and
how many times, and a panic its first stack lines. Error text has secret
links and email addresses taken out. The same things are emailed to the
maintainer, grouped and capped ([deploy](../../operations/deploy.md#knowing-when-it-breaks)).
When emails are failing, a warning at the top says so.
