package staking

import (
	"context"
	"errors"

	sdkmath "cosmossdk.io/math"
)

func (k Keeper) readTotal(
	ctx context.Context,
	key string,
) (sdkmath.Int, error) {
	raw, err := k.store.OpenKVStore(ctx).Get([]byte(key))
	if err != nil {
		return sdkmath.ZeroInt(), err
	}

	if raw == nil {
		return sdkmath.ZeroInt(), nil
	}

	value, ok := sdkmath.NewIntFromString(string(raw))

	if !ok || value.IsNegative() {
		return sdkmath.ZeroInt(), errors.New("invalid index")
	}

	return value, nil
}

func (k Keeper) changeTotal(
	ctx context.Context,
	key string,
	delta sdkmath.Int,
) error {
	current, err := k.readTotal(ctx, key)
	if err != nil {
		return err
	}

	next, err := current.SafeAdd(delta)
	if err != nil {
		return err
	}

	if next.IsNegative() {
		return errors.New("index underflow")
	}

	return k.store.OpenKVStore(ctx).Set(
		[]byte(key), []byte(next.String()),
	)
}

func (k Keeper) LockedTotal(
	ctx context.Context,
) (sdkmath.Int, error) {
	return k.readTotal(ctx, "index/locked")
}
