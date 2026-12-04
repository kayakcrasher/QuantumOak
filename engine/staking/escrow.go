package staking

import (
	"context"
	"errors"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

const EscrowModule = "qoak_stake_escrow"

type EscrowBank interface {
	SendCoinsFromAccountToModule(
		context.Context,
		sdk.AccAddress,
		string,
		sdk.Coins,
	) error
}

func lockStake(
	ctx context.Context,
	bank EscrowBank,
	owner sdk.AccAddress,
	amount sdkmath.Int,
) error {
	if len(owner) == 0 {
		return errors.New("missing stake owner")
	}

	if err := ValidateDelegation(amount); err != nil {
		return err
	}

	coins := sdk.NewCoins(
		sdk.NewCoin(monetary.BaseDenom, amount),
	)

	return bank.SendCoinsFromAccountToModule(
		ctx, owner, EscrowModule, coins,
	)
}
