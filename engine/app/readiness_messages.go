package app

import (
	"context"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	types "github.com/kayakcrasher/QuantumOak/engine/staking/types"
)

func (s *stakingMessages) ValidatorReady(
	goctx context.Context,
	msg *types.MsgValidatorReady,
) (*types.MsgValidatorReadyResponse, error) {
	ctx := sdk.UnwrapSDKContext(goctx)

	operator, err := sdk.AccAddressFromBech32(msg.Operator)
	if err != nil {
		return nil, err
	}

	pool, found, err := s.app.StakingKeeper.GetPool(
		ctx, msg.PoolId,
	)
	if err != nil {
		return nil, err
	}

	if !found || pool.Operator != operator.String() {
		return nil, fmt.Errorf("pool operator required")
	}

	if msg.Ready {
		err = s.app.StakingKeeper.MarkValidatorReady(
			ctx, pool.ID,
		)
	} else {
		err = s.app.StakingKeeper.ClearValidatorReady(
			ctx, pool.ID,
		)
	}

	if err != nil {
		return nil, err
	}

	return &types.MsgValidatorReadyResponse{}, nil
}
