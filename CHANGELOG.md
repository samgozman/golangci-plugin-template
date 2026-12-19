# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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

[Unreleased]: https://github.com/samgozman/golangci-plugin-template/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/samgozman/golangci-plugin-template/releases/tag/v0.1.0
