package staking

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

const ProtocolRewardBPS int64 = monetary.MaxStakeRewardBPS

func epochBlockKey(epoch int64) string {
	return fmt.Sprintf("reward/blocks/%020d", epoch)
}

func (k Keeper) EpochCommittedBlocks(
	ctx context.Context,
	epoch int64,
) (uint64, error) {
	if epoch < 0 {
		return 0, fmt.Errorf("invalid reward epoch")
	}

	count, err := k.readTotal(ctx, epochBlockKey(epoch))
	if err != nil {
		return 0, err
	}

	if !count.IsUint64() {
		return 0, fmt.Errorf("epoch block count overflow")
	}

	return count.Uint64(), nil
}

func (k Keeper) recordEpochBlock(
	ctx context.Context,
	epoch int64,
) error {
	finalized, err := k.FinalizedPerformanceEpoch(ctx)
	if err != nil {
		return err
	}

	if epoch <= finalized {
		return fmt.Errorf("epoch block count finalized")
	}

	return k.changeTotal(
		ctx,
		epochBlockKey(epoch),
		sdkmath.OneInt(),
	)
}
