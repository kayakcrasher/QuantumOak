package upstream

import (
	"testing"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	"github.com/kayakcrasher/QuantumOak/engine/pqcrypto"
)

func TestQuantumOakToCosmos(t *testing.T) {
	pub, priv, err := pqcrypto.Generate()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("QOAK:INTEROPERABILITY:1")

	signature, err := pqcrypto.Sign(priv, message)
	if err != nil {
		t.Fatal(err)
	}

	upstream := mldsa65.PubKey{Key: pub}

	if !upstream.VerifySignature(message, signature) {
		t.Fatal("upstream rejected QuantumOak signature")
	}
}

func TestCosmosToQuantumOak(t *testing.T) {
	pub, priv, err := pqcrypto.Generate()
	if err != nil {
		t.Fatal(err)
	}

	upstream := mldsa65.PrivKey{Key: priv}

	message := []byte("QOAK:INTEROPERABILITY:2")

	signature, err := upstream.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if !pqcrypto.Verify(pub, message, signature) {
		t.Fatal("QuantumOak rejected upstream signature")
	}
}

func TestUpstreamRejectsForgery(t *testing.T) {
	pub, priv, err := pqcrypto.Generate()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("QOAK:VALID")

	signature, err := pqcrypto.Sign(priv, message)
	if err != nil {
		t.Fatal(err)
	}

	upstream := mldsa65.PubKey{Key: pub}

	if upstream.VerifySignature(
		[]byte("QOAK:FORGED"), signature,
	) {
		t.Fatal("forged message accepted")
	}
}

func TestUpstreamRejectsWrongSigner(t *testing.T) {
	_, priv, err := pqcrypto.Generate()
	if err != nil {
		t.Fatal(err)
	}

	other, _, err := pqcrypto.Generate()
	if err != nil {
		t.Fatal(err)
	}

	message := []byte("QOAK:IDENTITY")

	signature, err := pqcrypto.Sign(priv, message)
	if err != nil {
		t.Fatal(err)
	}

	upstream := mldsa65.PubKey{Key: other}

	if upstream.VerifySignature(message, signature) {
		t.Fatal("wrong signer accepted")
	}
}
