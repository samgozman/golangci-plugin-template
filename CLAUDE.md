# CLAUDE.md

This file guides coding agents working in this repository. `AGENTS.md` is a
symlink to it.

## What this is

A [golangci-lint](https://golangci-lint.run) module plugin registered as
`examplecheck`. Each check is an analyzer in its own package under
`examplecheck/`. `nowcall` is the example to copy. `README.md` covers the
user-facing behaviour and `CONTRIBUTING.md` the contributor workflow. This file
is for working on the code.

## Commands

`make help` lists every target. The common ones:

```bash
make test          # go test -race -v ./...
make cover-check   # tests + coverage gate (CI fails below 90%)
make vet           # go vet ./...
make tidy          # go mod tidy in every module, fixtures included (CI fails on any change)
make build         # build ./bin/custom-gcl with the plugin compiled in
make run           # self-lint this repo with that binary
```

`make build` and `make run` need the upstream `golangci-lint` CLI on `PATH`; the
others need only Go.

Run a single test: `go test -race -run TestNowCall_Packages ./examplecheck/nowcall/`.

Each analyzer's `testdata/` is a **separate Go module**, so `./...` from the root
never touches it; `analysistest` loads it itself.

golangci-lint caches results and does not reliably notice a rebuilt plugin. After
`make build`, run `./bin/custom-gcl cache clean` before trusting `make run`.

## Architecture

- `examplecheck/plugin.go`: `register.Plugin(name, New)`. It maps the
  `.golangci.yml` `settings:` block onto each analyzer's `Settings` and lists the
  analyzers in `BuildAnalyzers`. Settings use one nested block per analyzer
  (`settings.nowcall.*`), with `*bool` fields so unset differs from an explicit
  false. `deref` flattens them to plain values, with the default next to the field.
  `GetLoadMode` returns `LoadModeTypesInfo`. Switch to `LoadModeSyntax` only if
  every analyzer works on the AST alone: it is faster, but `pass.TypesInfo` is empty.
- `examplecheck/nowcall/`: one analyzer, holding only its own domain logic.
- `examplecheck/internal/nolint/`: `//nolint` parsing (`Collect`) and suppression
  (`Info.Suppresses`), shared by every analyzer.

## Copy `nowcall` to add a check

Create a sibling package next to `nowcall/` that exposes
`NewAnalyzer(Settings) *analysis.Analyzer`. Add a settings block for it to
`Settings` in `plugin.go`, append it to `BuildAnalyzers`, and pass the plugin
`name` into its settings. The `new-analyzer` skill in `.claude/skills/` walks
through the steps.

Within the package:

- `<name>.go`: the `Settings` struct, `NewAnalyzer`, and the `checker` type that
  carries settings through the walk (no package-level mutable state). `run` walks
  the AST. Call dispatch resolves the callee through `pass.TypesInfo.Uses`, so
  aliased and dot imports still match. It honours `//nolint` only after confirming
  the call is one it would report, then hands off.
- `check.go`: the matching logic and pure helpers specific to this check.

## Removing the example

Once a real analyzer exists, delete `nowcall` in one commit:

1. Delete `<plugin>/nowcall/`, its block in `Settings`, its `nowCall()` mapper,
   its validation call in `New`, and its entry in `BuildAnalyzers`.
2. Update `plugin_internal_test.go` (expected analyzer names, `TestNew`).
3. Remove its `settings:` block from `.golangci.yml` and its row and block from
   `README.md`.
4. Replace the remaining mentions: `grep -rn nowcall --exclude-dir=.git .`
   lists them (this file, `CONTRIBUTING.md`, the `new-analyzer` skill). Point
   them at your own analyzer as the one to copy, rather than deleting the advice.
5. If no analyzer needs `pass.TypesInfo` any more, consider `LoadModeSyntax`.

## Design principles

- **An always-on baseline with no false positives; stricter checks are opt-in.**
  A check that can misfire gets its own setting and is off by default.
- **Skip what can't be resolved statically** rather than guess. A call whose
  callee doesn't resolve to a `*types.Func` is not reported.
- **Tag every diagnostic with its source.** Messages end in `(nowcall)`, or in the
  name of the setting that produced them, so users know what to configure.

## Gotcha: `//nolint` names the plugin, not the analyzer

golangci-lint knows the whole plugin as `examplecheck`, so `//nolint:examplecheck`,
`//nolint:all` or a bare `//nolint` suppresses a diagnostic. `//nolint:nowcall`
does **not**. The analyzers apply suppression themselves through `internal/nolint`
so `analysistest` behaves like golangci-lint. They can't import the plugin package
(import cycle), so `plugin.go` passes `name` down in each analyzer's settings.

## Tests

- Behaviour is verified with `analysistest` fixtures under
  `examplecheck/nowcall/testdata/`: **one package per scenario**, with `// want`
  regexps next to the expected diagnostics. The fixture is the spec, so keep it
  readable.
- A fixture with no `// want` only proves something if the analyzer would
  otherwise report there. When adding a negative fixture, break the code briefly
  and check that the test fails.
- Pure helpers and the plugin wiring have white-box `*_internal_test.go` tests.
- Aim for **100% coverage**; CI enforces 90% via `make cover-check`. When changing
  behaviour, add or update a fixture and a unit test for any new helper.

## Style

Comments explain *why* a non-obvious thing is done, not what the code plainly
says. Keep changes small: one behavioural change per PR. Update `CHANGELOG.md`
(and `README.md` when behaviour changes).

### Commit messages

Follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
`<type>[optional scope]: <description>`.

**Types**: `feat`, `fix`, `chore`, `docs`, `test`, `ci`, `refactor`, `perf`,
`style`, `build`, `revert`. Use the analyzer name as the scope where it fits,
e.g. `feat(nowcall): …`. The body explains why.
