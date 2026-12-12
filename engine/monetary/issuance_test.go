package monetary

import (
	"testing"

	sdkmath "cosmossdk.io/math"
)

func TestStakeDrivenIssuance(t *testing.T) {
	supply := GenesisSupply()
	stake := supply.MulRaw(40).QuoRaw(100)

	reward, err := EpochIssuance(supply, stake, 200)
	if err != nil {
		t.Fatal(err)
	}

	expected := stake.MulRaw(200).QuoRaw(730000)

	if !reward.Equal(expected) {
		t.Fatal("incorrect stake-driven issuance")
	}
}

func TestIssuanceCeiling(t *testing.T) {
	genesis := GenesisSupply()
	supply := genesis.MulRaw(10)

	reward, err := EpochIssuance(
		supply, supply, 200,
	)
	if err != nil {
		t.Fatal(err)
	}

	ceiling := genesis.MulRaw(200).QuoRaw(730000)

	if !reward.Equal(ceiling) {
		t.Fatal("fixed genesis ceiling violated")
	}
}

func TestNoStakeNoIssuance(t *testing.T) {
	reward, err := EpochIssuance(
		GenesisSupply(),
		sdkmath.ZeroInt(),
		200,
	)

	if err != nil || !reward.IsZero() {
		t.Fatal("unearned issuance")
	}
}

func TestRejectInvalidIssuance(t *testing.T) {
	supply := GenesisSupply()

	for _, rate := range []int64{-1, 201, 400, 800} {
		if _, err := EpochIssuance(
			supply, supply, rate,
		); err == nil {
			t.Fatalf("invalid rate accepted: %d", rate)
		}
	}

	if _, err := EpochIssuance(
		supply, supply.AddRaw(1), 200,
	); err == nil {
		t.Fatal("excessive stake accepted")
	}

	if _, err := EpochIssuance(
		supply, sdkmath.NewInt(-1), 200,
	); err == nil {
		t.Fatal("negative stake accepted")
	}
}

func TestDynamicIssuance(t *testing.T) {
	supply := GenesisSupply()
	stake := supply.QuoRaw(4)

	low, err := EpochIssuance(supply, stake, 100)
	if err != nil {
		t.Fatal(err)
	}

	high, err := EpochIssuance(supply, stake, 200)
	if err != nil {
		t.Fatal(err)
	}

	if !high.GT(low) {
		t.Fatal("rewards cannot adjust")
	}
}

func TestGrowingSupplyCannotRaiseCeiling(t *testing.T) {
	genesis := GenesisSupply()

	expected, err := EpochIssuance(
		genesis, genesis, 200,
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, multiplier := range []int64{2, 5, 10, 100} {
		supply := genesis.MulRaw(multiplier)

		reward, err := EpochIssuance(
			supply, supply, 200,
		)
		if err != nil {
			t.Fatal(err)
		}

		if !reward.Equal(expected) {
			t.Fatal("issuance ceiling compounded")
		}
	}
}

func TestAnnualIssuanceBound(t *testing.T) {
	genesis := GenesisSupply()

	reward, err := EpochIssuance(
		genesis, genesis, 200,
	)
	if err != nil {
		t.Fatal(err)
	}

	annual := reward.MulRaw(EpochsPerYear)
	limit := genesis.MulRaw(2).QuoRaw(100)

	if annual.GT(limit) {
		t.Fatal("annual issuance limit exceeded")
	}
}
