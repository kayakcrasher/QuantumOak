package principal

import (
	"errors"

	sdkmath "cosmossdk.io/math"
)

type Balance struct {
	Total     sdkmath.Int
	Principal sdkmath.Int
}

func (b Balance) Validate() error {
	if b.Total.IsNil() || b.Principal.IsNil() {
		return errors.New("missing balance")
	}

	if b.Total.IsNegative() || b.Principal.IsNegative() {
		return errors.New("negative balance")
	}

	if b.Principal.GT(b.Total) {
		return errors.New("principal exceeds balance")
	}

	return nil
}

func (b Balance) Rewards() (sdkmath.Int, error) {
	if err := b.Validate(); err != nil {
		return sdkmath.ZeroInt(), err
	}

	return b.Total.Sub(b.Principal), nil
}

func (b Balance) Debit(
	amount sdkmath.Int,
) (Balance, Balance, error) {
	if err := b.Validate(); err != nil {
		return Balance{}, Balance{}, err
	}

	if amount.IsNil() || amount.IsNegative() {
		return Balance{}, Balance{}, errors.New(
			"invalid debit",
		)
	}

	if amount.GT(b.Total) {
		return Balance{}, Balance{}, errors.New(
			"insufficient balance",
		)
	}

	p := amount

	if p.GT(b.Principal) {
		p = b.Principal
	}

	remaining := Balance{
		Total:     b.Total.Sub(amount),
		Principal: b.Principal.Sub(p),
	}

	moved := Balance{
		Total:     amount,
		Principal: p,
	}

	return remaining, moved, nil
}

func (b Balance) Credit(
	incoming Balance,
) (Balance, error) {
	if err := b.Validate(); err != nil {
		return Balance{}, err
	}

	if err := incoming.Validate(); err != nil {
		return Balance{}, err
	}

	total, err := b.Total.SafeAdd(incoming.Total)
	if err != nil {
		return Balance{}, err
	}

	p, err := b.Principal.SafeAdd(incoming.Principal)
	if err != nil {
		return Balance{}, err
	}

	return Balance{
		Total:     total,
		Principal: p,
	}, nil
}

func (b Balance) CreditReward(
	amount sdkmath.Int,
) (Balance, error) {
	return b.Credit(Balance{
		Total:     amount,
		Principal: sdkmath.ZeroInt(),
	})
}
