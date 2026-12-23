# Trampoline tariff calculator

A phone-first web app for trampoline, live at <https://tariff.pardy.ie>. It
works out a routine's difficulty (tariff) under the FIG Code of Points
2025–2028, checks it against a competition's requirements, and runs a
competition from entries to the day itself: clubs, coaches' sign-off, officials,
the timetable and a venue screen.

To try the competition pages, the [sandbox](https://sandbox.tariff.pardy.ie/sandbox)
is a copy full of made-up clubs and gymnasts.

## Run it

It's one Go program (the version is in `go.mod`) with everything it serves
built in.

```sh
go run .                                 # the routine tools, on http://localhost:8080
DATA_DIR=./data go run .                 # with the competition pages too, kept in ./data
DATA_DIR=./data go run . demo            # add a made-up competition, and print its links
```

`PORT` changes the port. Pages are [templ](https://templ.guide) components:
after changing a `.templ` file, run `go tool templ generate`.

What to run before a commit is in [testing](knowledge/architecture/testing.md).
Merging to `master` deploys it ([deploy](knowledge/operations/deploy.md)).

## Read more

- [Guides](knowledge/guide/index.md) for gymnasts, coaches, clubs and organisers.
- [How it works](knowledge/index.md): start with the [overview](knowledge/overview.md).
- [Decisions](docs/adr/) and why they were made, and the [roadmap](knowledge/roadmap.md).
