package pqcrypto_test

import (
	"testing"

	"github.com/kayakcrasher/QuantumOak/engine/pqcrypto"
)

func TestAdversarialSignatureInputs(t *testing.T) {
	pub, priv, err := pqcrypto.Generate()
	if err != nil {
		t.Fatal(err)
	}

	msg := []byte("QOAK:SECURITY:TEST")

	sig, err := pqcrypto.Sign(priv, msg)
	if err != nil {
		t.Fatal(err)
	}

	if !pqcrypto.Verify(pub, msg, sig) {
		t.Fatal("valid signature rejected")
	}

	tampered := append([]byte(nil), sig...)
	tampered[len(tampered)/2] ^= 0x01

	cases := []struct {
		name string
		pub  []byte
		msg  []byte
		sig  []byte
	}{
		{"nil key", nil, msg, sig},
		{"short key", pub[:10], msg, sig},
		{"long key", append(append([]byte(nil), pub...), 0), msg, sig},
		{"nil signature", pub, msg, nil},
		{"short signature", pub, msg, sig[:10]},
		{"long signature", pub, msg, append(append([]byte(nil), sig...), 0)},
		{"tampered signature", pub, msg, tampered},
		{"different message", pub, []byte("FORGED"), sig},
		{"empty message", pub, nil, sig},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if pqcrypto.Verify(tc.pub, tc.msg, tc.sig) {
				t.Fatal("invalid signature accepted")
			}
		})
	}
}

func TestAdversarialPrivateKeyInputs(t *testing.T) {
	_, priv, err := pqcrypto.Generate()
	if err != nil {
		t.Fatal(err)
	}

	keys := [][]byte{
		nil,
		priv[:10],
		append(append([]byte(nil), priv...), 0),
	}

	for i, key := range keys {
		if _, err := pqcrypto.Sign(
			key, []byte("QOAK"),
		); err == nil {
			t.Fatalf("invalid private key %d accepted", i)
		}
	}
}
