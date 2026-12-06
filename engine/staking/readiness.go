package staking

import (
	"context"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func readinessKey(poolID string) []byte {
	return []byte("validator/ready/" + poolID)
}

func (k Keeper) ValidatorReady(
	ctx context.Context,
	poolID string,
) (bool, error) {
	return k.store.OpenKVStore(ctx).Has(
		readinessKey(poolID),
	)
}

func (k Keeper) MarkValidatorReady(
	ctx sdk.Context,
	poolID string,
) error {
	cached, commit := ctx.CacheContext()

	_, found, err := k.ValidatorKey(cached, poolID)
	if err != nil {
		return err
	}

	if !found {
		return fmt.Errorf("validator not registered")
	}

	weight, err := k.IndexedPoolWeight(cached, poolID)
	if err != nil {
		return err
	}

	if !weight.Eligible() {
		return fmt.Errorf("insufficient active pledge")
	}

	store := k.store.OpenKVStore(cached)

	if err := store.Set(
		readinessKey(poolID), []byte{1},
	); err != nil {
		return err
	}

	commit()
	return nil
}

func (k Keeper) ClearValidatorReady(
	ctx sdk.Context,
	poolID string,
) error {
	return k.store.OpenKVStore(ctx).Delete(
		readinessKey(poolID),
	)
}
