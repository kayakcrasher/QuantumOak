package pqcrypto

import (
	"crypto/rand"
	"errors"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

const (
	PublicKeySize  = mldsa65.PublicKeySize
	PrivateKeySize = mldsa65.PrivateKeySize
	SignatureSize  = mldsa65.SignatureSize
)

func Generate() ([]byte, []byte, error) {
	pub, priv, err := mldsa65.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}

	return pub.Bytes(), priv.Bytes(), nil
}

func Sign(privateKey, message []byte) ([]byte, error) {
	if len(privateKey) != PrivateKeySize {
		return nil, errors.New("invalid private key size")
	}

	var key mldsa65.PrivateKey

	if err := key.UnmarshalBinary(privateKey); err != nil {
		return nil, err
	}

	signature := make([]byte, SignatureSize)

	err := mldsa65.SignTo(
		&key,
		message,
		nil,
		true,
		signature,
	)

	if err != nil {
		return nil, err
	}

	return signature, nil
}

func Verify(publicKey, message, signature []byte) bool {
	if len(publicKey) != PublicKeySize {
		return false
	}

	if len(signature) != SignatureSize {
		return false
	}

	var key mldsa65.PublicKey

	if err := key.UnmarshalBinary(publicKey); err != nil {
		return false
	}

	return mldsa65.Verify(
		&key,
		message,
		nil,
		signature,
	)
}
