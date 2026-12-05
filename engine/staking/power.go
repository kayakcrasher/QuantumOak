package staking

import (
	"context"
	"errors"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

const MaxConsensusPower int64 = (1 << 60) - 1

func VotingPower(weight PoolWeight) (int64, error) {
	if weight.Active.IsNil() || weight.Pledge.IsNil() {
		return 0, errors.New("missing stake weight")
	}

	if weight.Active.IsNegative() ||
		weight.Pledge.IsNegative() ||
		weight.Pledge.GT(weight.Active) {
		return 0, errors.New("invalid stake weight")
	}

	if !weight.Eligible() {
		return 0, nil
	}

	power := weight.Active.QuoRaw(monetary.AtomsPerQOAK)

	if !power.IsInt64() {
		return 0, errors.New("voting power overflow")
	}

	result := power.Int64()

	if result > MaxConsensusPower {
		return 0, errors.New("voting power exceeds limit")
	}

	return result, nil
}

func (k Keeper) ValidatorPower(
	ctx context.Context,
	poolID string,
) (int64, error) {
	_, registered, err := k.ValidatorKey(ctx, poolID)
	if err != nil {
		return 0, err
	}

	if !registered {
		return 0, nil
	}

	weight, err := k.IndexedPoolWeight(ctx, poolID)
	if err != nil {
		return 0, err
	}

	return VotingPower(weight)
}
