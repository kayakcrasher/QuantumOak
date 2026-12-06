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

	if _, err := k.AdvanceEffectiveMembership(cached); err != nil {
		return nil, err
	}

	_, pending, err := k.PendingTransition(cached)
	if err != nil {
		return nil, err
	}

	if pending {
		commit()
		return nil, nil
	}

	processing, err := k.ProcessingEpoch(cached)
	if err != nil {
		return nil, err
	}

	if processing != 0 {
		commit()
		return nil, nil
	}

	epoch, err := k.CompletedEpoch(cached)
	if err != nil {
		return nil, err
	}

	if epoch == 0 {
		commit()
		return nil, nil
	}

	selected, err := k.ActiveValidators(cached)
	if err != nil {
		return nil, err
	}

	if len(selected) == 0 {
		commit()
		return nil, nil
	}

	target, err := k.ConsensusMembers(cached, selected)
	if err != nil {
		return nil, err
	}

	previous, err := k.EffectiveConsensusMembers(cached)
	if err != nil {
		return nil, err
	}

	next, reached, err := PlanConsensusTransition(
		previous, target,
	)
	if err != nil {
		return nil, err
	}

	updates, err := ReconcileConsensus(previous, next)
	if err != nil {
		return nil, err
	}

	if len(updates) > 0 {
		if err := k.ScheduleConsensusTransition(
			cached, previous, next,
		); err != nil {
			return nil, err
		}

		raw, err := json.Marshal(next)
		if err != nil {
			return nil, err
		}

		if err := k.store.OpenKVStore(cached).
			Set(submittedSetKey, raw); err != nil {
			return nil, err
		}
	}

	if reached {
		published, found, err :=
			k.PublishedValidators(cached)

		if err != nil {
			return nil, err
		}

		if !found || published.Epoch < epoch {
			if _, err := k.PublishValidators(cached); err != nil {
				return nil, err
			}
		}
	}

	commit()
	return updates, nil
}
