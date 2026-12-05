package staking

import (
	"context"
	"encoding/binary"
	"errors"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

var genesisTimeKey = []byte("clock/genesis")

func (k Keeper) InitClock(
	ctx context.Context,
	timestamp int64,
) error {
	if timestamp < 0 {
		return errors.New("invalid genesis time")
	}

	store := k.store.OpenKVStore(ctx)

	exists, err := store.Has(genesisTimeKey)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("clock already initialized")
	}

	raw := make([]byte, 8)
	binary.BigEndian.PutUint64(raw, uint64(timestamp))

	return store.Set(genesisTimeKey, raw)
}

func (k Keeper) GenesisTime(
	ctx context.Context,
) (int64, error) {
	raw, err := k.store.OpenKVStore(ctx).Get(genesisTimeKey)
	if err != nil {
		return 0, err
	}

	if len(raw) != 8 {
		return 0, errors.New("invalid or missing clock")
	}

	timestamp := int64(binary.BigEndian.Uint64(raw))
	if timestamp < 0 {
		return 0, errors.New("invalid genesis time")
	}

	return timestamp, nil
}

func (k Keeper) CurrentEpoch(
	ctx context.Context,
	timestamp int64,
) (int64, error) {
	genesis, err := k.GenesisTime(ctx)
	if err != nil {
		return 0, err
	}

	return monetary.EpochAt(genesis, timestamp)
}
