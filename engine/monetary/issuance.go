package monetary

import (
	"errors"

	sdkmath "cosmossdk.io/math"
)

const (
	EpochsPerYear int64 = 73

	MaxAnnualIssuanceBPS int64 = 200
	MaxStakeRewardBPS    int64 = 800
)

func EpochIssuance(
	supply sdkmath.Int,
	eligibleStake sdkmath.Int,
	rewardBPS int64,
) (sdkmath.Int, error) {
	zero := sdkmath.ZeroInt()

	if supply.IsNil() || eligibleStake.IsNil() {
		return zero, errors.New("missing monetary state")
	}

	if supply.IsNegative() || eligibleStake.IsNegative() {
		return zero, errors.New("negative monetary state")
	}

	if eligibleStake.GT(supply) {
		return zero, errors.New("stake exceeds supply")
	}

	if rewardBPS < 0 || rewardBPS > MaxStakeRewardBPS {
		return zero, errors.New("invalid reward rate")
	}

	divisor := CommissionBasisPoints * EpochsPerYear

	// Divide before multiplication to avoid overflowing
	// the SDK's bounded integer representation.
	scaled := func(value sdkmath.Int, rate int64) sdkmath.Int {
		q := value.QuoRaw(divisor)
		r := value.ModRaw(divisor)

		return q.MulRaw(rate).Add(
			r.MulRaw(rate).QuoRaw(divisor),
		)
	}

	reward := scaled(eligibleStake, rewardBPS)

	ceiling := scaled(
		supply,
		MaxAnnualIssuanceBPS,
	)

	if reward.GT(ceiling) {
		return ceiling, nil
	}

	return reward, nil
}
