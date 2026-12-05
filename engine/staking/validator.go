package staking

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	"github.com/kayakcrasher/QuantumOak/engine/accounts"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func validatorKey(pool string) []byte {
	return []byte("validator/pool/" + pool)
}

func validatorOwnerKey(key []byte) []byte {
	return []byte("validator/key/" + hex.EncodeToString(key))
}

func (k Keeper) RegisterValidator(
	ctx sdk.Context,
	poolID string,
	key *mldsa65.PubKey,
) error {
	if err := accounts.ValidatePublicKey(key); err != nil {
		return err
	}

	cached, commit := ctx.CacheContext()

	pool, found, err := k.GetPool(cached, poolID)
	if err != nil {
		return err
	}
	if !found {
		return errors.New("unknown pool")
	}

	if sdk.AccAddress(key.Address()).String() == pool.Operator {
		return errors.New("consensus key must differ from operator key")
	}

	store := k.store.OpenKVStore(cached)

	keys := [][]byte{
		validatorKey(poolID),
		validatorOwnerKey(key.Key),
	}

	for _, index := range keys {
		exists, err := store.Has(index)
		if err != nil {
			return err
		}
		if exists {
			return errors.New("validator already registered")
		}
	}

	if err := store.Set(keys[0], key.Key); err != nil {
		return err
	}

	if err := store.Set(keys[1], []byte(poolID)); err != nil {
		return err
	}

	if err := k.reserveValidatorSlot(cached); err != nil {
		return err
	}

	commit()
	return nil
}

func (k Keeper) ValidatorKey(
	ctx context.Context,
	poolID string,
) (*mldsa65.PubKey, bool, error) {
	store := k.store.OpenKVStore(ctx)

	raw, err := store.Get(validatorKey(poolID))
	if err != nil || raw == nil {
		return nil, false, err
	}

	key := &mldsa65.PubKey{Key: raw}

	if err := accounts.ValidatePublicKey(key); err != nil {
		return nil, false, err
	}

	owner, err := store.Get(validatorOwnerKey(raw))
	if err != nil {
		return nil, false, err
	}

	if !bytes.Equal(owner, []byte(poolID)) {
		return nil, false, errors.New("validator index mismatch")
	}

	return key, true, nil
}
