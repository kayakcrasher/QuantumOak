package staking

import (
	"errors"

	sdkmath "cosmossdk.io/math"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

const (
	MinDelegationAtoms int64 = monetary.AtomsPerQOAK
	MinPledgeAtoms     int64 = 100 * monetary.AtomsPerQOAK

	ActivationEpochs       int64 = 1
	CommissionNoticeEpochs int64 = 2
	UnbondingEpochs        int64 = 3

	MaxCommissionBPS int64 = 10000
)

type Category string

const (
	Foundation Category = "foundation"
	Business   Category = "business"
	Charity    Category = "charity"
	Community  Category = "community"
	Personal   Category = "personal"
)

func (c Category) Valid() bool {
	switch c {
	case Foundation, Business, Charity, Community, Personal:
		return true
	default:
		return false
	}
}

func ValidateCommission(bps int64) error {
	if bps < 0 || bps > MaxCommissionBPS {
		return errors.New("invalid pool commission")
	}

	return nil
}

func ValidateDelegation(amount sdkmath.Int) error {
	if amount.IsNil() {
		return errors.New("missing delegation amount")
	}

	if amount.LT(sdkmath.NewInt(MinDelegationAtoms)) {
		return errors.New("delegation below minimum")
	}

	return nil
}

func EligiblePledge(amount sdkmath.Int) bool {
	return !amount.IsNil() &&
		amount.GTE(sdkmath.NewInt(MinPledgeAtoms))
}
