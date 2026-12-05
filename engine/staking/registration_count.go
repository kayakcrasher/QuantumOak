package staking

import (
	"context"
	"errors"

	sdkmath "cosmossdk.io/math"
)

const registrationCountKey = "index/validator/registered"

func (k Keeper) RegisteredValidatorCount(
	ctx context.Context,
) (uint64, error) {
	count, err := k.readTotal(ctx, registrationCountKey)
	if err != nil {
		return 0, err
	}

	if !count.IsUint64() ||
		count.Uint64() > MaxRegisteredValidators {
		return 0, errors.New("invalid validator count")
	}

	return count.Uint64(), nil
}

func (k Keeper) reserveValidatorSlot(
	ctx context.Context,
) error {
	count, err := k.RegisteredValidatorCount(ctx)
	if err != nil {
		return err
	}

	if count >= MaxRegisteredValidators {
		return errors.New("validator capacity reached")
	}

	return k.changeTotal(
		ctx, registrationCountKey, sdkmath.OneInt(),
	)
}
