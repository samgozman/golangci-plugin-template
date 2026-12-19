// Package included matches the packages filter, so it is checked.
package included

import "time"

func Stamp() time.Time {
	return time.Now() // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}
