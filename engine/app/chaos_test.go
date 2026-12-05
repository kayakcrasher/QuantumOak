package app

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	dbm "github.com/cosmos/cosmos-db"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

const chaosBonds = 512

type chaosReceipt struct {
	Writes int64
	Owner  string
	Pool   string
}

func TestChaosWorker(t *testing.T) {
	dir := os.Getenv("QOAK_CHAOS_DIR")
	mode := os.Getenv("QOAK_CHAOS_MODE")

	if dir == "" {
		t.Skip("subprocess only")
	}

	if mode != "before" &&
		mode != "after" &&
		mode != "survey" &&
		mode != "inside-before" &&
		mode != "inside-after" {
		t.Fatal("invalid chaos mode")
	}

	db, err := dbm.NewDB(
		"tornado",
		dbm.GoLevelDBBackend,
		dir,
	)
	if err != nil {
		t.Fatal(err)
	}

	injector := &crashDB{DB: db}

	f := newDatabaseFixture(
		t, initialFunds, injector,
	)

	root := f.app.NewContext(true).
		WithMultiStore(f.app.CommitMultiStore())

	ctx, write := root.CacheContext()

	k := f.app.StakingKeeper

	pool, err := k.RegisterPool(
		ctx, f.key.PubKey(),
		"Tornado Oak", staking.Community, 300,
	)
	if err != nil {
		t.Fatal(err)
	}

	amount := sdkmath.NewInt(staking.MinDelegationAtoms)

	for i := uint64(1); i <= chaosBonds; i++ {
		if _, err := k.Delegate(
			ctx, f.app.BankKeeper,
			f.sender, pool.ID,
			amount, 0, i,
		); err != nil {
			t.Fatal(err)
		}
	}

	// Establish committed baseline.
	write()
	f.app.CommitMultiStore().Commit()

	ctx, write = root.CacheContext()

	progress, err := k.ProcessEpoch(
		ctx, 1, chaosBonds,
	)
	if err != nil || !progress.Complete ||
		progress.Processed != chaosBonds {
		t.Fatal("epoch execution failed", progress, err)
	}

	if mode == "survey" ||
		mode == "inside-before" ||
		mode == "inside-after" {

		receipt, err := json.Marshal(chaosReceipt{
			Owner: f.sender.String(),
			Pool:  pool.ID,
		})
		if err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(
			filepath.Join(dir, "identity.json"),
			receipt, 0600,
		); err != nil {
			t.Fatal(err)
		}

		if mode != "survey" {
			target, err := strconv.ParseInt(
				os.Getenv("QOAK_CHAOS_TARGET"),
				10, 64,
			)
			if err != nil || target < 1 {
				t.Fatal("invalid crash target")
			}

			injector.target = target

			if mode == "inside-before" {
				injector.phase = "before"
			} else {
				injector.phase = "after"
			}
		}

		injector.armed.Store(true)

		write()
		f.app.CommitMultiStore().Commit()

		injector.armed.Store(false)

		if mode != "survey" {
			t.Fatal("requested crash point not reached")
		}

		receipt, err = json.Marshal(chaosReceipt{
			Owner:  f.sender.String(),
			Pool:   pool.ID,
			Writes: injector.writes.Load(),
		})
		if err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(
			filepath.Join(dir, "survey.json"),
			receipt, 0600,
		); err != nil {
			t.Fatal(err)
		}

		return
	}

	if mode == "after" {
		write()
		f.app.CommitMultiStore().Commit()
	}

	receipt, err := json.Marshal(chaosReceipt{
		Owner: f.sender.String(),
		Pool:  pool.ID,
	})
	if err != nil {
		t.Fatal(err)
	}

	tmp := filepath.Join(dir, "ready.tmp")
	ready := filepath.Join(dir, "ready.json")

	if err := os.WriteFile(tmp, receipt, 0600); err != nil {
		t.Fatal(err)
	}

	if err := os.Rename(tmp, ready); err != nil {
		t.Fatal(err)
	}

	// Remain alive until forcibly terminated.
	for {
		time.Sleep(time.Second)
	}
}

