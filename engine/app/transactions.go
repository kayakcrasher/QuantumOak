package app

import (
	"bytes"
	"fmt"
	stakingtypes "github.com/kayakcrasher/QuantumOak/engine/staking/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	signing "github.com/cosmos/cosmos-sdk/types/tx/signing"

	authante "github.com/cosmos/cosmos-sdk/x/auth/ante"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"

	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/kayakcrasher/QuantumOak/engine/accounts"
	pqante "github.com/kayakcrasher/QuantumOak/engine/ante"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
)

func (a *Application) validateTransfer(
	ctx sdk.Context,
	tx sdk.Tx,
) error {
	feeTx, ok := tx.(sdk.FeeTx)
	if !ok {
		return fmt.Errorf("fee-bearing transaction required")
	}

	if err := txpolicy.ValidateGas(feeTx.GetGas()); err != nil {
		return err
	}

	if err := txpolicy.ValidateFee(feeTx.GetFee()); err != nil {
		return err
	}

	if len(feeTx.FeeGranter()) != 0 {
		return fmt.Errorf("fee grants are disabled")
	}

	if unordered, ok := tx.(sdk.TxWithUnordered); ok &&
		unordered.GetUnordered() {
		return fmt.Errorf("unordered transactions disabled")
	}

	ctx.GasMeter().ConsumeGas(
		txpolicy.AdmissionBaseGas,
		"QOAK admission",
	)

	if err := pqante.ValidateTransaction(tx); err != nil {
		return err
	}

	msgs := tx.GetMsgs()

	if len(msgs) == 0 || len(msgs) > txpolicy.MaxMessages {
		return fmt.Errorf("invalid message count")
	}

	ctx.GasMeter().ConsumeGas(
		uint64(len(msgs))*txpolicy.AdmissionMessageGas,
		"QOAK message admission",
	)

	for _, msg := range msgs {
		send, ok := msg.(*banktypes.MsgSend)

		if !ok {
			if err := validateStakingMessage(msg); err != nil {
				return err
			}
			continue
		}

		if send == nil {
			return fmt.Errorf("invalid transfer")
		}

		if !send.Amount.IsValid() ||
			!send.Amount.IsAllPositive() ||
			len(send.Amount) != 1 ||
			send.Amount[0].Denom != monetary.BaseDenom {
			return fmt.Errorf("invalid QOAK transfer amount")
		}

	}

	signed := tx.(authsigning.SigVerifiableTx)

	signers, err := signed.GetSigners()
	if err != nil {
		return err
	}

	signatures, err := signed.GetSignaturesV2()
	if err != nil {
		return err
	}

	if len(signers) > txpolicy.MaxSigners {
		return fmt.Errorf("too many signers")
	}

	ctx.GasMeter().ConsumeGas(
		uint64(len(signers))*txpolicy.AdmissionSignerGas,
		"QOAK signer admission",
	)

	for i, sig := range signatures {
		data, ok := sig.Data.(*signing.SingleSignatureData)

		if !ok || data == nil {
			return fmt.Errorf("single PQ signature required")
		}

		if data.SignMode != signing.SignMode_SIGN_MODE_DIRECT {
			return fmt.Errorf("direct signing required")
		}

		if len(data.Signature) != accounts.SignatureSize {
			return fmt.Errorf("invalid PQ signature size")
		}

		if !bytes.Equal(signers[i], sig.PubKey.Address()) {
			return fmt.Errorf("signer address mismatch")
		}

		account := a.AccountKeeper.GetAccount(
			ctx,
			sdk.AccAddress(signers[i]),
		)

		if account == nil {
			return fmt.Errorf("signer account not found")
		}

		stored := account.GetPubKey()

		if stored != nil {
			if err := accounts.ValidatePublicKey(stored); err != nil {
				return err
			}

			if !stored.Equals(sig.PubKey) {
				return fmt.Errorf("stored signer key mismatch")
			}
		}
	}

	return nil
}

type transferAdmission struct {
	application *Application
}

func (d transferAdmission) AnteHandle(
	ctx sdk.Context,
	tx sdk.Tx,
	simulate bool,
	next sdk.AnteHandler,
) (sdk.Context, error) {
	if err := d.application.validateTransfer(ctx, tx); err != nil {
		return ctx, err
	}

	return next(ctx, tx, simulate)
}

func (a *Application) configureTransactions() error {
	ak := a.AccountKeeper

	handler := sdk.ChainAnteDecorators(
		authante.NewSetUpContextDecorator(),
		authante.NewExtensionOptionsDecorator(nil),
		authante.NewValidateBasicDecorator(),
		authante.NewTxTimeoutHeightDecorator(),
		authante.NewValidateMemoDecorator(ak),
		authante.NewConsumeGasForTxSizeDecorator(ak),

		transferAdmission{application: a},

		authante.NewDeductFeeDecorator(
			ak,
			a.BankKeeper,
			nil,
			nil,
		),

		authante.NewSetPubKeyDecorator(ak),
		authante.NewValidateSigCountDecorator(ak),

		authante.NewSigGasConsumeDecorator(
			ak,
			authante.DefaultSigVerificationGasConsumer,
		),

		authante.NewSigVerificationDecorator(
			ak,
			a.TxConfig.SignModeHandler(),
		),

		authante.NewIncrementSequenceDecorator(ak),
	)

	banktypes.RegisterMsgServer(
		a.MsgServiceRouter(),
		bankkeeper.NewMsgServerImpl(a.BankKeeper),
	)

	stakingtypes.RegisterMsgServer(
		a.MsgServiceRouter(),
		&stakingMessages{app: a},
	)

	a.SetAnteHandler(handler)

	return nil
}
