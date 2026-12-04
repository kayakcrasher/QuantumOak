package txpolicy

import (
	"fmt"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

const (
	MaxTxBytes  = 64 * 1024
	MaxMessages = 16
	MaxSigners  = 8

	MinGas uint64 = 50_000
	MaxGas uint64 = 2_000_000

	MinFeeAtoms int64 = 10_000

	AdmissionBaseGas    uint64 = 1000
	AdmissionMessageGas uint64 = 500
	AdmissionSignerGas  uint64 = 2000
)

func ValidateSize(size int) error {
	if size <= 0 || size > MaxTxBytes {
		return fmt.Errorf("invalid transaction size")
	}

	return nil
}

func ValidateGas(gas uint64) error {
	if gas < MinGas || gas > MaxGas {
		return fmt.Errorf("transaction gas outside limits")
	}

	return nil
}

func ValidateFee(fee sdk.Coins) error {
	if len(fee) != 1 || !fee.IsValid() {
		return fmt.Errorf("exactly one valid fee coin required")
	}

	if fee[0].Denom != monetary.BaseDenom {
		return fmt.Errorf("fees must use aqoak")
	}

	if fee[0].Amount.LT(
		sdkmath.NewInt(MinFeeAtoms),
	) {
		return fmt.Errorf("fee below protocol minimum")
	}

	if fee[0].Amount.GT(monetary.MaxSupply()) {
		return fmt.Errorf("fee exceeds supply limit")
	}

	return nil
}
