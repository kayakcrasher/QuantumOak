package staking

import (
	"encoding/json"
	"errors"
	"math"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

type Bond struct {
	Owner             string
	PoolID            string
	Amount            sdkmath.Int
	ActivationEpoch   int64
	DeactivationEpoch int64
	ReleaseEpoch      int64
	Released          bool
	Nonce             uint64
}

func bondKey(owner string, nonce uint64) []byte {
	key, _ := json.Marshal(struct {
		Owner string
		Nonce uint64
	}{owner, nonce})

	return append([]byte("bond/"), key...)
}

func (k Keeper) Delegate(
	ctx sdk.Context,
	bank EscrowBank,
	owner sdk.AccAddress,
	poolID string,
	amount sdkmath.Int,
	epoch int64,
	nonce uint64,
) (Bond, error) {
	if epoch < 0 || epoch > math.MaxInt64-ActivationEpochs {
		return Bond{}, errors.New("invalid epoch")
	}

	if err := ValidateDelegation(amount); err != nil {
		return Bond{}, err
	}

	cached, commit := ctx.CacheContext()

	_, found, err := k.GetPool(cached, poolID)

	if err != nil {
		return Bond{}, err
	}

	if !found {
		return Bond{}, errors.New("unknown pool")
	}

	bond := Bond{
		Owner:           owner.String(),
		PoolID:          poolID,
		Amount:          amount,
		ActivationEpoch: epoch + ActivationEpochs,
		Nonce:           nonce,
	}

	store := k.store.OpenKVStore(cached)
	key := bondKey(bond.Owner, nonce)

	exists, err := store.Has(key)

	if err != nil {
		return Bond{}, err
	}

	if exists {
		return Bond{}, errors.New("duplicate bond")
	}

	raw, err := json.Marshal(bond)

	if err != nil {
		return Bond{}, err
	}

	if err := lockStake(
		cached, bank, owner, amount,
	); err != nil {
		return Bond{}, err
	}

	if err := store.Set(key, raw); err != nil {
		return Bond{}, err
	}

	if err := k.changeTotal(cached, "index/locked", amount); err != nil {
		return Bond{}, err
	}

	if err := k.enqueue(cached, QueueEntry{
		Kind:  ActivationQueue,
		Epoch: bond.ActivationEpoch,
		Owner: bond.Owner,
		Nonce: bond.Nonce,
	}); err != nil {
		return Bond{}, err
	}

	commit()

	return bond, nil
}
