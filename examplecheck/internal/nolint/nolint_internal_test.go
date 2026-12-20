package nolint

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

const plugin = "examplecheck"

func TestDirective(t *testing.T) {
	tests := []struct {
		name string
		text string
		want bool
	}{
		{"bare nolint", "//nolint", true},
		{"nolint all", "//nolint:all", true},
		{"names the plugin", "//nolint:examplecheck", true},
		{"plugin in a list", "//nolint:gocritic,examplecheck,godot", true},
		{"plugin with explanation", "//nolint:examplecheck // intentional", true},
		{"bare with explanation", "//nolint // generated", true},
		{"bare with spaced text", "//nolint all of it", true},
		{"spaces around names", "//nolint: examplecheck , gocritic", true},
		{"names an analyzer, not the plugin", "//nolint:nowcall", false},
		{"other linters only", "//nolint:gocritic,godot", false},
		{"not a nolint", "// nolint is mentioned in prose", false},
		{"lookalike prefix", "//nolintfoo:examplecheck", false},
		{"plain comment", "// just a comment", false},
		{"block comment", "/* nolint:examplecheck */", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := directive(plugin, tt.text); got != tt.want {
				t.Errorf("directive(%q, %q) = %v, want %v", plugin, tt.text, got, tt.want)
			}
		})
	}
}

// An empty plugin name must not turn an empty list entry into a match; only
// the bare and all forms still suppress.
func TestDirective_EmptyPluginName(t *testing.T) {
	tests := []struct {
		text string
		want bool
	}{
		{"//nolint", true},
		{"//nolint:all", true},
		{"//nolint:", false},
		{"//nolint:gocritic,", false},
		{"//nolint:examplecheck", false},
	}

	for _, tt := range tests {
		if got := directive("", tt.text); got != tt.want {
			t.Errorf("directive(\"\", %q) = %v, want %v", tt.text, got, tt.want)
		}
	}
}

// parseFile parses src and returns its fset and AST, failing the test on error.
func parseFile(t *testing.T, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "src.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return fset, file
}

// callsByName maps each plain-identifier call in file to its node.
func callsByName(file *ast.File) map[string]ast.Node {
	calls := map[string]ast.Node{}
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if id, ok := call.Fun.(*ast.Ident); ok {
				calls[id.Name] = call
			}
		}
		return true
	})
	return calls
}

func TestCollectAndSuppresses(t *testing.T) {
	const src = `package p

// an ordinary comment that is not a directive
func f() {
	g() //nolint:examplecheck
	h()
	k() //nolint:otherplugin
}
`
	fset, file := parseFile(t, src)
	info := Collect(plugin, fset, file)
	calls := callsByName(file)

	if !info.Suppresses(fset, calls["g"]) {
		t.Error("g() should be suppressed by trailing //nolint:examplecheck")
	}
	if info.Suppresses(fset, calls["h"]) {
		t.Error("h() should not be suppressed")
	}
	if info.Suppresses(fset, calls["k"]) {
		t.Error("k() should not be suppressed by a directive naming another plugin")
	}
}

func TestSuppressesNodeSpanningLines(t *testing.T) {
	// A directive on the closing line of a multi-line call suppresses it.
	const src = `package p

func f() {
	g(
		1,
		2,
	) //nolint
}
`
	fset, file := parseFile(t, src)
	info := Collect(plugin, fset, file)

	if !info.Suppresses(fset, callsByName(file)["g"]) {
		t.Error("multi-line call should be suppressed by //nolint on its closing line")
	}
}

func TestSuppressesBlockBelowDirective(t *testing.T) {
	const src = `package p

//nolint:examplecheck
func f() {
	g()
}

func k() {
	//nolint
	if true {
		h()
	}
	m()
	n() //nolint
	o()
	//nolint
		q()
}

func r() { s() }
`
	fset, file := parseFile(t, src)
	info := Collect(plugin, fset, file)
	calls := callsByName(file)

	for _, name := range []string{"g", "h"} {
		if !info.Suppresses(fset, calls[name]) {
			t.Errorf("%s() should be suppressed by //nolint on the line above its enclosing node", name)
		}
	}
	for _, name := range []string{"m", "o", "q", "s"} {
		if info.Suppresses(fset, calls[name]) {
			t.Errorf("%s() should not be suppressed", name)
		}
	}
}

func TestFileSuppressed(t *testing.T) {
	const src = `//nolint:examplecheck
package p

func f() { g() }
`
	fset, file := parseFile(t, src)
	info := Collect(plugin, fset, file)

	if !info.Suppresses(fset, callsByName(file)["g"]) {
		t.Error("a directive before the package clause should suppress the whole file")
	}
}

func TestZeroInfoSuppressesNothing(t *testing.T) {
	const src = `package p

func f() { g() } //nolint
`
	fset, file := parseFile(t, src)

	var info Info
	if info.Suppresses(fset, callsByName(file)["g"]) {
		t.Error("the zero Info should suppress nothing")
	}
}
