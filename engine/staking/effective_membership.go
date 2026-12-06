package staking

import (
	"context"
	"encoding/json"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var effectiveSetKey = []byte("validator/effective")

func (k Keeper) EffectiveConsensusMembers(
	ctx context.Context,
) ([]ConsensusMember, error) {
	raw, err := k.store.OpenKVStore(ctx).
		Get(effectiveSetKey)

	if err != nil {
		return nil, err
	}

	var members []ConsensusMember

	if raw == nil {
		members, err = k.BootstrapValidators(ctx)
	} else {
		err = json.Unmarshal(raw, &members)
	}

	if err != nil {
		return nil, err
	}

	if _, _, err := membershipPower(members); err != nil {
		return nil, err
	}

	return members, nil
}

func (k Keeper) AdvanceEffectiveMembership(
	ctx sdk.Context,
) (bool, error) {
	cached, commit := ctx.CacheContext()

	members, completed, err :=
		k.CompleteConsensusTransition(cached)

	if err != nil || !completed {
		return false, err
	}

	raw, err := json.Marshal(members)
	if err != nil {
		return false, err
	}

	if err := k.store.OpenKVStore(cached).
		Set(effectiveSetKey, raw); err != nil {
		return false, err
	}

	commit()
	return true, nil
}
