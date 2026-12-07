package wallet

import (
	"encoding/hex"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/accounts"
	"github.com/kayakcrasher/QuantumOak/engine/network"
)

type PublicIdentity struct {
	Address   string `json:"address"`
	PublicKey string `json:"public_key"`
	Algorithm string `json:"algorithm"`
	ChainID   string `json:"chain_id"`
}

func DescribeIdentity(
	key cryptotypes.PubKey,
) (PublicIdentity, error) {
	network.ConfigureSDK()

	if err := accounts.ValidatePublicKey(key); err != nil {
		return PublicIdentity{}, err
	}

	return PublicIdentity{
		Address:   sdk.AccAddress(key.Address()).String(),
		PublicKey: hex.EncodeToString(key.Bytes()),
		Algorithm: "ML-DSA-65",
		ChainID:   network.ChainID,
	}, nil
}

func GenerateIdentity() (
	cryptotypes.PrivKey,
	PublicIdentity,
	error,
) {
	key, err := mldsa65.GenPrivKey()
	if err != nil {
		return nil, PublicIdentity{}, err
	}

	identity, err := DescribeIdentity(key.PubKey())
	if err != nil {
		return nil, PublicIdentity{}, err
	}

	return &key, identity, nil
}
