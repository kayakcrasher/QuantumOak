package staking

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
)

type StakeEntitlement struct {
	Epoch  int64
	Owner  string
	PoolID string
	Nonce  uint64
	Amount sdkmath.Int
}

func (b Bond) EarnedStake(
	epoch int64,
) (sdkmath.Int, error) {
	if epoch < 0 {
		return sdkmath.ZeroInt(), fmt.Errorf(
			"invalid earning epoch",
		)
	}

	if err := b.Validate(); err != nil {
		return sdkmath.ZeroInt(), err
	}

	if epoch < b.ActivationEpoch {
		return sdkmath.ZeroInt(), nil
	}

	if b.DeactivationEpoch != 0 &&
		epoch >= b.DeactivationEpoch {
		return sdkmath.ZeroInt(), nil
	}

	return b.Amount, nil
}

func (k Keeper) HistoricalEntitlement(
	ctx context.Context,
	owner string,
	nonce uint64,
	epoch int64,
) (StakeEntitlement, error) {
	result := StakeEntitlement{
		Epoch:  epoch,
		Owner:  owner,
		Nonce:  nonce,
		Amount: sdkmath.ZeroInt(),
	}

	if err := k.RequireSettlementReady(
		ctx, epoch,
	); err != nil {
		return result, err
	}

	bond, found, err := k.GetBond(
		ctx, owner, nonce,
	)

	if err != nil {
		return result, err
	}

	if !found {
		return result, fmt.Errorf("unknown bond")
	}

	if bond.Owner != owner || bond.Nonce != nonce {
		return result, fmt.Errorf("bond identity mismatch")
	}

	amount, err := bond.EarnedStake(epoch)
	if err != nil {
		return result, err
	}

	result.PoolID = bond.PoolID
	result.Amount = amount

	return result, nil
}
