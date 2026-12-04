package app

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func TestBoundedEpochExecution(t *testing.T) {
	f := newExecutionFixture(t)
	ctx, _ := f.app.NewContext(true).CacheContext()

	k := f.app.StakingKeeper
	bank := f.app.BankKeeper

	pool, err := k.RegisterPool(
		ctx, f.key.PubKey(),
		"Scaling Oak", staking.Community, 300,
	)
	if err != nil {
		t.Fatal(err)
	}

	amount := sdkmath.NewInt(staking.MinDelegationAtoms)

	for i := uint64(1); i <= 10; i++ {
		if _, err := k.Delegate(
			ctx, bank, f.sender, pool.ID,
			amount, 0, i,
		); err != nil {
			t.Fatal(err)
		}
	}

	if _, err := k.Unbond(ctx, f.sender, 1, 0); err != nil {
		t.Fatal(err)
	}

	if _, err := k.ProcessEpoch(ctx, 2, 3); err == nil {
		t.Fatal("epoch skip accepted")
	}

	p, err := k.ProcessEpoch(ctx, 1, 3)
	if err != nil || p.Complete || p.Processed != 3 {
		t.Fatal("incorrect first batch", p, err)
	}

	if _, err := k.IndexedActive(ctx); err == nil {
		t.Fatal("partial stake published")
	}

	before := bank.GetBalance(
		ctx, f.sender, "aqoak",
	).Amount

	if _, err := k.Delegate(
		ctx, bank, f.sender, pool.ID,
		amount, 0, 99,
	); err == nil {
		t.Fatal("late activation accepted")
	}

	after := bank.GetBalance(
		ctx, f.sender, "aqoak",
	).Amount

	if !before.Equal(after) {
		t.Fatal("failed admission changed balance")
	}

	if _, err := k.Unbond(ctx, f.sender, 2, 0); err == nil {
		t.Fatal("late deactivation accepted")
	}

	for i := 0; i < 3; i++ {
		p, err = k.ProcessEpoch(ctx, 1, 3)
		if err != nil || p.Processed > 3 {
			t.Fatal("batch failed", p, err)
		}
	}

	if !p.Complete {
		t.Fatal("epoch did not complete")
	}

	active, err := k.IndexedActive(ctx)
	if err != nil || !active.Equal(amount.MulRaw(9)) {
		t.Fatal("incorrect active stake", active, err)
	}

	weight, err := k.IndexedPoolWeight(ctx, pool.ID)
	if err != nil {
		t.Fatal(err)
	}

	expected := amount.MulRaw(9)

	if !weight.Active.Equal(expected) ||
		!weight.Pledge.Equal(expected) {
		t.Fatal("aggregated pool weight mismatch")
	}

	completed, err := k.CompletedEpoch(ctx)
	if err != nil || completed != 1 {
		t.Fatal("incorrect completed epoch", completed, err)
	}

	if _, err := k.ProcessEpoch(ctx, 1, 3); err == nil {
		t.Fatal("epoch replay accepted")
	}

	if _, err := k.Delegate(
		ctx, bank, f.sender, pool.ID,
		amount, 0, 100,
	); err == nil {
		t.Fatal("completed epoch admission accepted")
	}

	if err := k.ReconcileLocked(ctx, bank); err != nil {
		t.Fatal(err)
	}
}
