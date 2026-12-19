// Package examplecheck wires the example checks into golangci-lint as a module plugin.
package examplecheck

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

// name is the linter name golangci-lint knows this plugin by: the key under
// linters.settings.custom in .golangci.yml, and the name a //nolint directive
// must use. Analyzers receive it through their settings, since they cannot
// import this package without an import cycle.
const name = "examplecheck"

func init() {
	register.Plugin(name, New)
}

// Settings is the shape of the `settings:` block under this plugin in .golangci.yml.
// Each analyzer has its own nested block, so analyzers added later don't collide.
// Settings fields are pointers, so an unset value (use the default) differs
// from an explicit false.
type Settings struct{}

type plugin struct {
	settings Settings
}

var _ register.LinterPlugin = (*plugin)(nil)

// New decodes the plugin's settings block. golangci-lint calls it once per run.
func New(raw any) (register.LinterPlugin, error) {
	s, err := register.DecodeSettings[Settings](raw)
	if err != nil {
		return nil, err
	}
	return &plugin{settings: s}, nil
}

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{}, nil
}

func (p *plugin) GetLoadMode() string {
	// Analyzers that resolve calls through pass.TypesInfo need type information.
	// If every analyzer works on the AST alone (comments, layout, naming), return
	// register.LoadModeSyntax instead: it is faster, but leaves TypesInfo empty.
	return register.LoadModeTypesInfo
}
