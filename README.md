# golangci-plugin-template

A GitHub template for writing a [golangci-lint](https://golangci-lint.run)
[module plugin](https://golangci-lint.run/plugins/module-plugins/): a set of
`go/analysis` analyzers compiled into a custom golangci-lint binary.

It is a **copy-once template, not a library**. A repo generated from it owns all
of its code and has no dependency on this one. It comes with:

- a plugin shell with per-analyzer settings;
- one small example analyzer, `nowcall`, with `analysistest` fixtures;
- a Makefile, CI with a 90% coverage floor and a build-and-self-lint job, and Dependabot;
- contributor and agent guides, including a Claude Code skill for adding an analyzer.

## Use this template

1. Click **Use this template** on GitHub (or clone this repo), then in the new repo:

   ```bash
   scripts/init.sh github.com/you/widget-lint widgetcheck
   make test
   ```

   `init.sh` takes the new module path and the plugin name. The plugin name is
   what goes under `linters.settings.custom` in `.golangci.yml` and what a
   `//nolint:` directive must name. The script rewrites the module path, renames
   `examplecheck/` and its package, updates `.golangci.yml`, `.custom-gcl.yml`,
   the fixtures and the docs, resets this README and the CHANGELOG to stubs, and
   then deletes itself. It runs on macOS and Linux.

2. Replace `nowcall` with your own rule: copy the package, change the matching
   logic in `check.go`, rewrite the fixtures, and wire it into `plugin.go`. The
   [new-analyzer skill](.claude/skills/new-analyzer/SKILL.md) walks an agent
   through the same steps.

3. Build and run it: `make build` produces `./bin/custom-gcl`, and `make run`
   lints the repo with it. Both need the upstream `golangci-lint` on `PATH`.

## The example rule

`nowcall` flags `time.Now`, `time.Since` and `time.Until` in non-test code, so
code takes its time from an injected clock:

```text
service.go:12:9: time.Now reads the wall clock: use the injected clock (nowcall)
```

Calls are resolved through type information, so `clock "time"` aliases and dot
imports still match, and a `Clock` interface's own `Now` does not.

Settings are strict: an unknown key (a typo such as `include-test`) or an
invalid `packages` pattern fails the run at startup instead of being ignored.

```yaml
linters:
  enable:
    - examplecheck
  settings:
    custom:
      examplecheck:
        type: module
        settings:
          nowcall:
            enabled: true               # default true
            packages:                   # import-path patterns; empty means all
              - github.com/you/app/internal/billing/...
            include-tests: false        # default false
```

The rule is invented for the template. It is small enough to read in one sitting
and still shows the parts every analyzer needs: settings, type-based call
resolution, and fixtures.

`//nolint` is left to golangci-lint. Name the plugin, not the rule:
`//nolint:examplecheck`, `//nolint:all`, a bare `//nolint` or a file-level
directive suppresses a report, and `//nolint:nowcall` does not. The analyzers
report every finding and never read directives themselves: a diagnostic dropped
inside the plugin never reaches golangci-lint, so `nolintlint` (with
`allow-unused: false`) would call the directive unused and `run --fix` would
delete it.

## Layout

| Path                                   | What it is                                                                      |
|----------------------------------------|---------------------------------------------------------------------------------|
| `examplecheck/plugin.go`               | `register.Plugin`, the settings struct, `BuildAnalyzers` and `GetLoadMode`.     |
| `examplecheck/nowcall/nowcall.go`      | `Settings`, `NewAnalyzer`, the `checker`, the AST walk and call dispatch.       |
| `examplecheck/nowcall/check.go`        | The matching logic.                                                             |
| `examplecheck/nowcall/testdata/`       | `analysistest` fixtures: a separate module, one package per scenario.           |
| `.custom-gcl.yml`                      | Tells `golangci-lint custom` which plugins to compile in.                       |
| `.golangci.yml`                        | Example consumer config; also self-lints this repo.                             |
| `docs/`                                | Recipes, e.g. matching a third-party library through a stub module.             |
| `scripts/init.sh`                      | Renames the template. Deleted after it runs.                                    |
| `CLAUDE.md` (`AGENTS.md` links to it)  | Guide for coding agents.                                                        |
| `.claude/skills/new-analyzer/`         | Skill that scaffolds a new analyzer from `nowcall`.                             |

## Shared or local

The analyzer code is the same either way. What changes is where it lives and how
`.custom-gcl.yml` finds it.

- **Shared:** the plugin is its own module with tagged releases. Each consumer
  pins a `version:` in its `.custom-gcl.yml`.
- **Local:** copy the plugin folder into the repo it checks, for example under
  `tools/linters/`, rewrite its import paths to that repo's module, and point
  `.custom-gcl.yml` at it with `path:`. Don't put it under an `internal/`
  directory: golangci-lint imports the plugin from its own module, and Go
  refuses that import ("use of internal package not allowed").

<table>
<tr><th>Shared (its own module)</th><th>Local (inside the consumer repo)</th></tr>
<tr><td>

```yaml
version: v2.15.0
name: custom-gcl
destination: ./bin
plugins:
  - module: 'github.com/you/widget-lint'
    import: 'github.com/you/widget-lint/widgetcheck'
    version: v0.1.0
```

</td><td>

```yaml
version: v2.15.0
name: custom-gcl
destination: ./bin
plugins:
  - module: 'github.com/you/app'
    import: 'github.com/you/app/tools/linters/widgetcheck'
    path: '.'
```

</td></tr>
</table>

Rule of thumb: would another repo with the same dependency want the rule
unchanged? Then make it shared. If the rule encodes one codebase's conventions,
keep it local.

## Checking a third-party library

Most useful rules are about a library. The analyzer should not import it: match
by package path through `go/types`, and keep two extra modules:

- **A stub module** that declares only the library's types and functions the
  analyzer matches, under the library's own module path. Each fixture module
  pulls it in with a `replace`, so fixtures build offline.
- **A conformance module** that imports the real library and asserts, at compile
  time, every shape the stub promises. CI builds the assertions against both the
  real library and the stub, and Dependabot bumps the library, so drift fails
  the bump PR.

[docs/third-party-library.md](docs/third-party-library.md) has the recipe: the
`go.mod` files, the Makefile target, the CI job and the Dependabot entry. This
template ships no stub because `nowcall` only uses the standard library.

## Rolling it out

Notes from running a plugin built from this template on a real codebase.

**Pin the toolchain and the golangci-lint version.** The custom binary can only
load code for a Go version no newer than the one it was built with: a binary
built with an older Go fails on a newer-Go module (`file requires newer Go
version`, or "the Go language version used to build golangci-lint is lower than
the targeted Go version"). In the consumer repo, build and run with the Go
version its `go.mod` declares, and fetch golangci-lint at the version
`.custom-gcl.yml` pins, so no global install is needed:

```make
# Go version from go.mod, golangci-lint version from .custom-gcl.yml.
GO_VERSION  := $(shell awk '/^go / {print $$2}' go.mod)
GCL_VERSION := $(shell awk '/^version:/ {print $$2}' .custom-gcl.yml)
# +auto: use at least GO_VERSION, newer if golangci-lint itself needs it.
export GOTOOLCHAIN := go$(GO_VERSION)+auto

bin/custom-gcl: .custom-gcl.yml go.mod
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GCL_VERSION) custom

.PHONY: lint
lint: bin/custom-gcl
	./bin/custom-gcl run
```

`GOTOOLCHAIN` needs a full version (`go 1.25.0`, not `go 1.25`); if `go.mod`
has a `toolchain` line, use that instead. The `+auto` matters when `go.mod` is
older than the Go that golangci-lint requires: a plain `GOTOOLCHAIN=go1.23.0`
can't build it at all.

**Count everything on a first run.** golangci-lint shows at most three issues
with the same message by default (`max-same-issues: 3`), and a rule's
diagnostics usually share one. To measure how many findings a rule really has,
pass `--max-same-issues=0 --max-issues-per-linter=0`.

**Run the whole tree in CI.** A check that passes analysis facts between
packages can report a finding in one package because of a change in another, on
a line nobody touched. A pre-commit hook that uses `--new-from-rev` (or lints
only the changed packages) keeps only findings on changed lines and hides those,
so keep a full-tree run in CI.

## Development

```bash
make help          # list targets
make test          # go test -race -v ./...
make cover-check   # tests + coverage gate (fails below 90%)
make vet
make build && make run
```

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
