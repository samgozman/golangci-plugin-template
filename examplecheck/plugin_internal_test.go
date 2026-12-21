package examplecheck

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
)

// build decodes raw through New, checks the analyzers it builds, and returns the plugin.
func build(t *testing.T, raw any) *plugin {
	t.Helper()
	lp, err := New(raw)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	analyzers, err := lp.BuildAnalyzers()
	if err != nil {
		t.Fatalf("BuildAnalyzers: %v", err)
	}
	want := []string{"nowcall"}
	if len(analyzers) != len(want) {
		t.Fatalf("BuildAnalyzers returned %d analyzers, want %d", len(analyzers), len(want))
	}
	for i, name := range want {
		if got := analyzers[i].Name; got != name {
			t.Errorf("analyzer[%d] name = %q, want %q", i, got, name)
		}
	}
	return lp.(*plugin)
}

func TestNew(t *testing.T) {
	p := build(t, map[string]any{
		"nowcall": map[string]any{
			"enabled":       false,
			"packages":      []any{"example.com/svc/..."},
			"include-tests": true,
		},
	})

	got := p.settings.NowCall
	if got.Enabled == nil || *got.Enabled {
		t.Errorf("enabled = %v, want explicit false", got.Enabled)
	}
	if len(got.Packages) != 1 || got.Packages[0] != "example.com/svc/..." {
		t.Errorf("packages = %v, want [example.com/svc/...]", got.Packages)
	}
	if got.IncludeTests == nil || !*got.IncludeTests {
		t.Errorf("include-tests = %v, want explicit true", got.IncludeTests)
	}

	if mode := p.GetLoadMode(); mode != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode = %q, want %q", mode, register.LoadModeTypesInfo)
	}
}

func TestNew_Defaults(t *testing.T) {
	// An empty settings block leaves every pointer nil, so BuildAnalyzers falls
	// back to the defaults.
	p := build(t, map[string]any{})
	if p.settings.NowCall.Enabled != nil || p.settings.NowCall.IncludeTests != nil {
		t.Errorf("unset fields should stay nil, got %+v", p.settings.NowCall)
	}
}

func TestNew_InvalidSettings(t *testing.T) {
	// A scalar cannot decode into Settings, so New must surface the error.
	if _, err := New(12345); err == nil {
		t.Fatal("expected error decoding invalid settings, got nil")
	}
}

func TestNew_UnknownKey(t *testing.T) {
	// DecodeSettings rejects unknown keys, so a typo fails instead of being ignored.
	if _, err := New(map[string]any{"nowcall": map[string]any{"enabeld": false}}); err == nil {
		t.Fatal("expected error for an unknown settings key, got nil")
	}
}

func TestNew_ValidationError(t *testing.T) {
	_, err := New(map[string]any{"nowcall": map[string]any{"packages": []any{""}}})
	if err == nil {
		t.Fatal("expected error for an invalid packages pattern, got nil")
	}
}

func TestDeref(t *testing.T) {
	f := false
	if got := deref(&f, true); got {
		t.Error("deref(&false, true) = true, want the explicit false")
	}
	if got := deref(nil, true); !got {
		t.Error("deref(nil, true) = false, want the default")
	}
}

func TestRegistered(t *testing.T) {
	newFn, err := register.GetPlugin(name)
	if err != nil {
		t.Fatalf("GetPlugin(%q): %v", name, err)
	}
	if newFn == nil {
		t.Fatalf("GetPlugin(%q) returned nil", name)
	}
}
