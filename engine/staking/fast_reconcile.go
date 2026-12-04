package staking

import (
	"context"
	"errors"

	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func (k Keeper) ReconcileLocked(
	ctx context.Context,
	bank BalanceReader,
) error {
	locked, err := k.LockedTotal(ctx)
	if err != nil {
		return err
	}

	escrow := authtypes.NewModuleAddress(EscrowModule)

	balance := bank.GetBalance(
		ctx, escrow, monetary.BaseDenom,
	)

	if !balance.Amount.Equal(locked) {
		return errors.New("indexed escrow mismatch")
	}

	return nil
}
