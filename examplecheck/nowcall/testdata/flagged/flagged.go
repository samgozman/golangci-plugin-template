// Package flagged reads the wall clock directly, which the rule reports.
package flagged

import "time"

func Stamp() time.Time {
	return time.Now() // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}

func Elapsed(start time.Time) time.Duration {
	return time.Since(start) // want `time\.Since reads the wall clock: use the injected clock \(nowcall\)`
}

func Remaining(deadline time.Time) time.Duration {
	return time.Until(deadline) // want `time\.Until reads the wall clock: use the injected clock \(nowcall\)`
}

func Wrapped() time.Time {
	return (time.Now)() // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
}
