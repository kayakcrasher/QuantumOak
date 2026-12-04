package txpolicy

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func TestSizeBoundaries(t *testing.T) {
	for _, size := range []int{
		-1, 0, MaxTxBytes + 1, 10000000,
	} {
		if ValidateSize(size) == nil {
			t.Fatalf("accepted invalid size: %d", size)
		}
	}

	for _, size := range []int{1, MaxTxBytes} {
		if err := ValidateSize(size); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGasBoundaries(t *testing.T) {
	for _, gas := range []uint64{
		0, MinGas - 1, MaxGas + 1, ^uint64(0),
	} {
		if ValidateGas(gas) == nil {
			t.Fatalf("accepted invalid gas: %d", gas)
		}
	}

	for _, gas := range []uint64{MinGas, MaxGas} {
		if err := ValidateGas(gas); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAdversarialFees(t *testing.T) {
	denom := monetary.BaseDenom

	cases := []sdk.Coins{
		nil,
		{},
		{{Denom: denom, Amount: sdkmath.ZeroInt()}},
		{{Denom: denom, Amount: sdkmath.NewInt(-1)}},
		{{Denom: denom, Amount: sdkmath.NewInt(MinFeeAtoms - 1)}},
		{{Denom: "uatom", Amount: sdkmath.NewInt(MinFeeAtoms)}},
		{
			sdk.NewInt64Coin(denom, MinFeeAtoms),
			sdk.NewInt64Coin("uatom", MinFeeAtoms),
		},
		{{
			Denom:  denom,
			Amount: monetary.MaxSupply().AddRaw(1),
		}},
	}

	for i, fee := range cases {
		if ValidateFee(fee) == nil {
			t.Fatalf("accepted invalid fee case %d", i)
		}
	}
}

func TestValidNativeFee(t *testing.T) {
	fee := sdk.NewCoins(
		sdk.NewInt64Coin(
			monetary.BaseDenom,
			MinFeeAtoms,
		),
	)

	if err := ValidateFee(fee); err != nil {
		t.Fatal(err)
	}
}
