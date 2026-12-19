---
name: new-analyzer
description: Scaffold a new analyzer in this golangci-lint plugin by copying nowcall, wiring it into plugin.go and its settings, and adding analysistest fixtures. Use when asked to add a new check, rule or analyzer.
---

# New analyzer

Add a check to this plugin by copying the `nowcall` example. Read `CLAUDE.md`
first for the architecture and design principles.

## 1. Ask first

Before writing code, ask the user for anything the request doesn't already say:

1. **The rule.** What is flagged, what message is shown, and what the fix is.
   Choose a short lower-case analyzer name; it also becomes the diagnostic tag.
2. **The scenarios.** What must be reported, and what looks similar but must
   not be. Each becomes a fixture package.
3. **The load mode.** Does the rule need type information (resolving calls,
   types, imports) or only the syntax tree (comments, layout, naming)? The plugin
   has one load mode for all analyzers. Use `LoadModeSyntax` only if every
   analyzer works without `pass.TypesInfo`.
4. **Settings.** Is the rule on by default or opt-in? Which options does it take?
   A rule that can produce false positives should be opt-in.

## 2. Copy the package

Below, `<plugin>` is the plugin directory (the one holding `plugin.go`) and
`<name>` is the new analyzer.

1. Copy `<plugin>/nowcall/` to `<plugin>/<name>/`. Rename `nowcall.go`,
   `nowcall_test.go` and `nowcall_internal_test.go`, and the package clause.
2. In `<name>.go`, keep the shape: `Settings` (including `Plugin`), `NewAnalyzer`,
   the `checker`, `run` and call dispatch. Change the analyzer `Name`, `Doc`, the
   node types it inspects, and the settings.
3. Put the matching logic in `check.go`, and set `tag` to `<name>` or to the
   setting that produced the diagnostic.
4. Delete `testdata/` scenarios that don't apply. Keep `testdata/go.mod`.

## 3. Wire it into the plugin

In `<plugin>/plugin.go`:

1. Add a `<Name>Settings` struct with pointer fields (`*bool`, `*string`) and
   `json` tags in kebab case, and add it to `Settings` as `json:"<name>"`.
2. Append `<name>.NewAnalyzer(...)` to `BuildAnalyzers`, passing `Plugin: name`
   and each setting through `deref` with its default.
3. Change `GetLoadMode` only if step 1 decided so.

In `plugin_internal_test.go`, add `<name>` to the expected analyzer names and
its settings to `TestNew`. Document the settings in `.golangci.yml`.

## 4. Fixtures

Under `<plugin>/<name>/testdata/`, add one package per scenario from step 1,
with `// want` regexps on the reported lines. Always include `disabled` (if the
rule can be turned off) and the `nolint`, `nolintall` and `nolintfile` cases.
Add a `Test<Name>_<Scenario>` per settings combination in `<name>_test.go`.

For every negative fixture, break the code briefly and check the test fails, so
the fixture proves something.

## 5. Check

```bash
make cover-check   # 100% is the aim, 90% the floor
make vet
make tidy && git diff --exit-code go.mod go.sum
make build && ./bin/custom-gcl cache clean && make run
```

Add a `CHANGELOG.md` entry under `Unreleased` and describe the rule in `README.md`.
