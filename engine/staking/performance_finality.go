package staking

import (
	"context"
	"encoding/binary"
	"fmt"
)

var performanceFinalityKey = []byte(
	"performance/finalized",
)

func (k Keeper) FinalizedPerformanceEpoch(
	ctx context.Context,
) (int64, error) {
	raw, err := k.store.OpenKVStore(ctx).
		Get(performanceFinalityKey)

	if err != nil {
		return -1, err
	}

	if raw == nil {
		return -1, nil
	}

	if len(raw) != 8 {
		return -1, fmt.Errorf("invalid performance finality")
	}

	epoch := int64(binary.BigEndian.Uint64(raw))

	if epoch < 0 {
		return -1, fmt.Errorf("invalid finalized epoch")
	}

	return epoch, nil
}

func (k Keeper) finalizePerformanceThrough(
	ctx context.Context,
	epoch int64,
) error {
	if epoch < 0 {
		return fmt.Errorf("invalid finalization epoch")
	}

	previous, err := k.FinalizedPerformanceEpoch(ctx)
	if err != nil {
		return err
	}

	if epoch < previous {
		return fmt.Errorf("performance finality regression")
	}

	if epoch == previous {
		return nil
	}

	raw := make([]byte, 8)
	binary.BigEndian.PutUint64(raw, uint64(epoch))

	return k.store.OpenKVStore(ctx).
		Set(performanceFinalityKey, raw)
}
