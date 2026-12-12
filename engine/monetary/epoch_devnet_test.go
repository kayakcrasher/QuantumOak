//go:build qoakdevnet

package monetary

import "testing"

func TestAcceleratedEpochDuration(t *testing.T) {
	if EpochSeconds != 60 {
		t.Fatalf("incorrect devnet epoch: %d", EpochSeconds)
	}

	epoch, err := EpochAt(1000, 1060)
	if err != nil || epoch != 1 {
		t.Fatalf("incorrect epoch: %d, %v", epoch, err)
	}
}
