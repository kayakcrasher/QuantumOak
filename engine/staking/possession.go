package staking

import (
	"encoding/json"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	"github.com/kayakcrasher/QuantumOak/engine/accounts"
)

func PossessionMessage(
	chainID, poolID string,
	publicKey []byte,
) []byte {
	payload := struct {
		Domain    string
		ChainID   string
		PoolID    string
		PublicKey []byte
	}{
		Domain:    "QuantumOak/ValidatorRegistration/v1",
		ChainID:   chainID,
		PoolID:    poolID,
		PublicKey: publicKey,
	}

	raw, _ := json.Marshal(payload)
	return raw
}

func VerifyPossession(
	chainID, poolID string,
	key *mldsa65.PubKey,
	proof []byte,
) error {
	if err := accounts.ValidatePublicKey(key); err != nil {
		return err
	}

	return accounts.Verify(
		key,
		PossessionMessage(chainID, poolID, key.Key),
		proof,
	)
}
