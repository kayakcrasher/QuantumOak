package wallet

import (
	"fmt"

	"github.com/cometbft/cometbft/crypto"
	"github.com/cometbft/cometbft/crypto/mldsa65"

	sdkpq "github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

type ValidatorProof struct {
	PublicKey []byte
	Signature []byte
}

func CreateValidatorProof(
	key crypto.PrivKey,
	chainID, poolID string,
) (ValidatorProof, error) {
	var result ValidatorProof

	if key == nil || chainID == "" {
		return result, fmt.Errorf("missing consensus identity")
	}

	address, err := sdk.AccAddressFromBech32(poolID)
	if err != nil {
		return result, err
	}

	if address.String() != poolID {
		return result, fmt.Errorf("noncanonical pool identity")
	}

	pub, ok := key.PubKey().(mldsa65.PubKey)
	if !ok {
		return result, fmt.Errorf("ML-DSA-65 consensus key required")
	}

	raw := pub.Bytes()

	message := staking.PossessionMessage(
		chainID, poolID, raw,
	)

	signature, err := key.Sign(message)
	if err != nil {
		return result, err
	}

	if err := staking.VerifyPossession(
		chainID,
		poolID,
		&sdkpq.PubKey{Key: raw},
		signature,
	); err != nil {
		return result, err
	}

	return ValidatorProof{
		PublicKey: raw,
		Signature: signature,
	}, nil
}
