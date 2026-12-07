package wallet

import (
	"encoding/json"
	"testing"
)

func TestVaultRecovery(t *testing.T) {
	key, identity, err := GenerateIdentity()
	if err != nil {
		t.Fatal(err)
	}

	password := []byte("test-only-vault-password")

	sealed, err := SealIdentity(key, password)
	if err != nil {
		t.Fatal(err)
	}

	recovered, restored, err := OpenIdentity(
		sealed, password,
	)
	if err != nil {
		t.Fatal(err)
	}

	if restored != identity {
		t.Fatal("wallet identity changed")
	}

	message := []byte("QuantumOak recovery verification")

	signature, err := recovered.Sign(message)
	if err != nil {
		t.Fatal(err)
	}

	if !key.PubKey().VerifySignature(message, signature) {
		t.Fatal("recovered key cannot sign")
	}

	if _, _, err := OpenIdentity(
		sealed, []byte("incorrect-password"),
	); err == nil {
		t.Fatal("incorrect password accepted")
	}

	var v Vault
	if err := json.Unmarshal(sealed, &v); err != nil {
		t.Fatal(err)
	}

	v.Ciphertext[0] ^= 1

	modified, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := OpenIdentity(
		modified, password,
	); err == nil {
		t.Fatal("modified vault accepted")
	}
}
