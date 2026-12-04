package wallet

import (
	"fmt"

	"github.com/cosmos/cosmos-sdk/client"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
)

func buildTransfer(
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
	if key == nil || len(recipient) == 0 {
		return nil, fmt.Errorf("missing transfer identity")
	}

	if len(amount) != 1 ||
		!amount.IsValid() ||
		!amount.IsAllPositive() ||
		amount[0].Denom != monetary.BaseDenom {
		return nil, fmt.Errorf("invalid transfer amount")
	}

	if err := txpolicy.ValidateFee(fee); err != nil {
		return nil, err
	}

	if err := txpolicy.ValidateGas(gas); err != nil {
		return nil, err
	}

	sender := sdk.AccAddress(key.PubKey().Address())

	builder := config.NewTxBuilder()

	if err := builder.SetMsgs(
		banktypes.NewMsgSend(sender, recipient, amount),
	); err != nil {
		return nil, err
	}

	builder.SetFeeAmount(fee)
	builder.SetGasLimit(gas)

	return Sign(
		config, builder, key,
		chainID, accountNumber, sequence,
	)
}
