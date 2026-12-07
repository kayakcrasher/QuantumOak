package pqkem

import (
	"crypto/mlkem"
)

const (
	Algorithm        = "ML-KEM-768"
	PublicKeySize    = 1184
	CiphertextSize   = 1088
	SharedSecretSize = 32
)

type EphemeralKey struct {
	key *mlkem.DecapsulationKey768
}

func Generate() (*EphemeralKey, error) {
	key, err := mlkem.GenerateKey768()
	if err != nil {
		return nil, err
	}

	return &EphemeralKey{key: key}, nil
}

func (k *EphemeralKey) PublicKey() []byte {
	return k.key.EncapsulationKey().Bytes()
}

func Encapsulate(publicKey []byte) (
	secret, ciphertext []byte, err error,
) {
	key, err := mlkem.NewEncapsulationKey768(publicKey)
	if err != nil {
		return nil, nil, err
	}

	secret, ciphertext = key.Encapsulate()
	return secret, ciphertext, nil
}

func (k *EphemeralKey) Decapsulate(
	ciphertext []byte,
) ([]byte, error) {
	return k.key.Decapsulate(ciphertext)
}
