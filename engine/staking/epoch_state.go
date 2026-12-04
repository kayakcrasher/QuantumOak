package staking

import (
	"context"
	"errors"
)

func (k Keeper) CompletedEpoch(
	ctx context.Context,
) (int64, error) {
	value, err := k.readTotal(
		ctx, "index/epoch/completed",
	)

	if err != nil {
		return 0, err
	}

	if !value.IsInt64() {
		return 0, errors.New("invalid completed epoch")
	}

	return value.Int64(), nil
}

func (k Keeper) ProcessingEpoch(
	ctx context.Context,
) (int64, error) {
	value, err := k.readTotal(
		ctx, "index/epoch/processing",
	)

	if err != nil {
		return 0, err
	}

	if !value.IsInt64() {
		return 0, errors.New("invalid processing epoch")
	}

	return value.Int64(), nil
}
