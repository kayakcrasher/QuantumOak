package staking

import (
	"context"
	"encoding/json"
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var publishedSetKey = []byte("validator/published")

type PublishedSet struct {
	Epoch      int64
	Validators []ValidatorCandidate
}

func (k Keeper) PublishedValidators(
	ctx context.Context,
) (PublishedSet, bool, error) {
	var result PublishedSet

	raw, err := k.store.OpenKVStore(ctx).Get(publishedSetKey)
	if err != nil || raw == nil {
		return result, false, err
	}

	if err := json.Unmarshal(raw, &result); err != nil {
		return result, false, err
	}

	return result, true, nil
}

func (k Keeper) PublishValidators(
	ctx sdk.Context,
) (PublishedSet, error) {
	var result PublishedSet

	cached, commit := ctx.CacheContext()

	epoch, err := k.CompletedEpoch(cached)
	if err != nil {
		return result, err
	}

	previous, found, err := k.PublishedValidators(cached)
	if err != nil {
		return result, err
	}

	if found && epoch <= previous.Epoch {
		return result, errors.New("epoch already published")
	}

	selected, err := k.ActiveValidators(cached)
	if err != nil {
		return result, err
	}

	if len(selected) == 0 {
		return result, errors.New("empty validator set")
	}

	result = PublishedSet{
		Epoch:      epoch,
		Validators: selected,
	}

	raw, err := json.Marshal(result)
	if err != nil {
		return PublishedSet{}, err
	}

	store := k.store.OpenKVStore(cached)

	if err := store.Set(publishedSetKey, raw); err != nil {
		return PublishedSet{}, err
	}

	commit()
	return result, nil
}
