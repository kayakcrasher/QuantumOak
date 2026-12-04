package app

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func TestStakeLifecycle(t *testing.T) {
	f := newExecutionFixture(t)
	ctx, _ := f.app.NewContext(true).CacheContext()

	k := f.app.StakingKeeper
	bank := f.app.BankKeeper
	denom := monetary.BaseDenom
	escrow := authtypes.NewModuleAddress(staking.EscrowModule)

	before := bank.GetBalance(ctx, f.sender, denom).Amount
	supply := bank.GetSupply(ctx, denom).Amount

	pool, err := k.RegisterPool(
		ctx, f.key.PubKey(),
		"Security Oak", staking.Community, 300,
	)
	if err != nil {
		t.Fatal(err)
	}

	amount := sdkmath.NewInt(staking.MinPledgeAtoms)

	bond, err := k.Delegate(
		ctx, bank, f.sender, pool.ID, amount, 0, 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	locked, err := k.LockedTotal(ctx)
	if err != nil || !locked.Equal(amount) {
		t.Fatal("incorrect locked index", err)
	}

	if err := k.ReconcileLocked(ctx, bank); err != nil {
		t.Fatal(err)
	}

	if bond.Active(0) || !bond.Active(1) {
		t.Fatal("invalid activation")
	}

	if _, err := k.Unbond(ctx, f.recipient, 1, 1); err == nil {
		t.Fatal("foreign unbond accepted")
	}

	if _, err := k.Release(ctx, bank, f.sender, 1, 100); err == nil {
		t.Fatal("release without unbond accepted")
	}

	bond, err = k.Unbond(ctx, f.sender, 1, 1)
	if err != nil {
		t.Fatal(err)
	}

	if bond.DeactivationEpoch != 2 || bond.ReleaseEpoch != 5 {
		t.Fatal("invalid maturity schedule")
	}

	if !bond.Active(1) || bond.Active(2) {
		t.Fatal("invalid deactivation")
	}

	if _, err := k.Unbond(ctx, f.sender, 1, 2); err == nil {
		t.Fatal("duplicate unbond accepted")
	}

	if _, err := k.Release(ctx, bank, f.sender, 1, 4); err == nil {
		t.Fatal("premature release accepted")
	}

	if _, err := k.Release(ctx, bank, f.recipient, 1, 5); err == nil {
		t.Fatal("foreign release accepted")
	}

	if !bank.GetBalance(ctx, escrow, denom).Amount.Equal(amount) {
		t.Fatal("escrow changed prematurely")
	}

	if _, err := k.Release(ctx, bank, f.sender, 1, 5); err == nil {
		t.Fatal("release before epoch completion")
	}

	for epoch := int64(1); epoch <= 5; epoch++ {
		progress, err := k.ProcessEpoch(ctx, epoch, 128)
		if err != nil || !progress.Complete {
			t.Fatal("epoch processing failed", epoch, err)
		}
	}

	bond, err = k.Release(ctx, bank, f.sender, 1, 5)
	if err != nil {
		t.Fatal(err)
	}

	if !bond.Released || bond.Active(5) {
		t.Fatal("invalid released bond")
	}

	if _, err := k.Release(ctx, bank, f.sender, 1, 6); err == nil {
		t.Fatal("double release accepted")
	}

	if !bank.GetBalance(ctx, f.sender, denom).Amount.Equal(before) {
		t.Fatal("principal not restored")
	}

	if !bank.GetBalance(ctx, escrow, denom).Amount.IsZero() {
		t.Fatal("escrow not cleared")
	}

	if !bank.GetSupply(ctx, denom).Amount.Equal(supply) {
		t.Fatal("supply changed")
	}

	locked, err = k.LockedTotal(ctx)
	if err != nil || !locked.IsZero() {
		t.Fatal("release index mismatch", err)
	}

	if err := k.ReconcileLocked(ctx, bank); err != nil {
		t.Fatal(err)
	}
}
