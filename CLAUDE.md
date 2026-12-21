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
  false. A mapper per analyzer (`nowCall()`) flattens them to plain values with
  `deref`, with the default next to the field. `New` decodes and validates the
  settings: `register.DecodeSettings` rejects unknown keys, and each analyzer's
  `Settings.Validate` rejects values that can't be meant. That is the only place
  a config error can surface, since `NewAnalyzer` has no error return. An option
  several analyzers share is a top-level field of `Settings`, passed into each
  analyzer's settings by its mapper. `GetLoadMode` returns `LoadModeTypesInfo`. Switch to `LoadModeSyntax` only if
  every analyzer works on the AST alone: it is faster, but `pass.TypesInfo` is empty.
- `examplecheck/nowcall/`: one analyzer, holding only its own domain logic.
- `examplecheck/internal/` (create it when needed) is where logic shared by
  several analyzers goes (a type
  matcher, a value tracer). Each such package gets its own white-box tests; don't
  rely on the analyzers' fixtures to cover it. If several need to type-check a
  snippet in tests, give them one shared helper rather than a copy each.
- `docs/`: recipes, e.g. `third-party-library.md` for rules about a library.

## Copy `nowcall` to add a check

Create a sibling package next to `nowcall/` that exposes
`NewAnalyzer(Settings) *analysis.Analyzer`. Add a settings block for it to
`Settings` in `plugin.go` with a mapper, validate it in `New`, and append it to
`BuildAnalyzers`. The `new-analyzer` skill in `.claude/skills/` walks
through the steps.

Within the package:

- `<name>.go`: the `Settings` struct and `Validate`, `NewAnalyzer`, and the
  `checker` type that carries settings through the walk (no package-level mutable
  state). `run` walks the AST and dispatches on a node type switch: one case and
  one check method per node kind (calls, binary expressions, assignments...).
  `checkCall` resolves the callee with `typeutil.Callee` and `Origin()`, so
  aliased, dot-imported, parenthesised and generic callees still match. It then calls
  `report` with the tag; it never looks at `//nolint` (see the gotcha below).
- `check.go`: the analyzer `name`, the matching logic and pure helpers specific
  to this check.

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
  callee doesn't resolve to a `*types.Func` is not reported. Call `types.Unalias`
  before asserting `*types.Named`, so aliases neither hide a match nor make one.
- **Tag every diagnostic with its source.** `report` appends the tag: `(nowcall)`,
  or the name of the setting that produced the diagnostic, so users know what to
  configure.
- **Report every finding; never self-suppress.** golangci-lint applies
  `//nolint`. An analyzer that drops a diagnostic under a directive hides it from
  golangci-lint too, so `nolintlint` (`allow-unused: false`) calls the directive
  unused and `golangci-lint run --fix` deletes it, after which the finding comes
  back.
- **Reject bad config loudly.** Unknown keys and invalid values fail at startup;
  never fall back silently.

## Gotcha: `//nolint` names the plugin, not the analyzer

golangci-lint knows the whole plugin as `examplecheck`, the name registered in
`plugin.go`, and its nolint processor matches directives against that name. So
`//nolint:examplecheck`, `//nolint:all`, a bare `//nolint` or a file-level
directive suppresses a diagnostic, and `//nolint:nowcall` does **not** (golangci-lint
warns about an unknown linter). The analyzers don't parse directives at all, so
plain `analysistest` runs ignore `//nolint`: a fixture line with a directive
still needs its `// want`.

## Tests

- Behaviour is verified with `analysistest` fixtures under
  `examplecheck/nowcall/testdata/`: **one package per scenario**, with `// want`
  regexps next to the expected diagnostics. The fixture is the spec, so keep it
  readable.
- To check `//nolint` behaviour, build the binary (`make build`) and run it on
  a module with the directive; `analysistest` does not apply directives.
- A fixture with no `// want` only proves something if the analyzer would
  otherwise report there. When adding a negative fixture, break the analyzer
  briefly (e.g. make the matcher accept everything) and check the test fails with
  `unexpected diagnostic`. A break that doesn't compile fails too, but proves
  nothing.
- Each fixture module is named `<analyzer>fixtures`, so modules never clash.
  The fixture checklist is in the `new-analyzer` skill.
- Pure helpers and the plugin wiring have white-box `*_internal_test.go` tests.
- Aim for **100% coverage**; CI enforces 90% via `make cover-check`. When changing
  behaviour, add or update a fixture and a unit test for any new helper.

## Style

Comments explain *why* a non-obvious thing is done, not what the code plainly
says. Keep changes small: one behavioural change per PR. Add a `CHANGELOG.md`
entry for anything a user of the plugin would notice (rules, messages, settings,
the golangci-lint version), and update `README.md` when
behaviour changes. Internal-only changes (tests, CI, refactors, docs for
contributors) need no entry.

### Commit messages

Follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
`<type>[optional scope]: <description>`.

**Types**: `feat`, `fix`, `chore`, `docs`, `test`, `ci`, `refactor`, `perf`,
`style`, `build`, `revert`. Use the analyzer name as the scope where it fits,
e.g. `feat(nowcall): …`. The body explains why.
