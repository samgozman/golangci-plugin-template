// Package includetests runs with include-tests, so its _test.go file is checked.
package includetests

import "time"

func Stamp() time.Time {
	return time.Now() // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}
