package monetary

import (
	"testing"

	sdkmath "cosmossdk.io/math"
)

func TestWholeCoins(t *testing.T) {
	coin, err := WholeCoins(1)

	if err != nil {
		t.Fatal(err)
	}

	if coin.Denom != BaseDenom {
		t.Fatal("incorrect denomination")
	}

	if coin.Amount.String() != "100000000" {
		t.Fatal("incorrect precision")
	}
}

func TestGenesisSupply(t *testing.T) {
	coin, err := WholeCoins(GenesisSupplyQOAK)

	if err != nil {
		t.Fatal(err)
	}

	if !coin.Amount.Equal(GenesisSupply()) {
		t.Fatal("supply mismatch")
	}
}

func TestInvalidAmounts(t *testing.T) {
	cases := []int64{
		-1,
	}

	for _, amount := range cases {
		if _, err := WholeCoins(amount); err == nil {
			t.Fatalf("accepted invalid amount: %d", amount)
		}
	}
}

func TestAtomicPrecision(t *testing.T) {
	coin, err := Coin(sdkmath.NewInt(1))

	if err != nil {
		t.Fatal(err)
	}

	if coin.Amount.String() != "1" {
		t.Fatal("atomic precision lost")
	}
}

func TestPostGenesisSupplyGrowth(t *testing.T) {
	amount := GenesisSupply().AddRaw(1)

	coin, err := Coin(amount)
	if err != nil {
		t.Fatal(err)
	}

	if !coin.Amount.Equal(amount) {
		t.Fatal("post-genesis amount changed")
	}
}

func TestWholeCoinsAboveGenesis(t *testing.T) {
	coin, err := WholeCoins(GenesisSupplyQOAK + 1)
	if err != nil {
		t.Fatal(err)
	}

	if !coin.Amount.GT(GenesisSupply()) {
		t.Fatal("old monetary ceiling remains")
	}
}

func TestMissingAmount(t *testing.T) {
	if _, err := Coin(sdkmath.Int{}); err == nil {
		t.Fatal("accepted missing amount")
	}
}

func TestEpochBoundaries(t *testing.T) {
	const genesis int64 = 1000000

	cases := []struct {
		elapsed  int64
		expected int64
	}{
		{0, 0},
		{1, 0},
		{431999, 0},
		{432000, 1},
		{863999, 1},
		{864000, 2},
		{4320000, 10},
	}

	for _, c := range cases {
		epoch, err := EpochAt(
			genesis,
			genesis+c.elapsed,
		)

		if err != nil || epoch != c.expected {
			t.Fatalf(
				"elapsed=%d epoch=%d expected=%d",
				c.elapsed, epoch, c.expected,
			)
		}
	}
}

func TestInvalidEpoch(t *testing.T) {
	if _, err := EpochAt(100, 99); err == nil {
		t.Fatal("accepted pre-genesis timestamp")
	}

	if _, err := EpochAt(-1, 100); err == nil {
		t.Fatal("accepted negative genesis")
	}
}
