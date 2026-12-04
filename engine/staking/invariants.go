package staking

import (
	"errors"
	"math"
)

func (b Bond) Validate() error {
	if b.Owner == "" || b.PoolID == "" {
		return errors.New("missing bond identity")
	}

	if err := ValidateDelegation(b.Amount); err != nil {
		return err
	}

	if b.ActivationEpoch < ActivationEpochs {
		return errors.New("invalid activation")
	}

	if b.DeactivationEpoch == 0 {
		if b.ReleaseEpoch != 0 || b.Released {
			return errors.New("invalid release state")
		}

		return nil
	}

	if b.DeactivationEpoch < b.ActivationEpoch ||
		b.DeactivationEpoch > math.MaxInt64-UnbondingEpochs {
		return errors.New("invalid deactivation")
	}

	if b.ReleaseEpoch != b.DeactivationEpoch+UnbondingEpochs {
		return errors.New("invalid maturity")
	}

	return nil
}
