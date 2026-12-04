package staking

import (
	"context"
	"errors"
	"sort"

	sdkmath "cosmossdk.io/math"
)

type weightBatch struct {
	totals map[string]sdkmath.Int
	pools  map[string]Pool
}

func newWeightBatch() *weightBatch {
	return &weightBatch{
		totals: make(map[string]sdkmath.Int),
		pools:  make(map[string]Pool),
	}
}

func (b *weightBatch) add(
	key string,
	delta sdkmath.Int,
) error {
	current, ok := b.totals[key]

	if !ok {
		current = sdkmath.ZeroInt()
	}

	next, err := current.SafeAdd(delta)
	if err != nil {
		return err
	}

	b.totals[key] = next
	return nil
}

func (b *weightBatch) collect(
	ctx context.Context,
	k Keeper,
	bond Bond,
	activate bool,
) error {
	pool, ok := b.pools[bond.PoolID]

	if !ok {
		value, found, err := k.GetPool(ctx, bond.PoolID)
		if err != nil {
			return err
		}
		if !found {
			return errors.New("missing bond pool")
		}

		pool = value
		b.pools[bond.PoolID] = pool
	}

	delta := bond.Amount
	if !activate {
		delta = delta.Neg()
	}

	prefix := "index/pool/" + pool.ID + "/"

	if err := b.add(prefix+"active", delta); err != nil {
		return err
	}

	if bond.Owner == pool.Operator {
		if err := b.add(prefix+"pledge", delta); err != nil {
			return err
		}
	}

	return b.add("index/active", delta)
}

func (b *weightBatch) flush(
	ctx context.Context,
	k Keeper,
) error {
	keys := make([]string, 0, len(b.totals))

	for key := range b.totals {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	for _, key := range keys {
		if err := k.changeTotal(
			ctx, key, b.totals[key],
		); err != nil {
			return err
		}
	}

	return nil
}
