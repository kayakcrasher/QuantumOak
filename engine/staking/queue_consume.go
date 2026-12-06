package staking

import (
	"errors"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k Keeper) consume(
	ctx sdk.Context,
	entry QueueEntry,
) error {
	bond, found, err := k.GetBond(
		ctx, entry.Owner, entry.Nonce,
	)

	if err != nil {
		return err
	}

	if !found || bond.Released {
		return errors.New("unavailable scheduled bond")
	}

	if err := bond.Validate(); err != nil {
		return err
	}

	switch entry.Kind {
	case ActivationQueue:
		if bond.ActivationEpoch != entry.Epoch {
			return errors.New("activation epoch mismatch")
		}

	case DeactivationQueue:
		if bond.DeactivationEpoch != entry.Epoch {
			return errors.New("deactivation epoch mismatch")
		}

	default:
		return errors.New("unknown operation")
	}

	store := k.store.OpenKVStore(ctx)

	exists, err := store.Has(queueKey(entry))
	if err != nil {
		return err
	}

	if !exists {
		return errors.New("operation already consumed")
	}

	if err := k.applyWeight(
		ctx, bond, entry.Kind == ActivationQueue,
	); err != nil {
		return err
	}

	if err := k.checkpointPoolWeight(
		ctx, bond.PoolID, entry.Epoch,
	); err != nil {
		return err
	}

	if err := store.Delete(queueKey(entry)); err != nil {
		return err
	}

	return k.changeTotal(
		ctx,
		queueCountKey(entry.Kind, entry.Epoch),
		sdkmath.NewInt(-1),
	)
}
