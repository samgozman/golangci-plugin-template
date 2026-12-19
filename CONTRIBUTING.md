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
| `make tidy`        | `go mod tidy`.                                                   |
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
- [`examplecheck/internal/nolint/`](examplecheck/internal/nolint) handles `//nolint`
  directives for every analyzer.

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
- End every diagnostic with its source tag in parentheses, e.g. `(nowcall)`.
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
- Add an entry to [`CHANGELOG.md`](CHANGELOG.md) and update [`README.md`](README.md)
  when behaviour changes.

## Releasing (maintainers)

1. Move the `Unreleased` notes under a new version heading in `CHANGELOG.md`.
2. Tag the release (`git tag vX.Y.Z && git push --tags`); users pin this tag in
   their `.custom-gcl.yml`.
3. Keep the golangci-lint version in `.custom-gcl.yml` and the CI workflow in sync.
