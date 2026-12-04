package app

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/runtime"

	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func TestEpochAtomicRollback(t *testing.T) {
	f := newExecutionFixture(t)
	ctx, _ := f.app.NewContext(true).CacheContext()

	k := f.app.StakingKeeper
	bank := f.app.BankKeeper

	pool, err := k.RegisterPool(
		ctx, f.key.PubKey(),
		"Rollback Oak", staking.Community, 300,
	)
	if err != nil {
		t.Fatal(err)
	}

	amount := sdkmath.NewInt(staking.MinDelegationAtoms)

	for i := uint64(1); i <= 32; i++ {
		if _, err := k.Delegate(
			ctx, bank, f.sender, pool.ID,
			amount, 0, i,
		); err != nil {
			t.Fatal(err)
		}
	}

	store := runtime.NewKVStoreService(
		f.app.Keys[staking.StoreKey],
	).OpenKVStore(ctx)

	before, err := k.QueueBatch(
		ctx, staking.ActivationQueue, 1, 32,
	)
	if err != nil || len(before) != 32 {
		t.Fatal("incorrect initial queue", err)
	}

	lockedBefore, err := k.LockedTotal(ctx)
	if err != nil {
		t.Fatal(err)
	}

	balanceBefore := bank.GetBalance(
		ctx, f.sender, "aqoak",
	).Amount

	// Inject malformed state.
	if err := store.Set(
		[]byte("index/active"),
		[]byte("CORRUPTED"),
	); err != nil {
		t.Fatal(err)
	}

	progress, err := k.ProcessEpoch(ctx, 1, 32)

	if err == nil {
		t.Fatal("corrupted state accepted")
	}

	if progress.Processed != 0 || progress.Complete {
		t.Fatal("false progress reported", progress)
	}

	after, err := k.QueueBatch(
		ctx, staking.ActivationQueue, 1, 32,
	)
	if err != nil || len(after) != len(before) {
		t.Fatal("queue lost during rollback", err)
	}

	for i := range before {
		if before[i] != after[i] {
			t.Fatal("queue entry changed")
		}
	}

	depth, err := k.QueueDepth(
		ctx, staking.ActivationQueue, 1,
	)
	if err != nil || depth != 32 {
		t.Fatal("queue counter changed", depth, err)
	}

	completed, err := k.CompletedEpoch(ctx)
	if err != nil || completed != 0 {
		t.Fatal("completed epoch changed")
	}

	processing, err := k.ProcessingEpoch(ctx)
	if err != nil || processing != 0 {
		t.Fatal("processing marker leaked")
	}

	lockedAfter, err := k.LockedTotal(ctx)
	if err != nil || !lockedAfter.Equal(lockedBefore) {
		t.Fatal("locked principal changed")
	}

	balanceAfter := bank.GetBalance(
		ctx, f.sender, "aqoak",
	).Amount

	if !balanceBefore.Equal(balanceAfter) {
		t.Fatal("balance changed")
	}

	raw, err := store.Get([]byte("index/active"))
	if err != nil || string(raw) != "CORRUPTED" {
		t.Fatal("failed transaction modified source state")
	}

	// Repair test-only corruption.
	if err := store.Set(
		[]byte("index/active"), []byte("0"),
	); err != nil {
		t.Fatal(err)
	}

	weight, err := k.IndexedPoolWeight(ctx, pool.ID)
	if err != nil ||
		!weight.Active.IsZero() ||
		!weight.Pledge.IsZero() {
		t.Fatal("pool index leaked during rollback", err)
	}

	progress, err = k.ProcessEpoch(ctx, 1, 32)
	if err != nil ||
		!progress.Complete ||
		progress.Processed != 32 {
		t.Fatal("retry failed", progress, err)
	}

	active, err := k.IndexedActive(ctx)
	if err != nil || !active.Equal(amount.MulRaw(32)) {
		t.Fatal("retry accounting incorrect")
	}

	if err := k.ReconcileLocked(ctx, bank); err != nil {
		t.Fatal(err)
	}

	t.Log("PASS: atomic rollback and successful retry")
}
