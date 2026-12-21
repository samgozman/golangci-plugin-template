# Checking a third-party library

Most useful rules are about a library: "always pass a timeout to this client",
"never build this type from a float". The analyzer must not import the library:
it matches the library's functions and types by package path through `go/types`.
The fixtures, though, need code that imports it. This recipe keeps them offline
and in step with the real library through two extra modules.

Below, `<plugin>` is the plugin directory, `<rule>` an analyzer that matches the
library, `example.com/lib` the library's module path, and `<lib>` a short name
for it.

```text
<plugin>/internal/<lib>stub/   stub module: module example.com/lib
<plugin>/<rule>/testdata/      fixture module: requires and replaces example.com/lib
conformance/                   conformance module: requires the real example.com/lib
```

## 1. The stub module

`<plugin>/internal/<lib>stub/go.mod` declares the **library's own module path**,
so fixtures import it under its real name:

```go
// Offline stand-in for example.com/lib, wired into each fixture module with a
// replace directive. It is its own module, so the root module's ./... never
// builds it. conformance/ checks these signatures against the real library.
module example.com/lib

go 1.23.0
```

Next to it, declare only what the analyzers match and what the fixtures need
around it, with the real signatures and placeholder bodies:

- Mirror the real package layout: one stub package per real package, with the
  same import paths.
- Keep the real kinds: a struct stays a struct and a value type stays a value
  type, and a type alias stays an alias (`type T = other.T`). An analyzer that
  passes against a different shape is testing nothing. Call `types.Unalias`
  before matching a named type, so an alias in either the library or user code
  still matches.
- Generic functions and types stay generic, so the analyzer's `Origin()` handling
  is exercised.

## 2. The fixture module

Each `<rule>/testdata/go.mod` requires the library at `v0.0.0` and replaces it
with the stub:

```go
// analysistest fixture module. The replace points example.com/lib at a local
// stub, so fixtures resolve offline and in IDEs.
module <rule>fixtures

go 1.23.0

require example.com/lib v0.0.0

replace example.com/lib => ../../internal/<lib>stub
```

A local `replace` needs no `go.sum`. `make tidy` covers every module, so a stale
`require` or `replace` fails CI.

Add an `aliased` fixture that imports the library under another name
(`l "example.com/lib"`), plus `dotimport` if the rule can see dot imports.

## 3. The conformance module

`conformance/` is a module that imports the **real** library and states, at
compile time, every shape the stub promises:

```go
// Package conformance is a compile-time contract test against the real
// example.com/lib. Each assignment stops compiling if the library changes a
// signature the analyzers or the stub rely on. Keep it in sync with
// <plugin>/internal/<lib>stub.
package conformance

import "example.com/lib"

var (
	_ func(string, int) (lib.Client, error) = lib.Dial             // function
	_ func(lib.Client, string) error         = lib.Client.Send      // value receiver
	_ func(*lib.Client) error                = (*lib.Client).Close  // pointer receiver
)
```

`conformance/go.mod` requires the real version you support.

### Check both sides

Build the assertions twice: against the real library, and against the stub
through a throwaway `go.mod` with a `replace`. The second build proves the stub
itself satisfies what conformance claims, so neither side can drift alone:

```make
STUB := $(CURDIR)/<plugin>/internal/<lib>stub

.PHONY: conformance
conformance: ## Build the conformance module against the real library and the stub
	go -C conformance build ./...
	@tmp=$$(mktemp -d) && trap 'rm -rf "$$tmp"' EXIT && \
		go -C conformance mod edit -replace "example.com/lib=$(STUB)" -print > "$$tmp/go.mod" && \
		echo "go -C conformance build -modfile=<tmp>/go.mod ./...  (lib => stub)" && \
		go -C conformance build -modfile="$$tmp/go.mod" ./...
```

### CI and Dependabot

Add a job to `.github/workflows/ci.yml`:

```yaml
  conformance:
    name: Library conformance
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - uses: actions/setup-go@v7
        with:
          go-version: stable
      # Fails if the real library's signatures drift from the stub.
      - run: make conformance
```

Then add an entry to `.github/dependabot.yml`, so a library release opens a PR
that runs the job:

```yaml
  - package-ecosystem: gomod
    directory: "/conformance"
    schedule:
      interval: weekly
```

When a bump PR fails, update the stub, the conformance assertions and the
analyzer's matching table together.

[temporalcheck-lint](https://github.com/samgozman/temporalcheck-lint) uses this
layout: see its [`internal/sdkstub`](https://github.com/samgozman/temporalcheck-lint/tree/main/temporalcheck/internal/sdkstub)
and [`conformance/`](https://github.com/samgozman/temporalcheck-lint/tree/main/conformance).
