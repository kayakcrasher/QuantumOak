package principal

import (
	"context"
	"errors"

	"cosmossdk.io/core/store"
	sdkmath "cosmossdk.io/math"
)

const StoreKey = "qoakprincipal"

type Keeper struct {
	store store.KVStoreService
}

func NewKeeper(service store.KVStoreService) Keeper {
	return Keeper{store: service}
}

func accountKey(address string) []byte {
	return []byte("account/" + address)
}

func (k Keeper) read(
	ctx context.Context,
	key []byte,
) (sdkmath.Int, error) {
	raw, err := k.store.OpenKVStore(ctx).Get(key)
	if err != nil {
		return sdkmath.ZeroInt(), err
	}

	if raw == nil {
		return sdkmath.ZeroInt(), nil
	}

	value, ok := sdkmath.NewIntFromString(string(raw))

	if !ok || value.IsNegative() {
		return sdkmath.ZeroInt(), errors.New(
			"corrupt principal state",
		)
	}

	return value, nil
}

func (k Keeper) Principal(
	ctx context.Context,
	address string,
) (sdkmath.Int, error) {
	if address == "" {
		return sdkmath.ZeroInt(), errors.New(
			"missing principal address",
		)
	}

	return k.read(ctx, accountKey(address))
}

func (k Keeper) Initialized(
	ctx context.Context,
) (bool, error) {
	return k.store.OpenKVStore(ctx).Has(
		[]byte("genesis/total"),
	)
}

func (k Keeper) GenesisTotal(
	ctx context.Context,
) (sdkmath.Int, error) {
	ok, err := k.Initialized(ctx)
	if err != nil {
		return sdkmath.ZeroInt(), err
	}

	if !ok {
		return sdkmath.ZeroInt(), errors.New(
			"principal ledger not initialized",
		)
	}

	return k.read(ctx, []byte("genesis/total"))
}
