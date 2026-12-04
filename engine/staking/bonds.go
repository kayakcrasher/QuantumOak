package staking

import (
	"context"
	"encoding/json"
	"errors"
)

func (k Keeper) GetBond(
	ctx context.Context,
	owner string,
	nonce uint64,
) (Bond, bool, error) {
	raw, err := k.store.OpenKVStore(ctx).Get(
		bondKey(owner, nonce),
	)

	if err != nil {
		return Bond{}, false, err
	}

	if raw == nil {
		return Bond{}, false, nil
	}

	var bond Bond

	if err := json.Unmarshal(raw, &bond); err != nil {
		return Bond{}, false, err
	}

	if bond.Owner != owner || bond.Nonce != nonce {
		return Bond{}, false, errors.New("bond identity mismatch")
	}

	if err := ValidateDelegation(bond.Amount); err != nil {
		return Bond{}, false, err
	}

	return bond, true, nil
}

func (k Keeper) saveBond(
	ctx context.Context,
	bond Bond,
) error {
	raw, err := json.Marshal(bond)

	if err != nil {
		return err
	}

	return k.store.OpenKVStore(ctx).Set(
		bondKey(bond.Owner, bond.Nonce), raw,
	)
}

func (b Bond) Active(epoch int64) bool {
	return !b.Released &&
		epoch >= b.ActivationEpoch &&
		(b.DeactivationEpoch == 0 ||
			epoch < b.DeactivationEpoch)
}
