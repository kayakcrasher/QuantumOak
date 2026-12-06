package staking

import (
	"context"
	"fmt"
	"strings"

	sdkmath "cosmossdk.io/math"
)

type NetworkRewardStake struct {
	Epoch int64
	Total sdkmath.Int
	Pools []PoolRewardEligibility
}

func (k Keeper) NetworkEligibleStake(
	ctx context.Context,
	epoch int64,
) (NetworkRewardStake, error) {
	result := NetworkRewardStake{
		Epoch: epoch,
		Total: sdkmath.ZeroInt(),
	}

	if err := k.RequireSettlementReady(ctx, epoch); err != nil {
		return result, err
	}

	store := k.store.OpenKVStore(ctx)

	it, err := store.Iterator(
		[]byte("validator/pool/"),
		[]byte("validator/pool0"),
	)
	if err != nil {
		return result, err
	}
	defer it.Close()

	count := 0

	for ; it.Valid(); it.Next() {
		if err := it.Error(); err != nil {
			return result, err
		}

		count++

		if count > MaxRegisteredValidators {
			return result, fmt.Errorf(
				"validator registry exceeds limit",
			)
		}

		poolID := strings.TrimPrefix(
			string(it.Key()), "validator/pool/",
		)

		if poolID == "" {
			return result, fmt.Errorf("invalid pool identity")
		}

		pool, err := k.RewardEligiblePool(
			ctx, poolID, epoch,
		)
		if err != nil {
			return result, err
		}

		if !pool.Eligible {
			continue
		}

		total, err := result.Total.SafeAdd(
			pool.EligibleStake,
		)
		if err != nil {
			return result, err
		}

		result.Total = total
		result.Pools = append(result.Pools, pool)
	}

	return result, nil
}
