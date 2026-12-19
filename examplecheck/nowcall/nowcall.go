// Package nowcall flags direct reads of the wall clock (time.Now, time.Since,
// time.Until) in code that should take its time from an injected clock.
package nowcall

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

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

// NewAnalyzer builds the nowcall analyzer for the given settings.
func NewAnalyzer(settings Settings) *analysis.Analyzer {
	c := &checker{settings: settings}
	return &analysis.Analyzer{
		Name: "nowcall",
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
			if call, ok := n.(*ast.CallExpr); ok {
				c.checkCall(pass, directives, call)
			}
			return true
		})
	}

	return nil, nil
}

func (c *checker) checkCall(pass *analysis.Pass, directives nolint.Info, call *ast.CallExpr) {
	var id *ast.Ident
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr: // time.Now(), or t.Now() with an aliased import
		id = fun.Sel
	case *ast.Ident: // Now() through a dot import
		id = fun
	default:
		return
	}

	// Resolve via Uses (not source text) so aliased and dot imports still match,
	// and a local Now method or function does not.
	fn, ok := pass.TypesInfo.Uses[id].(*types.Func)
	if !ok || !isClockRead(fn) {
		return
	}

	// Honor //nolint only after confirming the call is one we would report.
	if directives.Suppresses(pass.Fset, call) {
		return
	}

	pass.Reportf(call.Pos(), "time.%s reads the wall clock: use the injected clock (%s)", fn.Name(), tag)
}
