# Contributing

Thanks for taking the time to contribute!

## Getting started

```bash
go mod tidy
make test        # go test -race -v ./...
```

The [`Makefile`](Makefile) is the canonical entry point. Run `make help` to list targets:

| Target             | What it does                                                     |
|--------------------|------------------------------------------------------------------|
| `make test`        | Run the test suite with the race detector.                       |
| `make test-cov`    | Run the tests and write `coverage.out`.                          |
| `make cover-check` | Run tests and fail if coverage drops below 90%.                  |
| `make vet`         | `go vet ./...`.                                                  |
| `make tidy`        | `go mod tidy` in every module, including `testdata/` fixtures.  |
| `make build`       | Build a custom golangci-lint binary with the plugin compiled in. |
| `make run`         | Self-lint this repo with that custom binary.                     |

`make build` and `make run` need the upstream `golangci-lint` CLI on `PATH`; the
rest need only Go.

## How it's organised

The plugin is a thin registration shell around one analyzer per check:

- [`examplecheck/plugin.go`](examplecheck/plugin.go) registers the plugin and maps
  the `settings:` block onto each analyzer. `BuildAnalyzers` is where new analyzers
  are added.
- [`examplecheck/nowcall/`](examplecheck/nowcall) is the example analyzer and the
  shape to copy.
- `//nolint` is golangci-lint's job: analyzers report every finding and never
  read directives, so `nolintlint` sees each directive that suppresses one as
  used. A directive names the plugin (`//nolint:examplecheck`), not an analyzer.

## Adding an analyzer

Copy `nowcall` into a sibling package under `examplecheck/` that exposes
`NewAnalyzer(Settings) *analysis.Analyzer`, add its settings block to `Settings`
in `plugin.go`, and append it to `BuildAnalyzers`.

Within the package:

- `<name>.go`: `Settings`, `NewAnalyzer`, the `checker` type, `run` (the AST walk)
  and call dispatch.
- `check.go`: the matching logic and any helpers specific to this check.

Keep new rules quiet by default: a check that can produce false positives should be
opt-in, and anything that can't be resolved statically should be skipped rather
than reported.

Settings are strict: `register.DecodeSettings` rejects unknown keys, and each
analyzer's `Settings.Validate` (called from `New` in `plugin.go`) rejects values
that can't be meant. `NewAnalyzer` has no error return, so validation goes there.

A rule about a third-party library matches it through a stub module and checks
the stub against the real library: see
[docs/third-party-library.md](docs/third-party-library.md).

## Tests

Behaviour is verified with [`analysistest`](https://pkg.go.dev/golang.org/x/tools/go/analysis/analysistest)
fixtures under each analyzer's `testdata/` directory, which is a **self-contained
Go module**. Each scenario is its own package, with `// want` assertions next to
the expected diagnostics. The fixture is the spec, so make it read clearly.

Pure helpers and the plugin wiring have white-box `*_internal_test.go` tests.

Aim for **100% coverage**; CI enforces a 90% floor via `make cover-check`. When
changing behaviour:

1. Add or update a `testdata` fixture with `// want` assertions.
2. Add a unit test for any new pure helper.
3. Keep coverage at or above 90%.

## Style

- Comments explain *why* a non-obvious thing is done, not what the code plainly says.
- Resolve calls through `pass.TypesInfo`, never by matching source text.
- End every diagnostic with its source tag in parentheses, e.g. `(nowcall)`;
  `report` adds it.
- Keep package-level state out of analyzers; settings travel on the `checker`.

## Commit messages

Follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
`<type>[optional scope]: <description>`.

Types: `feat`, `fix`, `chore`, `docs`, `test`, `ci`, `refactor`, `perf`, `style`,
`build`, `revert`. Use the analyzer name as the scope where it fits, e.g.
`feat(nowcall): honour include-tests`.

Each commit does one thing, and its body explains why.

## Pull requests

- Keep changes small and focused; one behavioural change per PR.
- Make sure `make cover-check`, `make vet` and `make tidy` are clean. CI runs all
  three, plus a build-and-self-lint job, on every PR.
- Add an entry to [`CHANGELOG.md`](CHANGELOG.md) for changes users would notice,
  and update [`README.md`](README.md) when behaviour changes. Internal-only
  changes (tests, CI, refactors) need no entry.

## Releasing (maintainers)

1. Move the `Unreleased` notes under a new version heading in `CHANGELOG.md`.
2. Tag the release (`git tag vX.Y.Z && git push --tags`); users pin this tag in
   their `.custom-gcl.yml`.

## Bumping the toolchain

The golangci-lint version is set in one place: `version:` in `.custom-gcl.yml`.
CI reads it from there. The `lint` job builds with stable Go, so a new Go release
can break it: an older golangci-lint can't read the export data a newer Go writes
(e.g. `export data version 5`). To fix it, bump golangci-lint rather than holding
Go back:

1. Set `version:` in `.custom-gcl.yml` to a golangci-lint release built with that
   Go or later.
2. Update the `version:` lines in the `.custom-gcl.yml` examples in `README.md`.
3. Bump `github.com/golangci/plugin-module-register` and `golang.org/x/tools` if
   the new golangci-lint requires it (`make build` fails with a version conflict
   if it does), then `make tidy`.
4. Run `make build && ./bin/custom-gcl cache clean && make run` and
   `make cover-check`.
5. Note the bump in `CHANGELOG.md`: consumers pin the same version.

Raising the `go` line in `go.mod` also changes the floor CI tests on (the `1.23.x`
entry in the test matrix), so change both together.
