package wallet

import (
	"fmt"

	"github.com/cosmos/gogoproto/proto"

	"github.com/cosmos/cosmos-sdk/client"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	txtypes "github.com/cosmos/cosmos-sdk/types/tx"
	signing "github.com/cosmos/cosmos-sdk/types/tx/signing"

	"github.com/kayakcrasher/QuantumOak/engine/accounts"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
)

func Sign(
	config client.TxConfig,
	builder client.TxBuilder,
	key cryptotypes.PrivKey,
	chainID string,
	accountNumber uint64,
	sequence uint64,
) ([]byte, error) {
	if key == nil || chainID == "" {
		return nil, fmt.Errorf("missing signing identity")
	}

	pub := key.PubKey()

	if err := accounts.ValidatePublicKey(pub); err != nil {
		return nil, err
	}

	signature := signing.SignatureV2{
		PubKey:   pub,
		Sequence: sequence,
		Data: &signing.SingleSignatureData{
			SignMode: signing.SignMode_SIGN_MODE_DIRECT,
		},
	}

	if err := builder.SetSignatures(signature); err != nil {
		return nil, err
	}

	encoded, err := config.TxEncoder()(builder.GetTx())
	if err != nil {
		return nil, err
	}

	var raw txtypes.TxRaw

	if err := proto.Unmarshal(encoded, &raw); err != nil {
		return nil, err
	}

	document := &txtypes.SignDoc{
		BodyBytes:     raw.BodyBytes,
		AuthInfoBytes: raw.AuthInfoBytes,
		ChainId:       chainID,
		AccountNumber: accountNumber,
	}

	message, err := proto.Marshal(document)
	if err != nil {
		return nil, err
	}

	signed, err := key.Sign(message)
	if err != nil {
		return nil, err
	}

	if err := accounts.Verify(pub, message, signed); err != nil {
		return nil, err
	}

	signature.Data = &signing.SingleSignatureData{
		SignMode:  signing.SignMode_SIGN_MODE_DIRECT,
		Signature: signed,
	}

	if err := builder.SetSignatures(signature); err != nil {
		return nil, err
	}

	encoded, err = config.TxEncoder()(builder.GetTx())
	if err != nil {
		return nil, err
	}

	if err := txpolicy.ValidateSize(len(encoded)); err != nil {
		return nil, err
	}

	return encoded, nil
}

func Transfer(
	config client.TxConfig,
	key cryptotypes.PrivKey,
	recipient sdk.AccAddress,
	amount sdk.Coins,
	fee sdk.Coins,
	gas uint64,
	chainID string,
	accountNumber uint64,
	sequence uint64,
) ([]byte, error) {
	return buildTransfer(
		config, key, recipient, amount, fee,
		gas, chainID, accountNumber, sequence,
	)
}
