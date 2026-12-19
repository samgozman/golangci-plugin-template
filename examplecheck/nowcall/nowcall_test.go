package nowcall_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/samgozman/golangci-plugin-template/examplecheck/nowcall"
)

// Fixtures live in testdata/, a self-contained module (see testdata/go.mod), so
// the patterns below are module-relative package paths.

// plugin is the name the analyzer receives from plugin.go; //nolint directives
// in the fixtures name it.
const plugin = "examplecheck"

// defaults mirrors what plugin.go builds from an empty settings block.
func defaults() nowcall.Settings {
	return nowcall.Settings{Plugin: plugin, Enabled: true}
}

// TestNowCall: direct, aliased and dot-imported clock reads are reported; an
// injected Clock, a local Now and other time APIs are not.
func TestNowCall(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nowcall.NewAnalyzer(defaults()),
		"examplecheckfixtures/flagged", "examplecheckfixtures/benign",
		"examplecheckfixtures/aliased", "examplecheckfixtures/dotimport")
}

// TestNowCall_Disabled: with Enabled off, nothing is reported.
func TestNowCall_Disabled(t *testing.T) {
	s := defaults()
	s.Enabled = false
	analysistest.Run(t, analysistest.TestData(), nowcall.NewAnalyzer(s), "examplecheckfixtures/disabled")
}

// TestNowCall_Packages: only packages matching a pattern are checked.
func TestNowCall_Packages(t *testing.T) {
	s := defaults()
	s.Packages = []string{"examplecheckfixtures/pkgfilter/included/..."}
	analysistest.Run(t, analysistest.TestData(), nowcall.NewAnalyzer(s),
		"examplecheckfixtures/pkgfilter/included", "examplecheckfixtures/pkgfilter/excluded")
}

// TestNowCall_TestsSkipped: by default _test.go files are not checked.
func TestNowCall_TestsSkipped(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nowcall.NewAnalyzer(defaults()), "examplecheckfixtures/tests")
}

// TestNowCall_IncludeTests: with IncludeTests on, _test.go files are checked too.
func TestNowCall_IncludeTests(t *testing.T) {
	s := defaults()
	s.IncludeTests = true
	analysistest.Run(t, analysistest.TestData(), nowcall.NewAnalyzer(s), "examplecheckfixtures/includetests")
}

// TestNowCall_Nolint: line, //nolint:all and file-level directives suppress.
func TestNowCall_Nolint(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), nowcall.NewAnalyzer(defaults()),
		"examplecheckfixtures/nolint", "examplecheckfixtures/nolintall", "examplecheckfixtures/nolintfile")
}
