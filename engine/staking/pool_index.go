package staking

import (
	"context"
	"errors"
)

func (k Keeper) IndexedPoolWeight(
	ctx context.Context,
	poolID string,
) (PoolWeight, error) {
	result := PoolWeight{PoolID: poolID}

	processing, err := k.ProcessingEpoch(ctx)
	if err != nil {
		return result, err
	}

	if processing != 0 {
		return result, errors.New("epoch transition incomplete")
	}

	_, found, err := k.GetPool(ctx, poolID)
	if err != nil {
		return result, err
	}

	if !found {
		return result, errors.New("unknown pool")
	}

	prefix := "index/pool/" + poolID + "/"

	result.Active, err = k.readTotal(
		ctx, prefix+"active",
	)
	if err != nil {
		return result, err
	}

	result.Pledge, err = k.readTotal(
		ctx, prefix+"pledge",
	)
	if err != nil {
		return result, err
	}

	if result.Pledge.GT(result.Active) {
		return result, errors.New("pledge exceeds active stake")
	}

	return result, nil
}
