package app

import (
	"encoding/json"
	"testing"
	"time"

	"cosmossdk.io/log/v2"

	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	dbm "github.com/cosmos/cosmos-db"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/genesis"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func TestNativeGenesisFunding(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()

	a, err := New(log.NewNopLogger(), db)

	if err != nil {
		t.Fatal(err)
	}

	key, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}
	pub := key.PubKey().(*mldsa65.PubKey)

	amount := int64(1000) * monetary.AtomsPerQOAK

	document := GenesisDocument{
		Allocations: []genesis.Allocation{
			{
				PublicKey: pub.Key,
				Atoms:     amount,
			},
		},
	}

	raw, err := json.Marshal(document)

	if err != nil {
		t.Fatal(err)
	}

	ctx := a.NewUncachedContext(
		false,
		cmtproto.Header{},
	)

	_, err = a.InitMonetaryGenesis(
		ctx,
		&abci.RequestInitChain{
			Time:          time.Unix(1800000000, 0).UTC(),
			AppStateBytes: raw,
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	addr := sdk.AccAddress(pub.Address())

	balance := a.BankKeeper.GetBalance(
		ctx,
		addr,
		monetary.BaseDenom,
	)

	if balance.Amount.Int64() != amount {
		t.Fatalf("incorrect balance: %s", balance)
	}

	supply := a.BankKeeper.GetSupply(
		ctx,
		monetary.BaseDenom,
	)

	if supply.Amount.Int64() != amount {
		t.Fatalf("incorrect supply: %s", supply)
	}

	account := a.AccountKeeper.GetAccount(
		ctx,
		addr,
	)

	if account == nil {
		t.Fatal("genesis account missing")
	}

	if account.GetSequence() != 0 {
		t.Fatal("incorrect initial sequence")
	}

	if _, ok := account.GetPubKey().(*mldsa65.PubKey); !ok {
		t.Fatal("account is not post-quantum")
	}

	principal, err := a.PrincipalKeeper.Principal(ctx, addr.String())
	if err != nil {
		t.Fatal(err)
	}

	if !principal.Equal(balance.Amount) {
		t.Fatal("genesis principal mismatch")
	}

	total, err := a.PrincipalKeeper.GenesisTotal(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if !total.Equal(supply.Amount) {
		t.Fatal("genesis principal supply mismatch")
	}

	if err := a.PrincipalKeeper.InitGenesis(ctx, nil); err == nil {
		t.Fatal("duplicate initialization accepted")
	}

	t.Log("PASS: Genesis principal verified")

	recipientKey, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	recipient := sdk.AccAddress(
		recipientKey.PubKey().Address(),
	)

	moved := balance.Amount.QuoRaw(4)

	if err := a.PrincipalKeeper.Transfer(
		ctx,
		a.BankKeeper,
		addr,
		recipient,
		moved,
	); err != nil {
		t.Fatal(err)
	}

	senderPrincipal, err := a.PrincipalKeeper.Principal(
		ctx, addr.String(),
	)
	if err != nil {
		t.Fatal(err)
	}

	recipientPrincipal, err := a.PrincipalKeeper.Principal(
		ctx, recipient.String(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if !recipientPrincipal.Equal(moved) {
		t.Fatal("recipient principal mismatch")
	}

	if !senderPrincipal.Add(recipientPrincipal).Equal(total) {
		t.Fatal("principal conservation violated")
	}

	received := a.BankKeeper.GetBalance(
		ctx, recipient, monetary.BaseDenom,
	)

	if !received.Amount.Equal(moved) {
		t.Fatal("recipient bank balance mismatch")
	}

	if err := a.PrincipalKeeper.Transfer(
		ctx,
		a.BankKeeper,
		addr,
		recipient,
		balance.Amount,
	); err == nil {
		t.Fatal("overspending accepted")
	}

	afterFailure, err := a.PrincipalKeeper.Principal(
		ctx, addr.String(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if !afterFailure.Equal(senderPrincipal) {
		t.Fatal("failed transfer changed principal")
	}

	t.Log("PASS: Atomic principal transfer conserved genesis principal")

	t.Log("PASS: Native genesis funded 1000 QOAK")
}

func TestRejectInvalidMonetaryGenesis(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()

	a, err := New(log.NewNopLogger(), db)

	if err != nil {
		t.Fatal(err)
	}

	ctx := a.NewUncachedContext(
		false,
		cmtproto.Header{},
	)

	for _, raw := range []string{
		"invalid",
		"{}",
		`{"allocations":[]}`,
	} {
		_, err := a.InitMonetaryGenesis(
			ctx,
			&abci.RequestInitChain{
				AppStateBytes: []byte(raw),
			},
		)

		if err == nil {
			t.Fatalf("accepted invalid genesis: %s", raw)
		}
	}
}
