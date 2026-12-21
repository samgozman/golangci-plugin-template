// Package examplecheck wires the plugin's analyzers into golangci-lint as a module plugin.
package examplecheck

import (
	"fmt"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/samgozman/golangci-plugin-template/examplecheck/nowcall"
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
// An option several analyzers share goes here as a top-level field, next to the
// blocks, and is passed into each analyzer's own Settings in BuildAnalyzers.
//
// register.DecodeSettings rejects unknown keys, so a typo in .golangci.yml fails
// the run instead of being ignored. Renaming a json tag is a breaking change.
type Settings struct {
	NowCall NowCallSettings `json:"nowcall"`
}

// NowCallSettings configures the nowcall analyzer.
// Pointers distinguish "unset" (use the default) from an explicit false.
type NowCallSettings struct {
	Enabled      *bool    `json:"enabled"`       // master switch (default true)
	Packages     []string `json:"packages"`      // import-path patterns; empty means all
	IncludeTests *bool    `json:"include-tests"` // also check _test.go files (default false)
}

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
	p := &plugin{settings: s}

	// NewAnalyzer has no error return, so reject settings that can't be what the
	// user meant here: golangci-lint reports it as a config error at startup.
	if err := p.nowCall().Validate(); err != nil {
		return nil, fmt.Errorf("%s: settings.nowcall: %w", name, err)
	}

	return p, nil
}

// deref returns *p when set, or def when the pointer is nil, keeping each
// default next to the field it applies to.
func deref[T any](p *T, def T) T {
	if p != nil {
		return *p
	}
	return def
}

// nowCall maps the nowcall block onto the analyzer's settings, with defaults.
func (p *plugin) nowCall() nowcall.Settings {
	s := p.settings.NowCall
	return nowcall.Settings{
		Plugin:       name,
		Enabled:      deref(s.Enabled, true),
		Packages:     s.Packages,
		IncludeTests: deref(s.IncludeTests, false),
	}
}

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{
		nowcall.NewAnalyzer(p.nowCall()),
	}, nil
}

func (p *plugin) GetLoadMode() string {
	// nowcall resolves calls through pass.TypesInfo, so it needs type information.
	// If every analyzer works on the AST alone (comments, layout, naming), return
	// register.LoadModeSyntax instead: it is faster, but leaves TypesInfo empty.
	return register.LoadModeTypesInfo
}
