package staking

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sort"

	sdkmath "cosmossdk.io/math"
)

type PoolWeight struct {
	PoolID string
	Active sdkmath.Int
	Pledge sdkmath.Int
}

func (w PoolWeight) Eligible() bool {
	return EligiblePledge(w.Pledge)
}

type StakeSnapshot struct {
	Epoch  int64
	Locked sdkmath.Int
	Active sdkmath.Int
	Pools  []PoolWeight
}

func (k Keeper) Snapshot(
	ctx context.Context,
	epoch int64,
) (StakeSnapshot, error) {
	result := StakeSnapshot{
		Epoch:  epoch,
		Locked: sdkmath.ZeroInt(),
		Active: sdkmath.ZeroInt(),
	}

	if epoch < 0 {
		return result, errors.New("invalid epoch")
	}

	store := k.store.OpenKVStore(ctx)

	it, err := store.Iterator(
		[]byte("bond/"), []byte("bond0"),
	)
	if err != nil {
		return result, err
	}
	defer it.Close()

	weights := make(map[string]PoolWeight)

	for ; it.Valid(); it.Next() {
		var b Bond

		if err := json.Unmarshal(it.Value(), &b); err != nil {
			return result, err
		}

		if err := b.Validate(); err != nil {
			return result, err
		}

		if !bytes.Equal(it.Key(), bondKey(b.Owner, b.Nonce)) {
			return result, errors.New("bond key mismatch")
		}

		pool, found, err := k.GetPool(ctx, b.PoolID)
		if err != nil {
			return result, err
		}
		if !found {
			return result, errors.New("orphaned bond")
		}

		if b.Released {
			continue
		}

		result.Locked = result.Locked.Add(b.Amount)

		if !b.Active(epoch) {
			continue
		}

		w, exists := weights[b.PoolID]
		if !exists {
			w = PoolWeight{
				PoolID: b.PoolID,
				Active: sdkmath.ZeroInt(),
				Pledge: sdkmath.ZeroInt(),
			}
		}

		w.Active = w.Active.Add(b.Amount)

		if b.Owner == pool.Operator {
			w.Pledge = w.Pledge.Add(b.Amount)
		}

		weights[b.PoolID] = w
		result.Active = result.Active.Add(b.Amount)
	}

	if err := it.Error(); err != nil {
		return result, err
	}

	for _, w := range weights {
		result.Pools = append(result.Pools, w)
	}

	sort.Slice(result.Pools, func(i, j int) bool {
		return result.Pools[i].PoolID < result.Pools[j].PoolID
	})

	return result, nil
}
