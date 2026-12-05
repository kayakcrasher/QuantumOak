package app

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/staking"
	types "github.com/kayakcrasher/QuantumOak/engine/staking/types"
)

type stakingMessages struct {
	types.UnimplementedMsgServer
	app *Application
}

func (s stakingMessages) RegisterPool(
	goctx context.Context,
	msg *types.MsgRegisterPool,
) (*types.MsgRegisterPoolResponse, error) {
	ctx := sdk.UnwrapSDKContext(goctx)

	operator, err := sdk.AccAddressFromBech32(msg.Operator)
	if err != nil {
		return nil, err
	}

	account := s.app.AccountKeeper.GetAccount(ctx, operator)
	if account == nil || account.GetPubKey() == nil {
		return nil, fmt.Errorf("operator key unavailable")
	}

	pool, err := s.app.StakingKeeper.RegisterPool(
		ctx,
		account.GetPubKey(),
		msg.Name,
		staking.Category(msg.Category),
		int64(msg.CommissionBps),
	)
	if err != nil {
		return nil, err
	}

	return &types.MsgRegisterPoolResponse{
		PoolId: pool.ID,
	}, nil
}

func (s stakingMessages) Delegate(
	goctx context.Context,
	msg *types.MsgDelegate,
) (*types.MsgDelegateResponse, error) {
	ctx := sdk.UnwrapSDKContext(goctx)

	owner, err := sdk.AccAddressFromBech32(msg.Owner)
	if err != nil {
		return nil, err
	}

	if len(msg.AmountAtoms) == 0 ||
		len(msg.AmountAtoms) > 78 {
		return nil, fmt.Errorf("invalid stake amount")
	}

	amount, ok := sdkmath.NewIntFromString(msg.AmountAtoms)
	if !ok || !amount.IsPositive() ||
		amount.String() != msg.AmountAtoms {
		return nil, fmt.Errorf("invalid stake amount")
	}

	epoch, err := s.app.StakingKeeper.CurrentEpoch(
		ctx, ctx.BlockTime().Unix(),
	)
	if err != nil {
		return nil, err
	}

	bond, err := s.app.StakingKeeper.Delegate(
		ctx, s.app.BankKeeper, owner,
		msg.PoolId, amount, epoch, msg.Nonce,
	)
	if err != nil {
		return nil, err
	}

	return &types.MsgDelegateResponse{
		ActivationEpoch: bond.ActivationEpoch,
	}, nil
}

func (s stakingMessages) Unbond(
	goctx context.Context,
	msg *types.MsgUnbond,
) (*types.MsgUnbondResponse, error) {
	ctx := sdk.UnwrapSDKContext(goctx)

	owner, err := sdk.AccAddressFromBech32(msg.Owner)
	if err != nil {
		return nil, err
	}

	epoch, err := s.app.StakingKeeper.CurrentEpoch(
		ctx, ctx.BlockTime().Unix(),
	)
	if err != nil {
		return nil, err
	}

	bond, err := s.app.StakingKeeper.Unbond(
		ctx, owner, msg.Nonce, epoch,
	)
	if err != nil {
		return nil, err
	}

	return &types.MsgUnbondResponse{
		DeactivationEpoch: bond.DeactivationEpoch,
		ReleaseEpoch:      bond.ReleaseEpoch,
	}, nil
}

func (s stakingMessages) Release(
	goctx context.Context,
	msg *types.MsgRelease,
) (*types.MsgReleaseResponse, error) {
	ctx := sdk.UnwrapSDKContext(goctx)

	owner, err := sdk.AccAddressFromBech32(msg.Owner)
	if err != nil {
		return nil, err
	}

	epoch, err := s.app.StakingKeeper.CurrentEpoch(
		ctx, ctx.BlockTime().Unix(),
	)
	if err != nil {
		return nil, err
	}

	_, err = s.app.StakingKeeper.Release(
		ctx, s.app.BankKeeper,
		owner, msg.Nonce, epoch,
	)
	if err != nil {
		return nil, err
	}

	return &types.MsgReleaseResponse{}, nil
}

var _ types.MsgServer = &stakingMessages{}
