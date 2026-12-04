package staking

import (
	"errors"
	"math"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func (k Keeper) Unbond(
	ctx sdk.Context,
	owner sdk.AccAddress,
	nonce uint64,
	epoch int64,
) (Bond, error) {
	if epoch < 0 ||
		epoch > math.MaxInt64-1-UnbondingEpochs {
		return Bond{}, errors.New("invalid epoch")
	}

	bond, found, err := k.GetBond(
		ctx, owner.String(), nonce,
	)

	if err != nil {
		return Bond{}, err
	}

	if !found {
		return Bond{}, errors.New("unknown bond")
	}

	if bond.Released || bond.DeactivationEpoch != 0 {
		return Bond{}, errors.New("already unbonding")
	}

	if epoch < bond.ActivationEpoch-ActivationEpochs {
		return Bond{}, errors.New("invalid bond epoch")
	}

	bond.DeactivationEpoch = epoch + 1
	bond.ReleaseEpoch = bond.DeactivationEpoch +
		UnbondingEpochs

	if err := k.saveBond(ctx, bond); err != nil {
		return Bond{}, err
	}

	return bond, nil
}
