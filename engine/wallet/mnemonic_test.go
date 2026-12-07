package wallet

import (
	"strings"
	"testing"
)

func TestMnemonicIdentity(t *testing.T) {
	phrase, err := GenerateMnemonic()
	if err != nil {
		t.Fatal(err)
	}

	if len(strings.Fields(phrase)) != 24 {
		t.Fatal("incorrect word count")
	}

	key, original, err := IdentityFromMnemonic(phrase)
	if err != nil {
		t.Fatal(err)
	}

	recovered, identity, err := IdentityFromMnemonic(phrase)
	if err != nil || original != identity {
		t.Fatal("deterministic identity failed")
	}

	message := []byte("QuantumOak identity verification")

	sig, err := key.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if !recovered.PubKey().VerifySignature(message, sig) {
		t.Fatal("signature verification failed")
	}

	if _, _, err := IdentityFromMnemonic("invalid phrase"); err == nil {
		t.Fatal("invalid phrase accepted")
	}

	other, err := GenerateMnemonic()
	if err != nil {
		t.Fatal(err)
	}

	_, distinct, err := IdentityFromMnemonic(other)
	if err != nil || distinct.Address == original.Address {
		t.Fatal("distinct identity failed")
	}
}

func TestMnemonicChecksum(t *testing.T) {
	phrase := strings.TrimSpace(strings.Repeat("abandon ", 24))

	if _, _, err := IdentityFromMnemonic(phrase); err == nil {
		t.Fatal("invalid checksum accepted")
	}
}
