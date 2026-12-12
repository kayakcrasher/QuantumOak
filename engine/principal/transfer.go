package principal

import (
	"errors"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k Keeper) Move(
	ctx sdk.Context,
	from sdk.AccAddress,
	to sdk.AccAddress,
	fromTotal sdkmath.Int,
	toTotal sdkmath.Int,
	amount sdkmath.Int,
) (sdkmath.Int, error) {
	zero := sdkmath.ZeroInt()

	if len(from) == 0 || len(to) == 0 {
		return zero, errors.New("missing transfer address")
	}

	if amount.IsNil() || !amount.IsPositive() {
		return zero, errors.New("invalid transfer amount")
	}

	cached, commit := ctx.CacheContext()

	if _, err := k.GenesisTotal(cached); err != nil {
		return zero, err
	}

	fromPrincipal, err := k.Principal(
		cached, from.String(),
	)
	if err != nil {
		return zero, err
	}

	toPrincipal, err := k.Principal(
		cached, to.String(),
	)
	if err != nil {
		return zero, err
	}

	sender := Balance{
		Total:     fromTotal,
		Principal: fromPrincipal,
	}

	recipient := Balance{
		Total:     toTotal,
		Principal: toPrincipal,
	}

	remaining, moved, err := sender.Debit(amount)
	if err != nil {
		return zero, err
	}

	if err := recipient.Validate(); err != nil {
		return zero, err
	}

	if from.Equals(to) {
		if !fromTotal.Equal(toTotal) {
			return zero, errors.New("inconsistent self transfer")
		}
		return zero, nil
	}

	recipient, err = recipient.Credit(moved)
	if err != nil {
		return zero, err
	}

	kv := k.store.OpenKVStore(cached)

	if err := kv.Set(
		accountKey(from.String()),
		[]byte(remaining.Principal.String()),
	); err != nil {
		return zero, err
	}

	if err := kv.Set(
		accountKey(to.String()),
		[]byte(recipient.Principal.String()),
	); err != nil {
		return zero, err
	}

	commit()

	return moved.Principal, nil
}
