package staking

import (
	"context"
	"errors"
	"strings"
)

const MaxRegisteredValidators = 4096

func (k Keeper) ValidatorCandidates(
	ctx context.Context,
) ([]ValidatorCandidate, error) {
	processing, err := k.ProcessingEpoch(ctx)
	if err != nil {
		return nil, err
	}

	if processing != 0 {
		return nil, errors.New("epoch transition incomplete")
	}

	store := k.store.OpenKVStore(ctx)
	prefix := "validator/pool/"

	it, err := store.Iterator(
		[]byte(prefix),
		[]byte("validator/pool0"),
	)
	if err != nil {
		return nil, err
	}
	defer it.Close()

	candidates := make([]ValidatorCandidate, 0)

	for ; it.Valid(); it.Next() {
		if err := it.Error(); err != nil {
			return nil, err
		}

		if len(candidates) >= MaxRegisteredValidators {
			return nil, errors.New("validator registry exceeds limit")
		}

		poolID := strings.TrimPrefix(
			string(it.Key()), prefix,
		)

		if poolID == "" {
			return nil, errors.New("invalid validator pool")
		}

		power, err := k.ValidatorPower(ctx, poolID)
		if err != nil {
			return nil, err
		}

		ready, err := k.ValidatorReady(ctx, poolID)
		if err != nil {
			return nil, err
		}

		if !ready {
			power = 0
		}

		candidates = append(
			candidates,
			ValidatorCandidate{
				PoolID: poolID,
				Power:  power,
			},
		)
	}

	return candidates, nil
}

func (k Keeper) ActiveValidators(
	ctx context.Context,
) ([]ValidatorCandidate, error) {
	candidates, err := k.ValidatorCandidates(ctx)
	if err != nil {
		return nil, err
	}

	return SelectValidators(candidates)
}
