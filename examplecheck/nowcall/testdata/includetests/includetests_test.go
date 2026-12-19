package includetests

import (
	"testing"
	"time"
)

func TestStamp(t *testing.T) {
	if Stamp().After(time.Now().Add(time.Hour)) { // want `time\.Now reads the wall clock: use the injected clock \(nowcall\)`
		t.Fatal("stamp is in the future")
	}
}
