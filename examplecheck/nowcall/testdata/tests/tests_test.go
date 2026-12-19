package tests

import (
	"testing"
	"time"
)

// Tests may read the clock: without include-tests this is not reported.
func TestStamp(t *testing.T) {
	if Stamp().After(time.Now().Add(time.Hour)) {
		t.Fatal("stamp is in the future")
	}
}
