package staking

import (
	"fmt"
	"math/big"

	sdkmath "cosmossdk.io/math"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

type BondReward struct {
	Gross      sdkmath.Int
	Delegator  sdkmath.Int
	Commission sdkmath.Int
}

func rewardRatio(
	amount, numerator, denominator sdkmath.Int,
) sdkmath.Int {
	value := new(big.Int).Mul(
		amount.BigInt(),
		numerator.BigInt(),
	)

	value.Quo(value, denominator.BigInt())

	return sdkmath.NewIntFromBigInt(value)
}

func AllocateBondReward(
	issuance sdkmath.Int,
	networkStake sdkmath.Int,
	bondStake sdkmath.Int,
	commissionBPS int64,
	operatorOwned bool,
) (BondReward, error) {
	result := BondReward{
		Gross:      sdkmath.ZeroInt(),
		Delegator:  sdkmath.ZeroInt(),
		Commission: sdkmath.ZeroInt(),
	}

	if issuance.IsNil() ||
		networkStake.IsNil() ||
		bondStake.IsNil() {
		return result, fmt.Errorf("missing reward amount")
	}

	if issuance.IsNegative() ||
		!networkStake.IsPositive() ||
		bondStake.IsNegative() ||
		bondStake.GT(networkStake) {
		return result, fmt.Errorf("invalid reward amount")
	}

	if err := ValidateCommission(commissionBPS); err != nil {
		return result, err
	}

	result.Gross = rewardRatio(
		issuance, bondStake, networkStake,
	)

	if !operatorOwned {
		result.Commission = rewardRatio(
			result.Gross,
			sdkmath.NewInt(commissionBPS),
			sdkmath.NewInt(monetary.CommissionBasisPoints),
		)
	}

	result.Delegator = result.Gross.Sub(
		result.Commission,
	)

	return result, nil
}
