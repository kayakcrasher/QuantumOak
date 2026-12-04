package monetary

import (
	"errors"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

const (
	DisplayDenom = "QOAK"
	BaseDenom    = "aqoak"

	Decimals           = 8
	AtomsPerQOAK int64 = 100_000_000

	GenesisSupplyQOAK  int64 = 100_000_000
	GenesisSupplyAtoms int64 = GenesisSupplyQOAK * AtomsPerQOAK

	EpochDays    int64 = 5
	EpochSeconds int64 = EpochDays * 86400

	CommissionBasisPoints    int64 = 10000
	RecommendedCommissionMin int64 = 100
	RecommendedCommissionMax int64 = 500
)

func GenesisSupply() sdkmath.Int {
	return sdkmath.NewInt(GenesisSupplyAtoms)
}

func Coin(amount sdkmath.Int) (sdk.Coin, error) {
	if amount.IsNil() {
		return sdk.Coin{}, errors.New("missing amount")
	}

	if amount.IsNegative() {
		return sdk.Coin{}, errors.New("negative amount")
	}

	return sdk.NewCoin(BaseDenom, amount), nil
}

func WholeCoins(amount int64) (sdk.Coin, error) {
	if amount < 0 {
		return sdk.Coin{}, errors.New("invalid QOAK amount")
	}

	atoms := sdkmath.NewInt(amount).MulRaw(AtomsPerQOAK)

	return Coin(atoms)
}

func EpochAt(genesis, timestamp int64) (int64, error) {
	if genesis < 0 || timestamp < genesis {
		return 0, errors.New("invalid epoch timestamp")
	}

	return (timestamp - genesis) / EpochSeconds, nil
}
