package staking

import (
	"encoding/json"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var performanceMembershipKey = []byte(
	"performance/membership",
)

type PerformanceMembership struct {
	Height  int64
	Members []ConsensusMember
}

func (k Keeper) SavePerformanceMembership(
	ctx sdk.Context,
) error {
	members, err := k.EffectiveConsensusMembers(ctx)
	if err != nil {
		return err
	}

	snapshot := PerformanceMembership{
		Height:  ctx.BlockHeight(),
		Members: members,
	}

	raw, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}

	return k.store.OpenKVStore(ctx).
		Set(performanceMembershipKey, raw)
}

func (k Keeper) PreviousPerformanceMembership(
	ctx sdk.Context,
) (PerformanceMembership, bool, error) {
	var snapshot PerformanceMembership

	raw, err := k.store.OpenKVStore(ctx).
		Get(performanceMembershipKey)

	if err != nil || raw == nil {
		return snapshot, false, err
	}

	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return snapshot, false, err
	}

	if snapshot.Height != ctx.BlockHeight()-1 {
		return snapshot, false, fmt.Errorf(
			"incorrect performance membership height",
		)
	}

	if _, _, err := membershipPower(
		snapshot.Members,
	); err != nil {
		return snapshot, false, err
	}

	return snapshot, true, nil
}
