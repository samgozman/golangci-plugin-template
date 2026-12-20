// Package nowcall flags direct reads of the wall clock (time.Now, time.Since,
// time.Until) in code that should take its time from an injected clock.
package nowcall

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/samgozman/golangci-plugin-template/examplecheck/internal/nolint"
)

// Settings configures the nowcall analyzer.
type Settings struct {
	// Plugin is the name golangci-lint registers the plugin under; a //nolint
	// directive must name it (not the analyzer) to suppress a diagnostic.
	Plugin       string
	Enabled      bool
	Packages     []string // import-path patterns to limit the rule to; empty means all
	IncludeTests bool     // also check _test.go files
}

// Validate rejects settings that can't be what the user meant. The plugin calls
// it before NewAnalyzer, which has no error return.
func (s Settings) Validate() error {
	for _, p := range s.Packages {
		if !validPattern(p) {
			return fmt.Errorf("packages: invalid pattern %q: use an import path, or one ending in /... to include subpackages", p)
		}
	}
	return nil
}

// NewAnalyzer builds the nowcall analyzer for the given settings.
func NewAnalyzer(settings Settings) *analysis.Analyzer {
	c := &checker{settings: settings}
	return &analysis.Analyzer{
		Name: name,
		Doc:  "flag time.Now, time.Since and time.Until calls in code that should use an injected clock",
		URL:  "https://github.com/samgozman/golangci-plugin-template",
		Run:  c.run,
	}
}

// checker threads the settings through the AST walk, so the analyzer keeps no
// package-level state and two configurations can run side by side.
type checker struct {
	settings Settings
}

func (c *checker) run(pass *analysis.Pass) (any, error) {
	if !c.settings.Enabled || !matchesPackage(c.settings.Packages, pass.Pkg.Path()) {
		return nil, nil
	}

	for _, file := range pass.Files {
		if !c.settings.IncludeTests && strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			continue
		}

		directives := nolint.Collect(c.settings.Plugin, pass.Fset, file)
		ast.Inspect(file, func(n ast.Node) bool {
			// One case per node kind the rule inspects. A rule about operators,
			// conversions or assignments adds *ast.BinaryExpr, *ast.AssignStmt,
			// *ast.IncDecStmt and so on here, each with its own check method.
			switch n := n.(type) {
			case *ast.CallExpr:
				c.checkCall(pass, directives, n)
			}
			return true
		})
	}

	return nil, nil
}

func (c *checker) checkCall(pass *analysis.Pass, directives nolint.Info, call *ast.CallExpr) {
	// Resolve through type information, not source text, so aliased and dot
	// imports still match and a local Now method or function does not.
	// typeutil.Callee also sees through parentheses and explicit instantiation
	// (pkg.F[int](x)); a call through a func-typed variable is not a *types.Func
	// and is skipped. Origin maps an instantiated generic function back to its
	// declaration, so matching by package and name works for generic callees.
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok {
		return
	}
	fn = fn.Origin()
	if !isClockRead(fn) {
		return
	}

	// Honor //nolint only after confirming the call is one we would report.
	if directives.Suppresses(pass.Fset, call) {
		return
	}

	report(pass, call, name, "time.%s reads the wall clock: use the injected clock", fn.Name())
}

// report emits a diagnostic ending in its source tag in parentheses: the
// analyzer name, or the name of the setting that produced it, so users know
// what to configure. Pass the tag per call when a rule has several settings.
func report(pass *analysis.Pass, node ast.Node, tag, format string, args ...any) {
	pass.Reportf(node.Pos(), format+" (%s)", append(args, tag)...)
}
