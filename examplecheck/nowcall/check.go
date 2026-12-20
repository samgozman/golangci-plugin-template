package nowcall

import (
	"go/types"
	"strings"
)

// name is the analyzer's name, and the tag that ends its diagnostics.
const name = "nowcall"

// clockReads are the package time functions that read the wall clock.
var clockReads = map[string]bool{
	"Now":   true,
	"Since": true,
	"Until": true,
}

// isClockRead reports whether fn is one of the clock-reading functions of package
// time. Methods are excluded so a time.Time method could never match by name.
func isClockRead(fn *types.Func) bool {
	return fn.Pkg() != nil && fn.Pkg().Path() == "time" &&
		fn.Type().(*types.Signature).Recv() == nil &&
		clockReads[fn.Name()]
}

// matchesPackage reports whether path is selected by patterns. An empty list
// selects every package. A pattern is an import path, or an import path ending
// in "/..." to select it and every package below it, as with the go command.
func matchesPackage(patterns []string, path string) bool {
	if len(patterns) == 0 {
		return true
	}
	for _, p := range patterns {
		if prefix, ok := strings.CutSuffix(p, "/..."); ok {
			if path == prefix || strings.HasPrefix(path, prefix+"/") {
				return true
			}
			continue
		}
		if path == p {
			return true
		}
	}
	return false
}

// validPattern reports whether p is a pattern matchesPackage understands: a
// non-empty import path, with "..." only as a trailing "/..." element.
func validPattern(p string) bool {
	path := strings.TrimSuffix(p, "/...")
	return path != "" && !strings.Contains(path, "...")
}
