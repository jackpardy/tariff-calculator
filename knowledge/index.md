---
okf_version: "0.2"
---

# Tariff calculator knowledge

An [Open Knowledge Format](https://github.com/GoogleCloudPlatform/open-knowledge-format)
bundle describing the trampoline tariff calculator: the trampolining rules it
implements, the requirements it checks routines against, its features, how it is
built and how it is deployed. Start with the [overview](overview.md).

* [Overview](overview.md) - What the app is, who uses it, and how the pieces fit together.
* [Features](guide/features.md) - Everything the app can do, in plain language, for gymnasts, coaches, clubs and organisers.
* [Routine builder guide](guide/routine-guide.md) - Step by step: build a routine, check it against a competition, work on a level, write requirements, share, view and print. Also as a [PDF](guide/routine-guide.pdf).
* [Competitions guide](guide/competition-guide.md) - Step by step: run a competition, run a club, enter, and sign off routines. Also as a [PDF](guide/competition-guide.pdf).
* [Glossary](glossary.md) - Trampolining and app terms, including why requirement lists are never called "sets".
* [Roadmap](roadmap.md) - Where the project stands: what is left before the dry run and ISTO 2027, what waits on others, what is not planned, standing decisions and what is built.
* [Open questions](open-questions.md) - Rules, documents and checks still waiting on someone.

# Sections

* [Domain](domain/) - The skill model, the Code of Points tariff, execution judging, routine validation and the skill catalog.
* [Requirements](requirements/) - Checking a routine against a competition's rules, and the built-in requirements.
* [Guide](guide/) - For gymnasts, coaches, clubs and organisers: what the app does and how to use it.
* [Features](features/) - How each feature works: the routine builder, sharing, the view screen, the tariff sheet, comparing, [competitions and clubs](features/competitions/index.md) and the sandbox.
* [Architecture](architecture/) - Go, templ, htmx and Alpine; server rendering; routes, assets and tests.
* [Operations](operations/) - CI, and deploying to the self-hosted server at tariff.pardy.ie.
* [Audits](audits/) - Reviews of the whole app: the October 2026 cleanup audit before the dry run, what it found and what was fixed.
