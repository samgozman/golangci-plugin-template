package examplecheck

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
)

func TestNew(t *testing.T) {
	p, err := New(map[string]any{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := p.BuildAnalyzers(); err != nil {
		t.Fatalf("BuildAnalyzers: %v", err)
	}
	if mode := p.GetLoadMode(); mode != register.LoadModeTypesInfo {
		t.Errorf("GetLoadMode = %q, want %q", mode, register.LoadModeTypesInfo)
	}
}

func TestNew_InvalidSettings(t *testing.T) {
	// A scalar cannot decode into Settings, so New must surface the error.
	if _, err := New(12345); err == nil {
		t.Fatal("expected error decoding invalid settings, got nil")
	}
}

func TestRegistered(t *testing.T) {
	if _, err := register.GetPlugin(name); err != nil {
		t.Fatalf("GetPlugin(%q): %v", name, err)
	}
}
