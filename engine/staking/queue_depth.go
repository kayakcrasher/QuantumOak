package staking

import (
	"context"
	"errors"
)

func (k Keeper) QueueDepth(
	ctx context.Context,
	kind QueueKind,
	epoch int64,
) (uint64, error) {
	if !kind.Valid() || epoch < 1 {
		return 0, errors.New("invalid queue")
	}

	count, err := k.readTotal(
		ctx, queueCountKey(kind, epoch),
	)
	if err != nil {
		return 0, err
	}

	if !count.IsUint64() ||
		count.Uint64() > MaxScheduledPerEpoch {
		return 0, errors.New("invalid queue depth")
	}

	return count.Uint64(), nil
}
