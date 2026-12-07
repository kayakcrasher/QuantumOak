package pqcrypto_test

import (
	"bytes"
	"testing"

	"github.com/cometbft/cometbft/crypto/pqkem"
)

func TestMLKEM768(t *testing.T) {
	key, err := pqkem.Generate()
	if err != nil {
		t.Fatal(err)
	}

	public := key.PublicKey()

	secret, ciphertext, err := pqkem.Encapsulate(public)
	if err != nil {
		t.Fatal(err)
	}

	recovered, err := key.Decapsulate(ciphertext)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(secret, recovered) {
		t.Fatal("shared secret mismatch")
	}

	if len(public) != pqkem.PublicKeySize ||
		len(ciphertext) != pqkem.CiphertextSize ||
		len(secret) != pqkem.SharedSecretSize {
		t.Fatal("unexpected ML-KEM dimensions")
	}

	if _, err := key.Decapsulate(ciphertext[:10]); err == nil {
		t.Fatal("invalid ciphertext accepted")
	}
}
