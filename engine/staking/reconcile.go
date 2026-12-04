package staking

import (
	"context"
	"errors"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

type BalanceReader interface {
	GetBalance(
		context.Context,
		sdk.AccAddress,
		string,
	) sdk.Coin
}

func (k Keeper) Reconcile(
	ctx context.Context,
	bank BalanceReader,
	epoch int64,
) (StakeSnapshot, error) {
	snapshot, err := k.Snapshot(ctx, epoch)
	if err != nil {
		return snapshot, err
	}

	address := authtypes.NewModuleAddress(EscrowModule)

	balance := bank.GetBalance(
		ctx, address, monetary.BaseDenom,
	)

	if !balance.Amount.Equal(snapshot.Locked) {
		return snapshot, errors.New("stake escrow mismatch")
	}

	return snapshot, nil
}
