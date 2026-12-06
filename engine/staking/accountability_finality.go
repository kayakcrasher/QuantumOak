package staking

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

func (k Keeper) CompletedAccountabilityEpoch(
	ctx context.Context,
) (int64, error) {
	raw, err := k.store.OpenKVStore(ctx).
		Get(accountabilityCursorKey)

	if err != nil {
		return -1, err
	}

	if raw == nil {
		return -1, nil
	}

	var cursor AccountabilityCursor

	if err := json.Unmarshal(raw, &cursor); err != nil {
		return -1, err
	}

	if cursor.Epoch < 0 {
		return -1, fmt.Errorf("invalid accountability epoch")
	}

	if cursor.After != "" {
		address, err := hex.DecodeString(cursor.After)

		if err != nil || len(address) != 20 {
			return -1, fmt.Errorf("invalid accountability position")
		}
	}

	return cursor.Epoch - 1, nil
}

func (k Keeper) RequireSettlementReady(
	ctx context.Context,
	epoch int64,
) error {
	if epoch < 0 {
		return fmt.Errorf("invalid settlement epoch")
	}

	enabled, err := k.StakeConsensusEnabled(ctx)
	if err != nil {
		return err
	}

	if !enabled {
		return fmt.Errorf("stake consensus disabled")
	}

	staking, err := k.CompletedEpoch(ctx)
	if err != nil {
		return err
	}

	performance, err := k.FinalizedPerformanceEpoch(ctx)
	if err != nil {
		return err
	}

	accountability, err := k.CompletedAccountabilityEpoch(ctx)
	if err != nil {
		return err
	}

	if epoch > staking {
		return fmt.Errorf("staking settlement incomplete")
	}

	if epoch > performance {
		return fmt.Errorf("performance settlement incomplete")
	}

	if epoch > accountability {
		return fmt.Errorf("accountability settlement incomplete")
	}

	return nil
}
