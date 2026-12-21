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

**Build and lint with one Go toolchain.** A custom binary can only load code and
a standard library no newer than the Go it was built with. Otherwise it
fails with `file requires newer Go version`, "the Go language version used to
build golangci-lint is lower than the targeted Go version", or a `typecheck`
error inside the standard library. A `golangci-lint` already on `PATH` was
built with whatever Go its installer had, which is how this usually happens.
So fetch golangci-lint at the version `.custom-gcl.yml` pins through `go run`,
which compiles it with your current Go and needs no global install:

```make
# golangci-lint version from .custom-gcl.yml; built by the same Go you lint with.
GCL_VERSION := $(shell awk '/^version:/ {print $$2}' .custom-gcl.yml)

bin/custom-gcl: .custom-gcl.yml go.mod
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GCL_VERSION) custom

.PHONY: lint
lint: bin/custom-gcl
	./bin/custom-gcl run
```

If your local Go is older than your `go.mod`, set
`GOTOOLCHAIN=go<go.mod version>+auto` (a full version such as `go1.25.0+auto`;
use the `toolchain` line if `go.mod` has one) for both the build and the run,
never for the build alone. A binary built with one Go and run against a newer
Go's standard library fails the same way. `go.mod` is a prerequisite so a Go
bump rebuilds the binary.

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
