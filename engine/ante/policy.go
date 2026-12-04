package ante

import (
	"errors"
	"fmt"

	"github.com/kayakcrasher/QuantumOak/engine/accounts"

	sdk "github.com/cosmos/cosmos-sdk/types"
	authante "github.com/cosmos/cosmos-sdk/x/auth/ante"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
)

const MaxSigners = 16

func ValidateTransaction(tx sdk.Tx) error {
	signed, ok := tx.(authsigning.SigVerifiableTx)

	if !ok {
		return errors.New("transaction is not signature-verifiable")
	}

	signers, err := signed.GetSigners()
	if err != nil {
		return err
	}

	signatures, err := signed.GetSignaturesV2()
	if err != nil {
		return err
	}

	if len(signers) == 0 || len(signers) > MaxSigners {
		return errors.New("invalid signer count")
	}

	if len(signatures) != len(signers) {
		return errors.New("signature count mismatch")
	}

	for i, signature := range signatures {
		if err := accounts.ValidatePublicKey(
			signature.PubKey,
		); err != nil {
			return fmt.Errorf("signer %d: %w", i, err)
		}
	}

	return nil
}

func Wrap(next sdk.AnteHandler) sdk.AnteHandler {
	return func(
		ctx sdk.Context,
		tx sdk.Tx,
		simulate bool,
	) (sdk.Context, error) {
		if next == nil {
			return ctx, errors.New("missing ante-handler")
		}

		if err := ValidateTransaction(tx); err != nil {
			return ctx, err
		}

		return next(ctx, tx, simulate)
	}
}

func NewHandler(
	options authante.HandlerOptions,
) (sdk.AnteHandler, error) {
	handler, err := authante.NewAnteHandler(options)

	if err != nil {
		return nil, err
	}

	return Wrap(handler), nil
}
