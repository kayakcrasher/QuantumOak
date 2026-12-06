package staking

import (
	"testing"

	sdkmath "cosmossdk.io/math"
)

func TestAllocateBondReward(t *testing.T) {
	reward, err := AllocateBondReward(
		sdkmath.NewInt(10000),
		sdkmath.NewInt(1000),
		sdkmath.NewInt(100),
		500,
		false,
	)

	if err != nil {
		t.Fatal(err)
	}

	if reward.Gross.Int64() != 1000 ||
		reward.Commission.Int64() != 50 ||
		reward.Delegator.Int64() != 950 {
		t.Fatalf("incorrect allocation: %+v", reward)
	}
}

func TestOperatorOwnReward(t *testing.T) {
	reward, err := AllocateBondReward(
		sdkmath.NewInt(10000),
		sdkmath.NewInt(1000),
		sdkmath.NewInt(100),
		500,
		true,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !reward.Commission.IsZero() ||
		reward.Delegator.Int64() != 1000 {
		t.Fatal("incorrect operator reward")
	}
}

func TestRejectExcessRewardStake(t *testing.T) {
	_, err := AllocateBondReward(
		sdkmath.NewInt(10000),
		sdkmath.NewInt(1000),
		sdkmath.NewInt(1001),
		500,
		false,
	)

	if err == nil {
		t.Fatal("excess stake accepted")
	}
}
