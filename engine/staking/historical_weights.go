package staking

import (
	"context"
	"encoding/json"
	"fmt"

	sdkmath "cosmossdk.io/math"
)

type PoolWeightCheckpoint struct {
	Epoch  int64
	Weight PoolWeight
}

func historicalWeightPrefix(poolID string) string {
	return "history/weight/" + poolID + "/"
}

func historicalWeightKey(
	poolID string,
	epoch int64,
) []byte {
	return []byte(fmt.Sprintf(
		"%s%020d",
		historicalWeightPrefix(poolID),
		epoch,
	))
}

func (k Keeper) checkpointPoolWeight(
	ctx context.Context,
	poolID string,
	epoch int64,
) error {
	if epoch < 1 {
		return fmt.Errorf("invalid checkpoint epoch")
	}

	prefix := "index/pool/" + poolID + "/"

	active, err := k.readTotal(ctx, prefix+"active")
	if err != nil {
		return err
	}

	pledge, err := k.readTotal(ctx, prefix+"pledge")
	if err != nil {
		return err
	}

	if pledge.GT(active) {
		return fmt.Errorf("pledge exceeds active stake")
	}

	checkpoint := PoolWeightCheckpoint{
		Epoch: epoch,
		Weight: PoolWeight{
			PoolID: poolID,
			Active: active,
			Pledge: pledge,
		},
	}

	raw, err := json.Marshal(checkpoint)
	if err != nil {
		return err
	}

	return k.store.OpenKVStore(ctx).Set(
		historicalWeightKey(poolID, epoch),
		raw,
	)
}

func (k Keeper) HistoricalPoolWeight(
	ctx context.Context,
	poolID string,
	epoch int64,
) (PoolWeight, error) {
	result := PoolWeight{
		PoolID: poolID,
		Active: sdkmath.ZeroInt(),
		Pledge: sdkmath.ZeroInt(),
	}

	if err := k.RequireSettlementReady(ctx, epoch); err != nil {
		return result, err
	}

	_, found, err := k.GetPool(ctx, poolID)
	if err != nil {
		return result, err
	}

	if !found {
		return result, fmt.Errorf("unknown pool")
	}

	start := []byte(historicalWeightPrefix(poolID))
	end := append(historicalWeightKey(poolID, epoch), 0)

	it, err := k.store.OpenKVStore(ctx).
		ReverseIterator(start, end)

	if err != nil {
		return result, err
	}
	defer it.Close()

	if !it.Valid() {
		return result, nil
	}

	if err := it.Error(); err != nil {
		return result, err
	}

	var checkpoint PoolWeightCheckpoint

	if err := json.Unmarshal(
		it.Value(), &checkpoint,
	); err != nil {
		return result, err
	}

	weight := checkpoint.Weight

	if checkpoint.Epoch < 1 ||
		checkpoint.Epoch > epoch ||
		string(it.Key()) != string(historicalWeightKey(
			poolID, checkpoint.Epoch,
		)) ||
		weight.PoolID != poolID ||
		weight.Active.IsNil() ||
		weight.Pledge.IsNil() ||
		weight.Active.IsNegative() ||
		weight.Pledge.IsNegative() ||
		weight.Pledge.GT(weight.Active) {
		return result, fmt.Errorf("invalid historical weight")
	}

	return weight, nil
}
