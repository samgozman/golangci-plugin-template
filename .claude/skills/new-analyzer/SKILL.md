---
name: new-analyzer
description: Scaffold a new analyzer in this golangci-lint plugin by copying nowcall, wiring it into plugin.go and its settings, and adding analysistest fixtures. Use when asked to add a new check, rule or analyzer.
---

# New analyzer

Add a check to this plugin by copying the `nowcall` example. Read `CLAUDE.md`
first for the architecture and design principles.

## 1. Pin down the rule

Settle these before writing code. Take what the request or its spec already
answers; ask the user only about the rest. If the run is spec-driven and nobody
is there to ask, pick the conservative answer (opt-in, fewer reports), note the
choice in the PR, and go on.

1. **The rule.** What is flagged, the message, and the fix. Choose a short
   lower-case analyzer name; it is also the default diagnostic tag.
2. **The scenarios.** What must be reported, and what looks similar but must
   not be. Each becomes a fixture package (see step 4).
3. **The node kinds.** Calls, operators (`*ast.BinaryExpr`), conversions,
   assignments (`*ast.AssignStmt`, `*ast.IncDecStmt`), declarations or types.
   Each gets a case in `run`'s type switch and its own check method.
4. **The load mode.** Does it need type information, or only the syntax tree
   (comments, layout, naming)? The plugin has one load mode for all analyzers;
   use `LoadModeSyntax` only if every analyzer works without `pass.TypesInfo`.
5. **Settings.** On by default or opt-in? Which options? A rule that can produce
   false positives is opt-in. Is an option shared with other analyzers?
6. **A third-party library?** If the rule matches one, follow
   `docs/third-party-library.md` for the stub and conformance modules.

## 2. Copy the package

Below, `<plugin>` is the plugin directory (the one holding `plugin.go`) and
`<name>` is the new analyzer.

1. Copy `<plugin>/nowcall/` to `<plugin>/<name>/`. Rename `nowcall.go` and
   `nowcall_test.go`, and the package clause. Keep `nowcall_internal_test.go`
   only if you keep a pure helper it tests (`matchesPackage`, `validPattern`);
   otherwise write one for your own helpers.
2. In `<name>.go`, keep the shape: `Settings`, `Validate`,
   `NewAnalyzer`, the `checker`, `run`, the check methods and `report`. Change the
   `Doc`, the node kinds in `run`, and the settings.
3. Put the matching logic in `check.go`, and set `name` to `<name>`. Pass `name`
   as the tag to `report`, or the setting's key when a diagnostic comes from a
   particular setting.
   Report every finding: don't skip a node because of a `//nolint` comment.
   golangci-lint applies the directives; a diagnostic the analyzer drops never
   reaches it, so `nolintlint` calls the directive unused and `--fix` deletes it.
4. In `testdata/go.mod`, rename the module to `<name>fixtures` (and every import
   path in `<name>_test.go`). Module names must differ between analyzers.
5. Delete `testdata/` scenarios that don't apply.

Matching patterns worth knowing:

- Resolve callees with `typeutil.Callee(pass.TypesInfo, call)` and call
  `Origin()` on the `*types.Func`, so generic and parenthesised callees match.
- Call `types.Unalias` on a type before asserting `*types.Named`, then compare
  `named.Obj().Pkg().Path()` and `named.Obj().Name()`. Methods on another
  package's named type are matched via the `Recv()` type of the method's
  `*types.Signature`, put through the same steps.
- For operators and conversions use `pass.TypesInfo.TypeOf(expr)`, and
  `pass.TypesInfo.Types[call.Fun].IsType()` to tell a conversion from a call.
- If an operand's origin can't be resolved statically, don't report.

## 3. Wire it into the plugin

In `<plugin>/plugin.go`:

1. Add a `<Name>Settings` struct with pointer fields (`*bool`, `*string`) and
   `json` tags in kebab case, and add it to `Settings` with its own json key.
   The Go field and key don't have to equal the analyzer name; pick ones that
   don't collide with a shared top-level option (e.g. a shared `money-types`
   list next to a `moneytypes` block is confusing: rename one).
2. Add a `<name>()` mapper that returns the analyzer's `Settings`, passing
   each setting through `deref` with its default, and any shared top-level
   options.
3. Call its `Validate()` in `New`, and append `<name>.NewAnalyzer(p.<name>())`
   to `BuildAnalyzers`.
4. Change `GetLoadMode` only if step 1 decided so.

In `plugin_internal_test.go`, add `<name>` to the expected analyzer names and
its settings to `TestNew`. Document the settings in `.golangci.yml`, and note
that unknown keys are rejected.

## 4. Fixtures

Under `<plugin>/<name>/testdata/`, add one package per scenario, with `// want`
regexps on the reported lines, and a `Test<Name>_<Scenario>` per settings
combination in `<name>_test.go`. Cover:

- `flagged`: every form the rule reports.
- `benign`: look-alikes that must not be reported (same name in another
  package, a local function or method with the same name, a method on a
  different type, the right type reached another way).
- `aliased` and `dotimport`: the package under another name, and dot-imported.
- `traced`: a value that reaches the reported spot through a local variable,
  if the rule follows values; and `unknown`: a value of unknown origin (a
  parameter, a call result), which is not reported.
- `disabled` (if the rule can be turned off), and for an opt-in rule, an
  enabled rule with empty config that reports nothing.
- `tests` and `includetests` if the rule skips `_test.go` files.
- No `//nolint` scenarios: `analysistest` doesn't apply directives, and the
  analyzer must not either. `nowcall`'s `nolint` fixture pins that a directive
  doesn't hide a diagnostic. Drop the copy of it (and its test) from your
  package; adapt it to your analyzer only when you delete `nowcall`.

Every fixture without a `// want` must be proven: break the analyzer so it
would report there, run the test, and restore. A break that doesn't compile
also fails the test and proves nothing, so check the failure is
`unexpected diagnostic`. A reliable break is to make the matcher accept
everything:

```bash
# e.g. in check.go, temporarily make the matcher `return true`, then:
go test -run 'Test<Name>' ./<plugin>/<name>/ 2>&1 | grep -c 'unexpected diagnostic'
git checkout -- <plugin>/<name>/check.go
```

## 5. Check

```bash
make cover-check   # 100% is the aim, 90% the floor
make vet
make tidy && git status --porcelain   # must print nothing
```

Optional locally (CI's `lint` job runs it; it needs the golangci-lint CLI and
a few hundred MB of disk):

```bash
make build && ./bin/custom-gcl cache clean && make run
```

Add a `CHANGELOG.md` entry under `Unreleased`, and a section for the rule in
`README.md` (what it reports, an example diagnostic, its settings).
