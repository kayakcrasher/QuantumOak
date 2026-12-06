package staking

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
)

func (k Keeper) ConsensusCollateralLocked(
	ctx context.Context,
	poolID string,
) (bool, error) {
	key, found, err := k.ValidatorKey(ctx, poolID)
	if err != nil || !found {
		return false, err
	}

	enabled, err := k.StakeConsensusEnabled(ctx)
	if err != nil || !enabled {
		return false, err
	}

	raw, err := k.store.OpenKVStore(ctx).
		Get(submittedSetKey)
	if err != nil {
		return false, err
	}

	var members []ConsensusMember

	if raw == nil {
		members, err = k.BootstrapValidators(ctx)
	} else {
		err = json.Unmarshal(raw, &members)
	}

	if err != nil {
		return false, err
	}

	if _, _, err := membershipPower(members); err != nil {
		return false, err
	}

	for _, member := range members {
		if bytes.Equal(member.PublicKey, key.Key) {
			return true, nil
		}
	}

	effective, err := k.EffectiveConsensusMembers(ctx)
	if err != nil {
		return false, err
	}

	for _, member := range effective {
		if bytes.Equal(member.PublicKey, key.Key) {
			return true, nil
		}
	}

	pending, found, err := k.PendingTransition(ctx)
	if err != nil {
		return false, err
	}

	if found {
		for _, member := range pending.Members {
			if bytes.Equal(member.PublicKey, key.Key) {
				return true, nil
			}
		}
	}

	return false, nil
}

func (k Keeper) GuardCollateralWithdrawal(
	ctx context.Context,
	owner, poolID string,
) error {
	if owner != poolID {
		return nil
	}

	locked, err := k.ConsensusCollateralLocked(
		ctx, poolID,
	)
	if err != nil {
		return err
	}

	if locked {
		return fmt.Errorf(
			"validator collateral remains locked by consensus",
		)
	}

	return nil
}
