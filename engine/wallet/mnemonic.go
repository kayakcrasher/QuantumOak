package wallet

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	bip39 "github.com/cosmos/go-bip39"
)

const RecoveryWords = 24

const RecoveryDomain = "QuantumOak/ML-DSA-65/Recovery/v1"

func GenerateMnemonic() (string, error) {
	entropy, err := bip39.NewEntropy(256)
	if err != nil {
		return "", err
	}
	defer clear(entropy)

	return bip39.NewMnemonic(entropy)
}

func IdentityFromMnemonic(
	phrase string,
) (cryptotypes.PrivKey, PublicIdentity, error) {
	if len(phrase) > 512 {
		return nil, PublicIdentity{}, fmt.Errorf("invalid recovery phrase")
	}

	words := strings.Fields(phrase)
	if len(words) != RecoveryWords {
		return nil, PublicIdentity{}, fmt.Errorf("24 words required")
	}

	phrase = strings.Join(words, " ")

	if !bip39.IsMnemonicValid(phrase) {
		return nil, PublicIdentity{}, fmt.Errorf("invalid recovery phrase")
	}

	entropy, err := bip39.MnemonicToByteArray(phrase)
	if err != nil {
		return nil, PublicIdentity{}, err
	}
	defer clear(entropy)

	if len(entropy) != 33 {
		return nil, PublicIdentity{}, fmt.Errorf("invalid entropy size")
	}

	raw := entropy[:32]
	checksum := sha256.Sum256(raw)

	if entropy[32] != checksum[0] {
		return nil, PublicIdentity{}, fmt.Errorf("invalid checksum")
	}

	mac := hmac.New(sha256.New, raw)
	mac.Write([]byte(RecoveryDomain))
	seed := mac.Sum(nil)
	defer clear(seed)

	key, err := mldsa65.GenPrivKeyFromSeed(seed)
	if err != nil {
		return nil, PublicIdentity{}, err
	}

	identity, err := DescribeIdentity(key.PubKey())
	if err != nil {
		return nil, PublicIdentity{}, err
	}

	return &key, identity, nil
}
