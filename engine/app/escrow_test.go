package app

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func TestAtomicStakeEscrow(t *testing.T) {
	f := newExecutionFixture(t)

	ctx, _ := f.app.NewContext(true).CacheContext()

	keeper := f.app.StakingKeeper
	bank := f.app.BankKeeper

	pool, err := keeper.RegisterPool(
		ctx, f.key.PubKey(),
		"Oak Escrow", staking.Community, 300,
	)

	if err != nil {
		t.Fatal(err)
	}

	denom := monetary.BaseDenom

	escrow := authtypes.NewModuleAddress(
		staking.EscrowModule,
	)

	balance := func() sdkmath.Int {
		return bank.GetBalance(ctx, f.sender, denom).Amount
	}

	locked := func() sdkmath.Int {
		return bank.GetBalance(ctx, escrow, denom).Amount
	}

	before := balance()
	supply := bank.GetSupply(ctx, denom).Amount
	amount := sdkmath.NewInt(staking.MinPledgeAtoms)

	bond, err := keeper.Delegate(
		ctx, bank, f.sender,
		pool.ID, amount, 0, 1,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !balance().Equal(before.Sub(amount)) {
		t.Fatal("stake not deducted")
	}

	if !locked().Equal(amount) {
		t.Fatal("escrow mismatch")
	}

	if bond.ActivationEpoch != 1 {
		t.Fatal("invalid activation epoch")
	}

	_, err = keeper.Delegate(
		ctx, bank, f.sender,
		pool.ID, amount, 0, 1,
	)

	if err == nil {
		t.Fatal("duplicate bond accepted")
	}

	_, err = keeper.Delegate(
		ctx, bank, f.sender,
		pool.ID, before.AddRaw(1), 0, 2,
	)

	if err == nil {
		t.Fatal("unfunded stake accepted")
	}

	_, err = keeper.Delegate(
		ctx, bank, f.sender,
		"unknown", amount, 0, 3,
	)

	if err == nil {
		t.Fatal("unknown pool accepted")
	}

	if !balance().Equal(before.Sub(amount)) ||
		!locked().Equal(amount) {
		t.Fatal("failed delegation modified balances")
	}

	if !bank.GetSupply(ctx, denom).Amount.Equal(supply) {
		t.Fatal("delegation changed monetary supply")
	}
}
