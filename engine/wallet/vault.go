package wallet

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	"github.com/cosmos/gogoproto/proto"
	"golang.org/x/crypto/argon2"
)

const VaultVersion = 1
const MaxVaultBytes = 32768

type Vault struct {
	Version    int    `json:"version"`
	Salt       []byte `json:"salt"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}

func vaultCipher(password, salt []byte) (cipher.AEAD, error) {
	derived := argon2.IDKey(
		password, salt, 3, 64*1024, 2, 32,
	)
	defer clear(derived)

	block, err := aes.NewCipher(derived)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}

func SealIdentity(
	key cryptotypes.PrivKey,
	password []byte,
) ([]byte, error) {
	if len(password) < 12 || len(password) > 1024 {
		return nil, fmt.Errorf("password must be 12-1024 bytes")
	}

	private, ok := key.(*mldsa65.PrivKey)
	if !ok || private == nil {
		return nil, fmt.Errorf("unsupported wallet key")
	}

	raw, err := proto.Marshal(private)
	if err != nil {
		return nil, err
	}
	defer clear(raw)

	v := Vault{
		Version: VaultVersion,
		Salt:    make([]byte, 32),
		Nonce:   make([]byte, 12),
	}

	if _, err := rand.Read(v.Salt); err != nil {
		return nil, err
	}

	if _, err := rand.Read(v.Nonce); err != nil {
		return nil, err
	}

	aead, err := vaultCipher(password, v.Salt)
	if err != nil {
		return nil, err
	}

	v.Ciphertext = aead.Seal(
		nil, v.Nonce, raw,
		[]byte("QuantumOak/Vault/v1"),
	)

	return json.Marshal(v)
}

func OpenIdentity(
	data, password []byte,
) (cryptotypes.PrivKey, PublicIdentity, error) {
	invalid := PublicIdentity{}

	if len(data) > MaxVaultBytes ||
		len(password) < 12 ||
		len(password) > 1024 {
		return nil, invalid, fmt.Errorf("invalid vault input")
	}

	var v Vault

	if err := json.Unmarshal(data, &v); err != nil {
		return nil, invalid, err
	}

	if v.Version != VaultVersion ||
		len(v.Salt) != 32 ||
		len(v.Nonce) != 12 ||
		len(v.Ciphertext) < 16 {
		return nil, invalid, fmt.Errorf("invalid vault format")
	}

	aead, err := vaultCipher(password, v.Salt)
	if err != nil {
		return nil, invalid, err
	}

	raw, err := aead.Open(
		nil, v.Nonce, v.Ciphertext,
		[]byte("QuantumOak/Vault/v1"),
	)
	if err != nil {
		return nil, invalid, fmt.Errorf("vault authentication failed")
	}
	defer clear(raw)

	var key mldsa65.PrivKey

	if err := proto.Unmarshal(raw, &key); err != nil {
		return nil, invalid, err
	}

	identity, err := DescribeIdentity(key.PubKey())
	if err != nil {
		return nil, invalid, err
	}

	return &key, identity, nil
}
