package app

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/kayakcrasher/QuantumOak/engine/genesis"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/treasury"
)

type failingTreasuryBank struct {
	treasury.Bank
}

func (b failingTreasuryBank) SendCoinsFromModuleToModule(
	ctx context.Context,
	from, to string,
	coins sdk.Coins,
) error {
	if to == treasury.GroveModule {
		return fmt.Errorf("simulated treasury failure")
	}

	return b.Bank.SendCoinsFromModuleToModule(
		ctx, from, to, coins,
	)
}

func TestTreasurySettlement(t *testing.T) {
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
	owner := sdk.AccAddress(pub.Address())

	raw, err := json.Marshal(GenesisDocument{
		Allocations: []genesis.Allocation{
			{
				PublicKey: pub.Key,
				Atoms:     1000 * monetary.AtomsPerQOAK,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := a.NewUncachedContext(
		false, cmtproto.Header{},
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

	denom := monetary.BaseDenom

	supply := a.BankKeeper.GetSupply(
		ctx, denom,
	).Amount

	coins := sdk.NewCoins(
		sdk.NewInt64Coin(denom, 1000000),
	)

	if err := a.BankKeeper.SendCoinsFromAccountToModule(
		ctx, owner,
		authtypes.FeeCollectorName,
		coins,
	); err != nil {
		t.Fatal(err)
	}

	check := func(module string, expected int64) {
		t.Helper()

		amount := a.BankKeeper.GetBalance(
			ctx,
			authtypes.NewModuleAddress(module),
			denom,
		).Amount

		if amount.Int64() != expected {
			t.Fatalf(
				"%s: expected %d, got %s",
				module, expected, amount,
			)
		}
	}

	// Force failure after two successful transfers.
	badBank := failingTreasuryBank{
		Bank: a.BankKeeper,
	}

	if err := treasury.RouteFees(ctx, badBank); err == nil {
		t.Fatal("expected routing failure")
	}

	check(authtypes.FeeCollectorName, 1000000)
	check(treasury.ConsensusModule, 0)
	check(treasury.FoundationModule, 0)
	check(treasury.GroveModule, 0)

	t.Log("PASS: Atomic rollback")

	if err := treasury.RouteFees(
		ctx, a.BankKeeper,
	); err != nil {
		t.Fatal(err)
	}

	check(authtypes.FeeCollectorName, 0)
	check(treasury.ConsensusModule, 700000)
	check(treasury.FoundationModule, 200000)
	check(treasury.GroveModule, 100000)

	t.Log("PASS: Real 70/20/10 treasury settlement")

	if err := treasury.RouteFees(
		ctx, a.BankKeeper,
	); err != nil {
		t.Fatal(err)
	}

	check(treasury.ConsensusModule, 700000)
	check(treasury.FoundationModule, 200000)
	check(treasury.GroveModule, 100000)

	t.Log("PASS: No duplicate settlement")

	actual := a.BankKeeper.GetSupply(
		ctx, denom,
	).Amount

	if !actual.Equal(supply) {
		t.Fatal("treasury changed monetary supply")
	}

	t.Log("PASS: Monetary supply conserved")
}
