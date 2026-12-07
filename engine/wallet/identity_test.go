package wallet

import (
	"strings"
	"testing"
)

func TestGenerateIdentity(t *testing.T) {
	key, identity, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}

	if key == nil ||
		!strings.HasPrefix(identity.Address, "qoak1") ||
		identity.Algorithm != "ML-DSA-65" {
		t.Fatal("invalid wallet identity")
	}

	if len(identity.PublicKey) != 1952*2 {
		t.Fatal("invalid public key length")
	}

	_, other, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}

	if identity.Address == other.Address {
		t.Fatal("duplicate wallet identity")
	}
}