func TestChaosAbruptTermination(t *testing.T) {
	if os.Getenv("QOAK_CHAOS") != "1" {
		t.Skip("Chaos Lab disabled")
	}

	for _, mode := range []string{"before", "after"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()

			deadline, cancel := context.WithTimeout(
				context.Background(),
				90*time.Second,
			)
			defer cancel()

			cmd := exec.CommandContext(
				deadline,
				os.Args[0],
				"-test.run=^TestChaosWorker$",
				"-test.v",
			)

			cmd.Env = append(
				os.Environ(),
				"QOAK_CHAOS_DIR="+dir,
				"QOAK_CHAOS_MODE="+mode,
			)

			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr

			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}

			finished := make(chan error, 1)

			go func() {
				finished <- cmd.Wait()
			}()

			defer cmd.Process.Kill()

			ticker := time.NewTicker(20 * time.Millisecond)
			defer ticker.Stop()

			var receipt chaosReceipt

			ready := false

			for !ready {
				select {
				case err := <-finished:
					t.Fatal("worker exited early", err)

				case <-deadline.Done():
					t.Fatal("worker timeout")

				case <-ticker.C:
					raw, err := os.ReadFile(
						filepath.Join(dir, "ready.json"),
					)

					if os.IsNotExist(err) {
						continue
					}

					if err != nil {
						t.Fatal(err)
					}

					if err := json.Unmarshal(
						raw, &receipt,
					); err != nil {
						t.Fatal(err)
					}

					ready = true
				}
			}

			// SIGKILL on the Linux CI runner.
			if err := cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}

			if err := <-finished; err == nil {
				t.Fatal("worker exited normally")
			}

			verifyChaosRecovery(t, dir, mode, receipt)
		})
	}
}

func verifyChaosRecovery(
	t *testing.T,
	dir string,
	mode string,
	receipt chaosReceipt,
) {
	t.Helper()

	db, err := dbm.NewDB(
		"tornado",
		dbm.GoLevelDBBackend,
		dir,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	app, err := New(log.NewNopLogger(), db)
	if err != nil {
		t.Fatal(err)
	}

	ctx := sdk.NewContext(
		app.CommitMultiStore(),
		cmtproto.Header{},
		false,
		log.NewNopLogger(),
	)

	k := app.StakingKeeper

	amount := sdkmath.NewInt(staking.MinDelegationAtoms)
	expectedLocked := amount.MulRaw(chaosBonds)

	locked, err := k.LockedTotal(ctx)
	if err != nil || !locked.Equal(expectedLocked) {
		t.Fatal("locked principal lost", err)
	}

	if err := k.ReconcileLocked(
		ctx, app.BankKeeper,
	); err != nil {
		t.Fatal(err)
	}

	owner, err := sdk.AccAddressFromBech32(receipt.Owner)
	if err != nil {
		t.Fatal(err)
	}

	balance := app.BankKeeper.GetBalance(
		ctx, owner, monetary.BaseDenom,
	).Amount

	if balance.Int64() !=
		initialFunds-expectedLocked.Int64() {
		t.Fatal("owner balance changed")
	}

	supply := app.BankKeeper.GetSupply(
		ctx, monetary.BaseDenom,
	).Amount

	if supply.Int64() != initialFunds {
		t.Fatal("supply changed")
	}

	for i := uint64(1); i <= chaosBonds; i++ {
		bond, found, err := k.GetBond(
			ctx, receipt.Owner, i,
		)

		if err != nil || !found ||
			!bond.Amount.Equal(amount) ||
			bond.PoolID != receipt.Pool {
			t.Fatal("bond lost or changed", i, err)
		}
	}

	completed, err := k.CompletedEpoch(ctx)
	if err != nil {
		t.Fatal(err)
	}

	processing, err := k.ProcessingEpoch(ctx)
	if err != nil || processing != 0 {
		t.Fatal("partial epoch marker leaked")
	}

	depth, err := k.QueueDepth(
		ctx, staking.ActivationQueue, 1,
	)
	if err != nil {
		t.Fatal(err)
	}

	active, err := k.IndexedActive(ctx)
	if err != nil {
		t.Fatal(err)
	}

	weight, err := k.IndexedPoolWeight(
		ctx, receipt.Pool,
	)
	if err != nil {
		t.Fatal(err)
	}

	if mode == "before" {
		if completed != 0 ||
			depth != chaosBonds ||
			!active.IsZero() ||
			!weight.Active.IsZero() ||
			!weight.Pledge.IsZero() {
			t.Fatal("uncommitted state survived")
		}
	} else {
		if completed != 1 ||
			depth != 0 ||
			!active.Equal(expectedLocked) ||
			!weight.Active.Equal(expectedLocked) ||
			!weight.Pledge.Equal(expectedLocked) {
			t.Fatal("committed state lost")
		}

		if _, err := k.ProcessEpoch(
			ctx, 1, chaosBonds,
		); err == nil {
			t.Fatal("epoch replay accepted")
		}
	}

	t.Logf("TORNADO PASS: %s commit", mode)
}
