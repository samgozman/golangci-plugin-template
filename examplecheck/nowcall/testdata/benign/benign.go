// Package benign takes its time from an injected clock and uses package time
// only for values and durations, so nothing is reported.
package benign

import (
	"errors"
	"time"
)

// Clock is the injected source of time.
type Clock interface {
	Now() time.Time
}

type Service struct {
	clock Clock
}

// Now is a local function that merely shares the name.
func Now() time.Time { return time.Time{} }

func (s *Service) Stamp() time.Time {
	return s.clock.Now() // a Clock method, not time.Now
}

func (s *Service) Deadline() time.Time {
	return s.clock.Now().Add(time.Minute) // time.Time methods are fine
}

func Local() time.Time {
	return Now()
}

func Values() {
	_ = time.Duration(5) * time.Second
	_ = time.Unix(0, 0)
	_ = errors.New("x").Error() // a method with no package (error.Error)
	func() {}()                 // a call with no named callee

	_ = Generic[int](1)
	_ = Generic("x")
}

// Generic shares no name with the clock reads; calling it exercises Origin.
func Generic[T any](v T) T { return v }
