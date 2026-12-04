package app

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func TestStakeQueue(t *testing.T) {
	f := newExecutionFixture(t)
	ctx, _ := f.app.NewContext(true).CacheContext()

	k := f.app.StakingKeeper
	bank := f.app.BankKeeper

	pool, err := k.RegisterPool(
		ctx, f.key.PubKey(),
		"Queue Oak", staking.Community, 300,
	)
	if err != nil {
		t.Fatal(err)
	}

	amount := sdkmath.NewInt(staking.MinDelegationAtoms)

	for i := uint64(1); i <= 10; i++ {
		if _, err := k.Delegate(
			ctx, bank, f.sender, pool.ID, amount, 0, i,
		); err != nil {
			t.Fatal(err)
		}
	}

	depth, err := k.QueueDepth(
		ctx, staking.ActivationQueue, 1,
	)
	if err != nil || depth != 10 {
		t.Fatal("incorrect activation depth", depth, err)
	}

	batch, err := k.QueueBatch(
		ctx, staking.ActivationQueue, 1, 3,
	)
	if err != nil || len(batch) != 3 {
		t.Fatal("batch limit violated", err)
	}

	if _, err := k.QueueBatch(
		ctx, staking.ActivationQueue, 1, staking.MaxBatchOperations+1,
	); err == nil {
		t.Fatal("oversized batch accepted")
	}

	empty, err := k.QueueBatch(
		ctx, staking.ActivationQueue, 2, 10,
	)
	if err != nil || len(empty) != 0 {
		t.Fatalf("epoch isolation: entries=%v err=%v", empty, err)
	}

	if _, err := k.Delegate(
		ctx, bank, f.sender, pool.ID, amount, 0, 1,
	); err == nil {
		t.Fatal("duplicate delegation accepted")
	}

	if _, err := k.Unbond(
		ctx, f.sender, 1, 1,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := k.Unbond(
		ctx, f.sender, 1, 1,
	); err == nil {
		t.Fatal("duplicate unbond accepted")
	}

	depth, err = k.QueueDepth(
		ctx, staking.DeactivationQueue, 2,
	)
	if err != nil || depth != 1 {
		t.Fatal("incorrect deactivation depth")
	}

	depth, err = k.QueueDepth(
		ctx, staking.ActivationQueue, 1,
	)
	if err != nil || depth != 10 {
		t.Fatal("activation queue corrupted")
	}

	if err := k.ReconcileLocked(ctx, bank); err != nil {
		t.Fatal(err)
	}
}
