package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	dbm "github.com/cosmos/cosmos-db"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func TestPersistentEpochRecovery(t *testing.T) {
	const total = 512
	const firstBatch = 128

	dir := t.TempDir()

	db, err := dbm.NewDB(
		"recovery",
		dbm.GoLevelDBBackend,
		dir,
	)
	if err != nil {
		t.Fatal(err)
	}

	f := newDatabaseFixture(t, initialFunds, db)

	root := f.app.NewContext(true).
		WithMultiStore(f.app.CommitMultiStore())

	ctx, write := root.CacheContext()

	k := f.app.StakingKeeper
	bank := f.app.BankKeeper

	pool, err := k.RegisterPool(
		ctx, f.key.PubKey(),
		"Recovery Oak", staking.Community, 300,
	)
	if err != nil {
		t.Fatal(err)
	}

	amount := sdkmath.NewInt(staking.MinDelegationAtoms)

	for i := uint64(1); i <= total; i++ {
		if _, err := k.Delegate(
			ctx, bank, f.sender, pool.ID,
			amount, 0, i,
		); err != nil {
			t.Fatal(err)
		}
	}

	progress, err := k.ProcessEpoch(
		ctx, 1, firstBatch,
	)

	if err != nil ||
		progress.Complete ||
		progress.Processed != firstBatch {
		t.Fatal("incorrect partial epoch", progress, err)
	}

	write()
	f.app.CommitMultiStore().Commit()

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	// Restart from the same database directory.
	reopened, err := dbm.NewDB(
		"recovery",
		dbm.GoLevelDBBackend,
		dir,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	restored, err := New(log.NewNopLogger(), reopened)
	if err != nil {
		t.Fatal(err)
	}

	restoredRoot := sdk.Context{}.
		WithGasMeter(storetypes.NewInfiniteGasMeter()).
		WithMultiStore(restored.CommitMultiStore())

	recovered, commit := restoredRoot.CacheContext()

	k = restored.StakingKeeper
	bank = restored.BankKeeper

	processing, err := k.ProcessingEpoch(recovered)
	if err != nil || processing != 1 {
		t.Fatal("processing marker lost", processing, err)
	}

	completed, err := k.CompletedEpoch(recovered)
	if err != nil || completed != 0 {
		t.Fatal("completed epoch incorrect")
	}

	depth, err := k.QueueDepth(
		recovered, staking.ActivationQueue, 1,
	)
	if err != nil || depth != total-firstBatch {
		t.Fatal("queue recovery failed", depth, err)
	}

	if _, err := k.IndexedActive(recovered); err == nil {
		t.Fatal("partial stake published after restart")
	}

	locked, err := k.LockedTotal(recovered)
	if err != nil || !locked.Equal(amount.MulRaw(total)) {
		t.Fatal("locked stake lost")
	}

	for i := uint64(1); i <= total; i++ {
		bond, found, err := k.GetBond(
			recovered, f.sender.String(), i,
		)
		if err != nil || !found ||
			!bond.Amount.Equal(amount) ||
			bond.PoolID != pool.ID {
			t.Fatal("bond recovery failed", i, err)
		}
	}

	progress, err = k.ProcessEpoch(
		recovered, 1, total-firstBatch,
	)

	if err != nil ||
		!progress.Complete ||
		progress.Processed != total-firstBatch {
		t.Fatal("resume failed", progress, err)
	}

	active, err := k.IndexedActive(recovered)
	if err != nil || !active.Equal(amount.MulRaw(total)) {
		t.Fatal("incorrect recovered active stake")
	}

	weight, err := k.IndexedPoolWeight(
		recovered, pool.ID,
	)
	if err != nil ||
		!weight.Active.Equal(active) ||
		!weight.Pledge.Equal(active) {
		t.Fatal("incorrect recovered pool weight")
	}

	if _, err := k.ProcessEpoch(
		recovered, 1, total,
	); err == nil {
		t.Fatal("replayed epoch accepted")
	}

	if err := k.ReconcileLocked(recovered, bank); err != nil {
		t.Fatal(err)
	}

	supply := bank.GetSupply(
		recovered, monetary.BaseDenom,
	).Amount

	if supply.Int64() != initialFunds {
		t.Fatal("supply changed after restart")
	}

	commit()
	restored.CommitMultiStore().Commit()

	t.Log("PASS: persistent epoch recovery")
}
