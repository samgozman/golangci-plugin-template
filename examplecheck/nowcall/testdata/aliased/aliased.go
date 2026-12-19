// Package aliased imports time under another name; the call still resolves to
// time.Now through type information.
package aliased

import clock "time"

func Stamp() clock.Time {
	return clock.Now() // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}
