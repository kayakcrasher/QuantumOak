package staking

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type ValidatorPerformance struct {
	Epoch      int64
	Expected   uint64
	Signed     uint64
	Missed     uint64
	LastHeight int64
}

func performanceKey(epoch int64, address []byte) []byte {
	return []byte(fmt.Sprintf(
		"performance/%020d/%s",
		epoch, hex.EncodeToString(address),
	))
}

func (k Keeper) ValidatorPerformance(
	ctx context.Context,
	epoch int64,
	address []byte,
) (ValidatorPerformance, error) {
	result := ValidatorPerformance{Epoch: epoch}

	if epoch < 0 || len(address) != 20 {
		return result, fmt.Errorf(
			"invalid performance identity",
		)
	}

	raw, err := k.store.OpenKVStore(ctx).
		Get(performanceKey(epoch, address))

	if err != nil || raw == nil {
		return result, err
	}

	if err := json.Unmarshal(raw, &result); err != nil {
		return result, err
	}

	if result.Epoch != epoch ||
		result.Signed > result.Expected ||
		result.Missed != result.Expected-result.Signed ||
		result.LastHeight < 1 ||
		result.Expected == 0 {
		return result, fmt.Errorf(
			"invalid performance record",
		)
	}

	return result, nil
}

func (k Keeper) RecordValidatorParticipation(
	ctx sdk.Context,
	epoch, height int64,
	address []byte,
	signed bool,
) error {
	if height < 1 || height >= ctx.BlockHeight() {
		return fmt.Errorf("invalid participation height")
	}

	cached, commit := ctx.CacheContext()

	finalized, err := k.FinalizedPerformanceEpoch(cached)
	if err != nil {
		return err
	}

	if epoch <= finalized {
		return fmt.Errorf("performance epoch already finalized")
	}

	record, err := k.ValidatorPerformance(
		cached, epoch, address,
	)
	if err != nil {
		return err
	}

	if height <= record.LastHeight {
		return fmt.Errorf(
			"duplicate or out-of-order participation",
		)
	}

	if record.Expected == math.MaxUint64 {
		return fmt.Errorf("performance counter overflow")
	}

	record.Expected++
	record.LastHeight = height

	if signed {
		record.Signed++
	} else {
		record.Missed++
	}

	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}

	if err := k.store.OpenKVStore(cached).
		Set(performanceKey(epoch, address), raw); err != nil {
		return err
	}

	commit()
	return nil
}
