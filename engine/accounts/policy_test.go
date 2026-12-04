package accounts

import (
	"testing"

	"github.com/kayakcrasher/QuantumOak/engine/pqcrypto"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
)

func TestPQAuthentication(t *testing.T) {
	pub, priv, err := pqcrypto.Generate()

	if err != nil {
		t.Fatal(err)
	}

	message := []byte("QuantumOak account authentication")

	sig, err := pqcrypto.Sign(priv, message)

	if err != nil {
		t.Fatal(err)
	}

	key := &mldsa65.PubKey{Key: pub}

	if err := Verify(key, message, sig); err != nil {
		t.Fatal(err)
	}

	if Verify(key, []byte("tampered"), sig) == nil {
		t.Fatal("accepted tampered message")
	}

	if Verify(key, message, sig[:100]) == nil {
		t.Fatal("accepted truncated signature")
	}

	sig[0] ^= 1

	if Verify(key, message, sig) == nil {
		t.Fatal("accepted corrupted signature")
	}
}

func TestRejectClassicalKeys(t *testing.T) {
	keys := []cryptotypes.PubKey{
		&ed25519.PubKey{Key: make([]byte, 32)},
		&secp256k1.PubKey{Key: make([]byte, 33)},
		nil,
		(*mldsa65.PubKey)(nil),
	}

	for _, key := range keys {
		if ValidatePublicKey(key) == nil {
			t.Fatalf("accepted forbidden key: %T", key)
		}
	}
}

func TestMalformedPQKey(t *testing.T) {
	for _, size := range []int{0, 32, 1951, 1953} {
		key := &mldsa65.PubKey{
			Key: make([]byte, size),
		}

		if ValidatePublicKey(key) == nil {
			t.Fatalf("accepted key size %d", size)
		}
	}
}

func TestWrongSigner(t *testing.T) {
	_, priv, err := pqcrypto.Generate()

	if err != nil {
		t.Fatal(err)
	}

	other, _, err := pqcrypto.Generate()

	if err != nil {
		t.Fatal(err)
	}

	message := []byte("QOAK wrong signer test")

	sig, err := pqcrypto.Sign(priv, message)

	if err != nil {
		t.Fatal(err)
	}

	key := &mldsa65.PubKey{Key: other}

	if Verify(key, message, sig) == nil {
		t.Fatal("accepted wrong signer")
	}
}

func TestPQCodec(t *testing.T) {
	registry := codectypes.NewInterfaceRegistry()

	RegisterInterfaces(registry)

	pub, _, err := pqcrypto.Generate()

	if err != nil {
		t.Fatal(err)
	}

	packed, err := codectypes.NewAnyWithValue(
		&mldsa65.PubKey{Key: pub},
	)

	if err != nil {
		t.Fatal(err)
	}

	wire := &codectypes.Any{
		TypeUrl: packed.TypeUrl,
		Value:   packed.Value,
	}

	var decoded cryptotypes.PubKey

	if err := registry.UnpackAny(
		wire, &decoded,
	); err != nil {
		t.Fatal(err)
	}

	if err := ValidatePublicKey(decoded); err != nil {
		t.Fatal(err)
	}
}

func TestCodecRejectsClassicalKey(t *testing.T) {
	registry := codectypes.NewInterfaceRegistry()

	RegisterInterfaces(registry)

	packed, err := codectypes.NewAnyWithValue(
		&ed25519.PubKey{Key: make([]byte, 32)},
	)

	if err != nil {
		t.Fatal(err)
	}

	wire := &codectypes.Any{
		TypeUrl: packed.TypeUrl,
		Value:   packed.Value,
	}

	var decoded cryptotypes.PubKey

	if registry.UnpackAny(wire, &decoded) == nil {
		t.Fatal("codec accepted classical key")
	}
}
