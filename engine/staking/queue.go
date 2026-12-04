package staking

import (
	"encoding/json"
	"errors"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k Keeper) enqueue(
	ctx sdk.Context,
	entry QueueEntry,
) error {
	if !entry.Kind.Valid() ||
		entry.Epoch < 1 || entry.Owner == "" {
		return errors.New("invalid queue entry")
	}

	cached, commit := ctx.CacheContext()
	store := k.store.OpenKVStore(cached)

	completed, err := k.CompletedEpoch(cached)
	if err != nil {
		return err
	}

	processing, err := k.ProcessingEpoch(cached)
	if err != nil {
		return err
	}

	if entry.Epoch <= completed ||
		(processing != 0 && entry.Epoch <= processing) {
		return errors.New("epoch queue closed")
	}

	key := queueKey(entry)
	counter := queueCountKey(entry.Kind, entry.Epoch)

	exists, err := store.Has(key)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("duplicate queue entry")
	}

	count, err := k.readTotal(cached, counter)
	if err != nil {
		return err
	}

	if count.GTE(sdkmath.NewInt(MaxScheduledPerEpoch)) {
		return errors.New("epoch queue capacity exhausted")
	}

	raw, err := json.Marshal(entry)
	if err != nil {
		return err
	}

	if err := store.Set(key, raw); err != nil {
		return err
	}

	if err := k.changeTotal(
		cached, counter, sdkmath.OneInt(),
	); err != nil {
		return err
	}

	commit()
	return nil
}
