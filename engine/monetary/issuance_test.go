package monetary

import (
	"testing"

	sdkmath "cosmossdk.io/math"
)

func TestStakeDrivenIssuance(t *testing.T) {
	supply := GenesisSupply()

	stake := supply.MulRaw(40).QuoRaw(100)

	reward, err := EpochIssuance(
		supply, stake, 300,
	)

	if err != nil {
		t.Fatal(err)
	}

	expected := stake.MulRaw(300).QuoRaw(730000)

	if !reward.Equal(expected) {
		t.Fatal("incorrect issuance")
	}

	if !supply.Add(reward).GT(GenesisSupply()) {
		t.Fatal("supply did not grow")
	}
}

func TestIssuanceCeiling(t *testing.T) {
	supply := GenesisSupply()

	reward, err := EpochIssuance(
		supply, supply, 800,
	)

	if err != nil {
		t.Fatal(err)
	}

	ceiling := supply.MulRaw(200).QuoRaw(730000)

	if !reward.Equal(ceiling) {
		t.Fatal("issuance ceiling violated")
	}
}

func TestNoStakeNoIssuance(t *testing.T) {
	reward, err := EpochIssuance(
		GenesisSupply(),
		sdkmath.ZeroInt(),
		300,
	)

	if err != nil || !reward.IsZero() {
		t.Fatal("unearned issuance")
	}
}

func TestRejectInvalidIssuance(t *testing.T) {
	supply := GenesisSupply()

	for _, rate := range []int64{-1, 801} {
		if _, err := EpochIssuance(
			supply, supply, rate,
		); err == nil {
			t.Fatal("invalid rate accepted")
		}
	}

	if _, err := EpochIssuance(
		supply, supply.AddRaw(1), 300,
	); err == nil {
		t.Fatal("excessive stake accepted")
	}

	if _, err := EpochIssuance(
		supply, sdkmath.NewInt(-1), 300,
	); err == nil {
		t.Fatal("negative stake accepted")
	}
}

func TestDynamicIssuance(t *testing.T) {
	supply := GenesisSupply()
	stake := supply.QuoRaw(4)

	low, err := EpochIssuance(
		supply, stake, 200,
	)

	if err != nil {
		t.Fatal(err)
	}

	high, err := EpochIssuance(
		supply, stake, 400,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !high.GT(low) {
		t.Fatal("rewards cannot adjust")
	}
}
