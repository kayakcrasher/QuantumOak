package txpolicy

import (
	"fmt"

	sdkmath "cosmossdk.io/math"
)

const (
	InitialFeeAtoms int64 = 1_000_000

	ConsensusFeeBPS  int64 = 7000
	FoundationFeeBPS int64 = 2000
	GroveFeeBPS      int64 = 1000

	FeeBasisPoints int64 = 10000
)

type FeeDistribution struct {
	Consensus  sdkmath.Int
	Foundation sdkmath.Int
	Grove      sdkmath.Int
}

func SplitFees(
	amount sdkmath.Int,
) (FeeDistribution, error) {
	result := FeeDistribution{
		Consensus:  sdkmath.ZeroInt(),
		Foundation: sdkmath.ZeroInt(),
		Grove:      sdkmath.ZeroInt(),
	}

	if amount.IsNil() || amount.IsNegative() {
		return result, fmt.Errorf("invalid fee amount")
	}

	share := func(bps int64) sdkmath.Int {
		q := amount.QuoRaw(FeeBasisPoints)
		r := amount.ModRaw(FeeBasisPoints)

		return q.MulRaw(bps).Add(
			r.MulRaw(bps).QuoRaw(FeeBasisPoints),
		)
	}

	result.Foundation = share(FoundationFeeBPS)
	result.Grove = share(GroveFeeBPS)

	// Assign rounding remainder to consensus.
	result.Consensus = amount.
		Sub(result.Foundation).
		Sub(result.Grove)

	return result, nil
}

func (d FeeDistribution) Total() sdkmath.Int {
	return d.Consensus.
		Add(d.Foundation).
		Add(d.Grove)
}
