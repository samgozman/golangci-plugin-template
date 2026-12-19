// Package tests is checked, but its _test.go file is skipped by default.
package tests

import "time"

func Stamp() time.Time {
	return time.Now() // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}
