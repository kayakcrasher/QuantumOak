package staking

import (
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

const BlockStakeBudget = 128

func (k Keeper) AdvanceEpoch(
	ctx sdk.Context,
) (EpochProgress, error) {
	current, err := k.CurrentEpoch(
		ctx, ctx.BlockTime().Unix(),
	)
	if err != nil {
		return EpochProgress{}, err
	}

	completed, err := k.CompletedEpoch(ctx)
	if err != nil {
		return EpochProgress{}, err
	}

	if current < completed {
		return EpochProgress{}, errors.New(
			"epoch clock behind completed state",
		)
	}

	if current == completed {
		return EpochProgress{
			Epoch:    completed,
			Complete: true,
		}, nil
	}

	return k.ProcessEpoch(
		ctx,
		completed+1,
		BlockStakeBudget,
	)
}
