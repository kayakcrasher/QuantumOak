package wallet

import (
	"fmt"

	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/client"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/accounts"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
	types "github.com/kayakcrasher/QuantumOak/engine/staking/types"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
)

type StakeWallet struct {
	Config        client.TxConfig
	Key           cryptotypes.PrivKey
	ChainID       string
	AccountNumber uint64
	Sequence      uint64
	Fee           sdk.Coins
	Gas           uint64
}

func (w StakeWallet) owner() string {
	return sdk.AccAddress(w.Key.PubKey().Address()).String()
}

func (w StakeWallet) validate() error {
	if w.Key == nil || w.Config == nil || w.ChainID == "" {
		return fmt.Errorf("missing wallet configuration")
	}

	return accounts.ValidatePublicKey(w.Key.PubKey())
}

func (w StakeWallet) sign(msg sdk.Msg) ([]byte, error) {
	if err := txpolicy.ValidateFee(w.Fee); err != nil {
		return nil, err
	}

	if err := txpolicy.ValidateGas(w.Gas); err != nil {
		return nil, err
	}

	builder := w.Config.NewTxBuilder()

	if err := builder.SetMsgs(msg); err != nil {
		return nil, err
	}

	builder.SetFeeAmount(w.Fee)
	builder.SetGasLimit(w.Gas)

	return Sign(
		w.Config, builder, w.Key,
		w.ChainID, w.AccountNumber, w.Sequence,
	)
}

func (w StakeWallet) RegisterPool(
	name string,
	category staking.Category,
	commission uint32,
) ([]byte, error) {
	if err := w.validate(); err != nil {
		return nil, err
	}

	if _, err := staking.NewPool(
		w.Key.PubKey(), name,
		category, int64(commission),
	); err != nil {
		return nil, err
	}

	return w.sign(&types.MsgRegisterPool{
		Operator:      w.owner(),
		Name:          name,
		Category:      string(category),
		CommissionBps: commission,
	})
}

func (w StakeWallet) RegisterValidator(
	poolID string,
	publicKey, proof []byte,
) ([]byte, error) {
	if err := w.validate(); err != nil {
		return nil, err
	}

	if poolID != w.owner() {
		return nil, fmt.Errorf("pool operator required")
	}

	return w.sign(&types.MsgRegisterValidator{
		Operator:           w.owner(),
		PoolId:             poolID,
		ConsensusPublicKey: publicKey,
		ProofOfPossession:  proof,
	})
}

func (w StakeWallet) Delegate(
	poolID string,
	amount sdkmath.Int,
	nonce uint64,
) ([]byte, error) {
	if err := w.validate(); err != nil {
		return nil, err
	}

	if amount.IsNil() || !amount.IsPositive() {
		return nil, fmt.Errorf("invalid delegation")
	}

	return w.sign(&types.MsgDelegate{
		Owner:       w.owner(),
		PoolId:      poolID,
		AmountAtoms: amount.String(),
		Nonce:       nonce,
	})
}

func (w StakeWallet) Unbond(
	nonce uint64,
) ([]byte, error) {
	if err := w.validate(); err != nil {
		return nil, err
	}

	return w.sign(&types.MsgUnbond{
		Owner: w.owner(),
		Nonce: nonce,
	})
}

func (w StakeWallet) Release(
	nonce uint64,
) ([]byte, error) {
	if err := w.validate(); err != nil {
		return nil, err
	}

	return w.sign(&types.MsgRelease{
		Owner: w.owner(),
		Nonce: nonce,
	})
}
