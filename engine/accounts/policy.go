package accounts

import (
	"errors"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
)

const (
	PublicKeySize = 1952
	SignatureSize = 3309
)

func RegisterInterfaces(registry codectypes.InterfaceRegistry) {
	var pk *cryptotypes.PubKey

	registry.RegisterInterface(
		"cosmos.crypto.PubKey", pk,
	)

	registry.RegisterImplementations(
		pk, &mldsa65.PubKey{},
	)
}

func ValidatePublicKey(key cryptotypes.PubKey) error {
	pq, ok := key.(*mldsa65.PubKey)

	if !ok || pq == nil {
		return errors.New(
			"QuantumOak requires ML-DSA-65",
		)
	}

	if len(pq.Key) != PublicKeySize {
		return errors.New(
			"invalid ML-DSA-65 public key size",
		)
	}

	return nil
}

func Verify(
	key cryptotypes.PubKey,
	message, signature []byte,
) error {
	if err := ValidatePublicKey(key); err != nil {
		return err
	}

	if len(signature) != SignatureSize {
		return errors.New("invalid signature size")
	}

	if !key.VerifySignature(message, signature) {
		return errors.New("signature verification failed")
	}

	return nil
}
