package staking

import (
	"context"
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

type ReleaseBank interface {
	SendCoinsFromModuleToAccount(
		context.Context,
		string,
		sdk.AccAddress,
		sdk.Coins,
	) error
}

func (k Keeper) Release(
	ctx sdk.Context,
	bank ReleaseBank,
	owner sdk.AccAddress,
	nonce uint64,
	epoch int64,
) (Bond, error) {
	cached, commit := ctx.CacheContext()

	bond, found, err := k.GetBond(
		cached, owner.String(), nonce,
	)

	if err != nil {
		return Bond{}, err
	}

	if !found || bond.Released {
		return Bond{}, errors.New("unavailable bond")
	}

	if bond.ReleaseEpoch == 0 ||
		epoch < bond.ReleaseEpoch {
		return Bond{}, errors.New("bond not matured")
	}

	completed, err := k.CompletedEpoch(cached)
	if err != nil {
		return Bond{}, err
	}

	if completed < bond.ReleaseEpoch {
		return Bond{}, errors.New("release epoch not completed")
	}

	if err := k.GuardCollateralWithdrawal(
		cached, owner.String(), bond.PoolID,
	); err != nil {
		return Bond{}, err
	}

	coins := sdk.NewCoins(
		sdk.NewCoin(monetary.BaseDenom, bond.Amount),
	)

	if err := bank.SendCoinsFromModuleToAccount(
		cached, EscrowModule, owner, coins,
	); err != nil {
		return Bond{}, err
	}

	bond.Released = true

	if err := k.saveBond(cached, bond); err != nil {
		return Bond{}, err
	}

	if err := k.changeTotal(cached, "index/locked", bond.Amount.Neg()); err != nil {
		return Bond{}, err
	}

	commit()

	return bond, nil
}
