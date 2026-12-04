package app

import (
	"testing"

	"cosmossdk.io/log/v2"

	dbm "github.com/cosmos/cosmos-db"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

func TestTransactionGateRejectsUnsigned(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()

	a, err := New(log.NewNopLogger(), db)
	if err != nil {
		t.Fatal(err)
	}

	builder := a.TxConfig.NewTxBuilder()

	err = builder.SetMsgs(&banktypes.MsgSend{})
	if err != nil {
		t.Fatal(err)
	}

	ctx := a.NewUncachedContext(
		false,
		cmtproto.Header{},
	)

	if err := a.validateTransfer(
		ctx,
		builder.GetTx(),
	); err == nil {
		t.Fatal("unsigned transaction accepted")
	}
}

func TestTransactionGateRejectsEmpty(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()

	a, err := New(log.NewNopLogger(), db)
	if err != nil {
		t.Fatal(err)
	}

	builder := a.TxConfig.NewTxBuilder()

	ctx := a.NewUncachedContext(
		false,
		cmtproto.Header{},
	)

	if err := a.validateTransfer(
		ctx,
		builder.GetTx(),
	); err == nil {
		t.Fatal("empty transaction accepted")
	}
}
