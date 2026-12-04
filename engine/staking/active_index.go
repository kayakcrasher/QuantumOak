package staking

import (
	"context"
	"errors"

	sdkmath "cosmossdk.io/math"
)

func (k Keeper) applyWeight(
	ctx context.Context,
	bond Bond,
	activate bool,
) error {
	pool, found, err := k.GetPool(ctx, bond.PoolID)

	if err != nil {
		return err
	}
	if !found {
		return errors.New("missing bond pool")
	}

	delta := bond.Amount
	if !activate {
		delta = delta.Neg()
	}

	prefix := "index/pool/" + pool.ID + "/"

	if err := k.changeTotal(
		ctx, prefix+"active", delta,
	); err != nil {
		return err
	}

	if bond.Owner == pool.Operator {
		if err := k.changeTotal(
			ctx, prefix+"pledge", delta,
		); err != nil {
			return err
		}
	}

	return k.changeTotal(
		ctx, "index/active", delta,
	)
}

func (k Keeper) IndexedActive(
	ctx context.Context,
) (sdkmath.Int, error) {
	processing, err := k.ProcessingEpoch(ctx)
	if err != nil {
		return sdkmath.ZeroInt(), err
	}

	if processing != 0 {
		return sdkmath.ZeroInt(),
			errors.New("epoch transition incomplete")
	}

	return k.readTotal(ctx, "index/active")
}
