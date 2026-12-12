package principal

import (
	"context"
	"errors"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

type Bank interface {
	GetBalance(
		context.Context,
		sdk.AccAddress,
		string,
	) sdk.Coin

	SendCoins(
		context.Context,
		sdk.AccAddress,
		sdk.AccAddress,
		sdk.Coins,
	) error
}

func (k Keeper) Transfer(
	ctx sdk.Context,
	bank Bank,
	from sdk.AccAddress,
	to sdk.AccAddress,
	amount sdkmath.Int,
) error {
	if amount.IsNil() || !amount.IsPositive() {
		return errors.New("invalid transfer amount")
	}

	cached, commit := ctx.CacheContext()

	fromBalance := bank.GetBalance(
		cached, from, monetary.BaseDenom,
	)

	toBalance := bank.GetBalance(
		cached, to, monetary.BaseDenom,
	)

	_, err := k.Move(
		cached,
		from,
		to,
		fromBalance.Amount,
		toBalance.Amount,
		amount,
	)
	if err != nil {
		return err
	}

	coins := sdk.NewCoins(
		sdk.NewCoin(monetary.BaseDenom, amount),
	)

	if err := bank.SendCoins(
		cached, from, to, coins,
	); err != nil {
		return err
	}

	commit()
	return nil
}
