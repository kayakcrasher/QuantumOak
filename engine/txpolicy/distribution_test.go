package txpolicy

import (
	"testing"

	sdkmath "cosmossdk.io/math"
)

func TestFeeDistribution(t *testing.T) {
	amount := sdkmath.NewInt(InitialFeeAtoms)

	d, err := SplitFees(amount)
	if err != nil {
		t.Fatal(err)
	}

	if !d.Consensus.Equal(sdkmath.NewInt(700000)) {
		t.Fatal("incorrect consensus share")
	}

	if !d.Foundation.Equal(sdkmath.NewInt(200000)) {
		t.Fatal("incorrect foundation share")
	}

	if !d.Grove.Equal(sdkmath.NewInt(100000)) {
		t.Fatal("incorrect GROVE share")
	}

	if !d.Total().Equal(amount) {
		t.Fatal("fee conservation failed")
	}
}

func TestFeeConservation(t *testing.T) {
	amounts := []int64{
		0, 1, 2, 3, 7, 9,
		10, 99, 101, 9999,
		10000, 1000000,
		10000000000000000,
		9223372036854775807,
	}

	for _, n := range amounts {
		amount := sdkmath.NewInt(n)

		d, err := SplitFees(amount)
		if err != nil {
			t.Fatal(err)
		}

		if !d.Total().Equal(amount) {
			t.Fatalf("lost fees: %d", n)
		}

		if d.Consensus.IsNegative() ||
			d.Foundation.IsNegative() ||
			d.Grove.IsNegative() {
			t.Fatal("negative allocation")
		}
	}
}

func TestInvalidFeeDistribution(t *testing.T) {
	for _, amount := range []sdkmath.Int{
		{},
		sdkmath.NewInt(-1),
	} {
		if _, err := SplitFees(amount); err == nil {
			t.Fatal("accepted invalid amount")
		}
	}
}

func TestFeePolicyBasisPoints(t *testing.T) {
	total := ConsensusFeeBPS +
		FoundationFeeBPS +
		GroveFeeBPS

	if total != FeeBasisPoints {
		t.Fatal("invalid fee allocation policy")
	}
}

func TestFeeRounding(t *testing.T) {
	d, err := SplitFees(sdkmath.NewInt(11))
	if err != nil {
		t.Fatal(err)
	}

	if !d.Consensus.Equal(sdkmath.NewInt(8)) ||
		!d.Foundation.Equal(sdkmath.NewInt(2)) ||
		!d.Grove.Equal(sdkmath.NewInt(1)) {
		t.Fatal("incorrect rounding")
	}
}
