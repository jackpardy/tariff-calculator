---
type: Reference
title: Rule types and matchers
description: The eleven rule types a list of requirements can contain (count, linked, every, elements, difficulty, position, sequence, separate, includes, different, track) and the matcher that describes elements.
resource: https://github.com/jackpardy/tariff-calculator/blob/master/requirements/requirements.go
tags: [requirements, reference, json]
generated: { by: claude-code/cli, at: 2026-10-04T17:45:00Z }
---

# Rule types

Each rule is a JSON object with a `type` and an optional `label`, the author's
own wording. Without a label, a plain-English description is generated
(`requirements/describe.go`). The editor names them by what they mean
([the editor](framework.md#the-editor)): a `count` of at least one is "Must
include", of none "Must not include", and `includes` is "This, then this".

| Type | Fields | Passes when | Example |
|---|---|---|---|
| `separate` | `each`: matchers, optional `min` | Each matcher (or at least `min` of them) is met by a **different** element. This is a maximum bipartite matching, so an element that could meet two requirements is used where it's needed most. A matcher with `scores` is met only by an element that scores, where only some do. | FIG/BG first exercise special requirements: "to front or back", "from front or back"; ISTO Level 6: "at least 2 of these 4" |
| `includes` | `options`: lists of matchers | At least one option appears, its elements one straight after another | BUCS L1: "¾ to front or back then 1¼, **or** a full with a full twist" |
| `count` | `match`, `min`/`max` (whole) | The number of matching elements is in range | Required (`min: 1`), forbidden (`max: 0`), "at most 2 doubles" |
| `linked` | `match`, `min`/`max` (whole), optional `row` | The number of pairs of matching elements one straight after another is in range. Pairs overlap: three in a row are two pairs, so `row` limits how many may follow each other: "two in a row, up to twice" is `max: 2, row: 2`. | ISTO: "no linked somersaults" (`max: 0`), "at most 1 linked somersault pair" |
| `every` | `match` | Every element matches | "Every element has at least ¾ somersault" |
| `different` | — | No element repeats, using CoP §14's definition ([skill model](../domain/skill-model.md#derived-rules)) | "10 different elements" |
| `elements` | `min`/`max` (whole) | The number of elements is in range | Exactly 10 |
| `difficulty` | `min`/`max`, optional `cap`, `whole` | The counted difficulty is in range. With `whole`, of every element that would count, though only some score (ISTO Level 5's set: 4.0–5.7 over all ten). With `cap`, each element counts at most the cap (CoP §17.1, age groups); a cap with no bounds just reports the capped total. | BUCS L1 second: 5.9–8.0; FIG AG1: cap 1.7 |
| `position` | `position` (1-based), `match` | The element at that position matches | "Finish with a back somersault" |
| `sequence` | `sequence`: matchers | Element *i* matches matcher *i*, with exactly that many elements. This makes the requirements a [set routine](set-routines.md). | BG Club L1 |
| `track` | `item`: a club skill's id | One of a club's own skills to track on a [club level](../features/competitions/clubs.md#club-levels), something no routine shows (a handstand, a drill). Never checked against a routine: `Evaluate` gives it no result. Keeps its place among the level's rules. | "Handstand hold, 10 seconds" |

What each result reports in `Elements`: the matching elements for `count` and
`includes`, those in a linked pair for `linked`, and the offending ones for `every`, `position`, `sequence` and
`different`. For `separate`, `Assigned` holds the element meeting each
requirement (0 where none can). These are the elements starred on a competition
card.

# Matchers

A matcher describes elements. Every condition it gives must hold, and anything
left out matches anything.

| Field | Type | Meaning |
|---|---|---|
| `label` | text | The author's wording, e.g. "Back somersault (T)", "Landing on the front" |
| `rotation` | `{min, max}` | Quarter somersaults |
| `direction` | `forward` / `backward` | |
| `twist` | `{min, max}` | Total half twists |
| `shapes` | list | `tuck`, `pike`, `straight`, `straddle`. A skill whose shape [isn't relevant](../domain/skill-model.md#derived-rules) counts as straight. |
| `takeoff`, `landing` | list | `feet`, `front`, `back`, `seat` |
| `tariff` | `{min, max}` | The skill's tariff |
| `fig` | text | Exact FIG notation; brackets and spaces are ignored, so `4-o` equals `(4 - o)` |
| `or` | list of matchers | Other skills that count too, which needn't fit the same description: a skill matches if it fits this matcher **or** any of these ("a front somersault, or a barani"). They have no `or` of their own. Added 2026-10-16, without bumping `format`. |
| `scores` | true | Only on a `separate` rule's requirement: the element meeting it is one of those that score (`scored_elements`). Until the coach ticks **Scores**, the app has the highest score that leaves the most requirements met. |

Matchers cover nearly every element requirement in the known rule books. The
`cel-go` expression rule that ADR 0001 planned was dropped until a real rule
needs it. If a rule doesn't fit, add a rule type and bump `format`. `track`
(2026-10-16) didn't bump it: it only appears in club levels, every format 1
file stays valid, and a routine is never checked against it. `min` on
`separate`, `row`, `whole` and `scores` (2026-12-24, for
[ISTO 2027](isto-2027.md)) didn't either: files without them mean what they
did.

`Matcher.Example()` builds the simplest skill a matcher allows. This is how a
[set routine](set-routines.md) is loaded into the builder.
