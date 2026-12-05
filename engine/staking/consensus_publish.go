package staking

import (
	"encoding/json"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

var submittedSetKey = []byte("validator/submitted")

func (k Keeper) AdvanceConsensus(
	ctx sdk.Context,
) ([]abci.ValidatorUpdate, error) {
	cached, commit := ctx.CacheContext()

	processing, err := k.ProcessingEpoch(cached)
	if err != nil {
		return nil, err
	}
	if processing != 0 {
		return nil, nil
	}

	epoch, err := k.CompletedEpoch(cached)
	if err != nil {
		return nil, err
	}

	if epoch == 0 {
		return nil, nil
	}

	published, found, err := k.PublishedValidators(cached)
	if err != nil {
		return nil, err
	}
	if found && published.Epoch >= epoch {
		return nil, nil
	}

	selected, err := k.ActiveValidators(cached)
	if err != nil {
		return nil, err
	}
	if len(selected) == 0 {
		return nil, nil
	}

	next, err := k.ConsensusMembers(cached, selected)
	if err != nil {
		return nil, err
	}

	store := k.store.OpenKVStore(cached)

	raw, err := store.Get(submittedSetKey)
	if err != nil {
		return nil, err
	}

	var previous []ConsensusMember

	if raw == nil {
		previous, err = k.BootstrapValidators(cached)
	} else {
		err = json.Unmarshal(raw, &previous)
	}
	if err != nil {
		return nil, err
	}

	updates, err := ReconcileConsensus(previous, next)
	if err != nil {
		return nil, err
	}

	if _, err := k.PublishValidators(cached); err != nil {
		return nil, err
	}

	raw, err = json.Marshal(next)
	if err != nil {
		return nil, err
	}

	if err := store.Set(submittedSetKey, raw); err != nil {
		return nil, err
	}

	commit()
	return updates, nil
}
