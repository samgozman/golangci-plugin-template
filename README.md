# golangci-plugin-template

A GitHub template for writing a [golangci-lint](https://golangci-lint.run)
[module plugin](https://golangci-lint.run/plugins/module-plugins/): a set of
`go/analysis` analyzers compiled into a custom golangci-lint binary.

It is a **copy-once template, not a library**. A repo generated from it owns all
of its code and has no dependency on this one. It comes with:

- a plugin shell with per-analyzer settings;
- one small example analyzer, `nowcall`, with `analysistest` fixtures;
- a shared `//nolint` helper, so suppression also works in plain `analysistest` runs;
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
resolution, `//nolint` handling, and fixtures.

## Layout

| Path                                   | What it is                                                                      |
|----------------------------------------|---------------------------------------------------------------------------------|
| `examplecheck/plugin.go`               | `register.Plugin`, the settings struct, `BuildAnalyzers` and `GetLoadMode`.     |
| `examplecheck/nowcall/nowcall.go`      | `Settings`, `NewAnalyzer`, the `checker`, the AST walk and call dispatch.       |
| `examplecheck/nowcall/check.go`        | The matching logic.                                                             |
| `examplecheck/nowcall/testdata/`       | `analysistest` fixtures: a separate module, one package per scenario.           |
| `examplecheck/internal/nolint/`        | `//nolint` parsing and suppression, shared by every analyzer.                   |
| `.custom-gcl.yml`                      | Tells `golangci-lint custom` which plugins to compile in.                       |
| `.golangci.yml`                        | Example consumer config; also self-lints this repo.                             |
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
version: v2.12.2
name: custom-gcl
destination: ./bin
plugins:
  - module: 'github.com/you/widget-lint'
    import: 'github.com/you/widget-lint/widgetcheck'
    version: v0.1.0
```

</td><td>

```yaml
version: v2.12.2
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

Most useful rules are about a library: "always pass a timeout to this client",
"this call's arguments must match that function". The analyzer should not import
the library. Match by package path through `go/types` instead, and keep two
extra modules:

- **A stub module** that declares only the library's types and functions the
  analyzer matches. Each fixture module pulls it in with a `replace` directive,
  so fixtures build offline and fast. Mirror the real package layout, including
  type aliases, or the tests pass against a shape the real library doesn't have.
- **A conformance module** that imports the real library and asserts, at compile
  time, that every shape the stub promises still exists. CI builds it, and
  Dependabot bumps the library there, so drift fails the bump PR.

[temporalcheck-lint](https://github.com/samgozman/temporalcheck-lint) uses this
pattern: see its [`internal/sdkstub`](https://github.com/samgozman/temporalcheck-lint/tree/main/temporalcheck/internal/sdkstub)
and [`conformance/`](https://github.com/samgozman/temporalcheck-lint/tree/main/conformance).
This template ships no stub because `nowcall` only uses the standard library.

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
