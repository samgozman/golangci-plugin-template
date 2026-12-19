// Package dotimport dot-imports time, so the call is a bare identifier.
package dotimport

import . "time"

func Started() Time {
	return Now() // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}
