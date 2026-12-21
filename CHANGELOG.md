# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.1] - 2026-12-21

### Fixed

- README "Rolling it out": the Makefile snippet no longer exports
  `GOTOOLCHAIN=go<go.mod>+auto` for every target. It builds golangci-lint
  through `go run` with the same Go that lints, and pins `GOTOOLCHAIN` only
  when the local Go is older than `go.mod`, for build and run together. A
  binary built with one Go and run against a newer Go's standard library fails
  with a `typecheck` error, and the old export also moved tests off the local Go.

## [0.3.0] - 2026-12-21

### Added

- README "Rolling it out" notes: a Makefile that pins the Go toolchain and the
  golangci-lint version, counting every finding on a first run, and keeping a
  full-tree run in CI for checks that use analysis facts.

### Removed

- The `internal/nolint` helper and the analyzers' `Plugin` setting it needed.

### Fixed

- Analyzers no longer drop diagnostics under `//nolint` themselves; golangci-lint
  applies the directives. Before, `nolintlint` with `allow-unused: false`
  reported every such directive as unused, and `golangci-lint run --fix` deleted
  them, after which the findings came back. In plain `analysistest` runs a line
  with `//nolint` is now reported.

## [0.2.0] - 2026-12-21

### Changed

- golangci-lint is pinned to v2.15.0 (v2.12.2 can't read Go 1.27 export data).
  The version is set only in `.custom-gcl.yml`; CI reads it from there and
  self-lints with stable Go.
- `nowcall` resolves callees with `typeutil.Callee`, so parenthesised callees
  such as `(time.Now)()` are reported, and generic callees match through `Origin`.
- An invalid `nowcall.packages` pattern (empty, or `...` mid-path) is a config
  error at startup.
- The fixture module is named after the analyzer (`nowcallfixtures`), so copied
  analyzers don't clash.
- `make tidy` tidies every module, including `testdata/` fixture modules, and CI
  fails on any change.
- `scripts/init.sh` writes a README with rules, install, settings and `//nolint`
  sections.

### Fixed

- `//nolint // reason` now counts as a bare `//nolint`, as in golangci-lint.
- A `//nolint` on its own line now covers the declaration or statement below it,
  as in golangci-lint.

### Added

- `docs/third-party-library.md`: the stub module, conformance module, Makefile
  target, CI job and Dependabot entry for rules about a library.
- Docs for removing the example, bumping the toolchain, shared settings, config
  validation, matching beyond calls, and proving negative fixtures. The
  `new-analyzer` skill has a fuller fixture checklist and fits spec-driven runs.

## [0.1.0] - 2026-12-19

### Added

- Plugin shell `examplecheck` with per-analyzer settings and the type-info load mode.
- Example analyzer `nowcall`: flags `time.Now`, `time.Since` and `time.Until`
  outside tests, with `enabled`, `packages` and `include-tests` settings.
- Shared `internal/nolint` helper that takes the plugin name as a parameter.
- `analysistest` fixtures, one package per scenario.
- Makefile, CI (tests on the go.mod floor and stable, coverage gate, tidy check,
  build and self-lint), and Dependabot for Go modules and GitHub Actions.
- `scripts/init.sh` to rename the template, and a CI workflow that tests it on
  Linux and macOS.
- README, CONTRIBUTING, agent guide (`CLAUDE.md`, linked as `AGENTS.md`) and a
  `new-analyzer` skill.

[Unreleased]: https://github.com/samgozman/golangci-plugin-template/compare/v0.3.1...HEAD
[0.3.1]: https://github.com/samgozman/golangci-plugin-template/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/samgozman/golangci-plugin-template/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/samgozman/golangci-plugin-template/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/samgozman/golangci-plugin-template/releases/tag/v0.1.0
