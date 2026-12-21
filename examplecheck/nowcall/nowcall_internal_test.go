package nowcall

import "testing"

func TestMatchesPackage(t *testing.T) {
	tests := []struct {
		name     string
		patterns []string
		path     string
		want     bool
	}{
		{"no patterns selects all", nil, "example.com/a", true},
		{"exact match", []string{"example.com/a"}, "example.com/a", true},
		{"exact pattern does not select children", []string{"example.com/a"}, "example.com/a/b", false},
		{"wildcard selects itself", []string{"example.com/a/..."}, "example.com/a", true},
		{"wildcard selects children", []string{"example.com/a/..."}, "example.com/a/b/c", true},
		{"wildcard respects path boundaries", []string{"example.com/a/..."}, "example.com/ab", false},
		{"second pattern matches", []string{"example.com/x", "example.com/a"}, "example.com/a", true},
		{"nothing matches", []string{"example.com/x/...", "example.com/y"}, "example.com/a", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matchesPackage(tt.patterns, tt.path); got != tt.want {
				t.Errorf("matchesPackage(%q, %q) = %v, want %v", tt.patterns, tt.path, got, tt.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		patterns []string
		ok       bool
	}{
		{nil, true},
		{[]string{"example.com/a", "example.com/b/..."}, true},
		{[]string{""}, false},
		{[]string{"/..."}, false},
		{[]string{"example.com/.../b"}, false},
		{[]string{"example.com/a..."}, false},
	}

	for _, tt := range tests {
		err := Settings{Packages: tt.patterns}.Validate()
		if (err == nil) != tt.ok {
			t.Errorf("Validate(%q) error = %v, want ok=%v", tt.patterns, err, tt.ok)
		}
	}
}
