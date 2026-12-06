package app

import (
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/accounts"
	types "github.com/kayakcrasher/QuantumOak/engine/staking/types"
)

func validateStakingMessage(msg sdk.Msg) error {
	var signer string

	switch m := msg.(type) {
	case *types.MsgValidatorReady:
		signer = m.Operator

	case *types.MsgRegisterPool:
		signer = m.Operator

	case *types.MsgRegisterValidator:
		signer = m.Operator

		if len(m.ConsensusPublicKey) != accounts.PublicKeySize ||
			len(m.ProofOfPossession) != accounts.SignatureSize {
			return fmt.Errorf("invalid validator credentials")
		}

	case *types.MsgDelegate:
		signer = m.Owner

		if len(m.AmountAtoms) == 0 ||
			len(m.AmountAtoms) > 78 {
			return fmt.Errorf("invalid delegation amount")
		}

	case *types.MsgUnbond:
		signer = m.Owner

	case *types.MsgRelease:
		signer = m.Owner

	default:
		return fmt.Errorf("unsupported transaction message")
	}

	address, err := sdk.AccAddressFromBech32(signer)
	if err != nil {
		return err
	}

	if address.String() != signer {
		return fmt.Errorf("noncanonical signer address")
	}

	return nil
}
