package staking

import (
	"context"
	"encoding/json"
	"fmt"
	"math"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var transitionScheduleKey = []byte("validator/transition")

const ConsensusActivationDelay int64 = 2

type ConsensusTransition struct {
	SubmittedHeight int64
	EffectiveHeight int64
	Members         []ConsensusMember
}

func (k Keeper) PendingTransition(
	ctx context.Context,
) (ConsensusTransition, bool, error) {
	var pending ConsensusTransition

	raw, err := k.store.OpenKVStore(ctx).
		Get(transitionScheduleKey)

	if err != nil || raw == nil {
		return pending, false, err
	}

	if err := json.Unmarshal(raw, &pending); err != nil {
		return pending, false, err
	}

	if pending.SubmittedHeight < 1 ||
		pending.SubmittedHeight > math.MaxInt64-ConsensusActivationDelay ||
		pending.EffectiveHeight != pending.SubmittedHeight+ConsensusActivationDelay {
		return pending, false, fmt.Errorf(
			"invalid transition schedule",
		)
	}

	if _, _, err := membershipPower(pending.Members); err != nil {
		return pending, false, err
	}

	return pending, true, nil
}

func (k Keeper) ScheduleConsensusTransition(
	ctx sdk.Context,
	previous, next []ConsensusMember,
) error {
	height := ctx.BlockHeight()

	if height < 1 ||
		height > math.MaxInt64-ConsensusActivationDelay {
		return fmt.Errorf("invalid submission height")
	}

	_, found, err := k.PendingTransition(ctx)
	if err != nil {
		return err
	}

	if found {
		return fmt.Errorf("transition already pending")
	}

	safe, err := SafeConsensusTransition(previous, next)
	if err != nil {
		return err
	}

	if !safe {
		return fmt.Errorf("unsafe consensus transition")
	}

	pending := ConsensusTransition{
		SubmittedHeight: height,
		EffectiveHeight: height + ConsensusActivationDelay,
		Members:         next,
	}

	raw, err := json.Marshal(pending)
	if err != nil {
		return err
	}

	return k.store.OpenKVStore(ctx).
		Set(transitionScheduleKey, raw)
}

func (k Keeper) CompleteConsensusTransition(
	ctx sdk.Context,
) ([]ConsensusMember, bool, error) {
	pending, found, err := k.PendingTransition(ctx)

	if err != nil || !found {
		return nil, false, err
	}

	if ctx.BlockHeight() < pending.EffectiveHeight {
		return nil, false, nil
	}

	if err := k.store.OpenKVStore(ctx).
		Delete(transitionScheduleKey); err != nil {
		return nil, false, err
	}

	return pending.Members, true, nil
}
