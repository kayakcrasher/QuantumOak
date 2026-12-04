package staking

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func TestPoolCategories(t *testing.T) {
	for _, category := range []Category{
		Foundation,
		Business,
		Charity,
		Community,
		Personal,
	} {
		if !category.Valid() {
			t.Fatalf("rejected category: %s", category)
		}
	}

	if Category("privileged").Valid() {
		t.Fatal("unknown category accepted")
	}
}

func TestCommissionBoundaries(t *testing.T) {
	for _, rate := range []int64{
		0, 100, 300, 500, 10000,
	} {
		if err := ValidateCommission(rate); err != nil {
			t.Fatal(err)
		}
	}

	for _, rate := range []int64{-1, 10001} {
		if ValidateCommission(rate) == nil {
			t.Fatal("invalid commission accepted")
		}
	}
}

func TestDelegationBoundaries(t *testing.T) {
	for _, amount := range []int64{
		-1, 0, MinDelegationAtoms - 1,
	} {
		if ValidateDelegation(sdkmath.NewInt(amount)) == nil {
			t.Fatal("invalid delegation accepted")
		}
	}

	if err := ValidateDelegation(
		sdkmath.NewInt(MinDelegationAtoms),
	); err != nil {
		t.Fatal(err)
	}
}

func TestPostGenesisDelegation(t *testing.T) {
	amount := monetary.GenesisSupply().AddRaw(1)

	if err := ValidateDelegation(amount); err != nil {
		t.Fatal(err)
	}
}

func TestPledgeEligibility(t *testing.T) {
	if EligiblePledge(sdkmath.NewInt(MinPledgeAtoms - 1)) {
		t.Fatal("insufficient pledge accepted")
	}

	if !EligiblePledge(sdkmath.NewInt(MinPledgeAtoms)) {
		t.Fatal("valid pledge rejected")
	}
}

func TestMissingAmounts(t *testing.T) {
	var amount sdkmath.Int

	if ValidateDelegation(amount) == nil {
		t.Fatal("missing amount accepted")
	}

	if EligiblePledge(amount) {
		t.Fatal("missing pledge accepted")
	}
}
