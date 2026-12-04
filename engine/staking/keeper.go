package staking

import (
	"context"
	"encoding/json"
	"errors"

	"cosmossdk.io/core/store"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
)

const StoreKey = "qoakstaking"

type Keeper struct {
	store store.KVStoreService
}

func NewKeeper(service store.KVStoreService) Keeper {
	return Keeper{store: service}
}

func poolKey(id string) []byte {
	return []byte("pool/" + id)
}

func (k Keeper) GetPool(
	ctx context.Context,
	id string,
) (Pool, bool, error) {
	raw, err := k.store.OpenKVStore(ctx).Get(poolKey(id))

	if err != nil {
		return Pool{}, false, err
	}

	if raw == nil {
		return Pool{}, false, nil
	}

	var pool Pool

	if err := json.Unmarshal(raw, &pool); err != nil {
		return Pool{}, false, err
	}

	if pool.ID != id || pool.Operator != id {
		return Pool{}, false, errors.New("pool identity mismatch")
	}

	return pool, true, nil
}

func (k Keeper) RegisterPool(
	ctx context.Context,
	key cryptotypes.PubKey,
	name string,
	category Category,
	commission int64,
) (Pool, error) {
	pool, err := NewPool(
		key, name, category, commission,
	)

	if err != nil {
		return Pool{}, err
	}

	_, exists, err := k.GetPool(ctx, pool.ID)

	if err != nil {
		return Pool{}, err
	}

	if exists {
		return Pool{}, errors.New("pool already registered")
	}

	raw, err := json.Marshal(pool)

	if err != nil {
		return Pool{}, err
	}

	err = k.store.OpenKVStore(ctx).Set(
		poolKey(pool.ID), raw,
	)

	if err != nil {
		return Pool{}, err
	}

	return pool, nil
}
