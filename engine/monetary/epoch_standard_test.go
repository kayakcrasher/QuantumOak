//go:build !qoakdevnet

package monetary

import "testing"

func TestProductionEpochDuration(t *testing.T) {
	if EpochSeconds != 432000 {
		t.Fatalf("incorrect production epoch: %d", EpochSeconds)
	}
}
