//nolint:examplecheck // a file-level directive is for golangci-lint to apply
package nolint

import "time"

// The analyzer reports every finding, //nolint or not: golangci-lint filters
// the directives, and nolintlint only counts one as used when the diagnostic
// reaches it.

func Line() time.Time {
	return time.Now() //nolint:examplecheck // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}

//nolint:all
func Above() time.Time {
	return time.Now() // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}
