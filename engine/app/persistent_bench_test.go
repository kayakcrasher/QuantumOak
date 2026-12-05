package app

import (
	"fmt"
	"testing"

	sdkmath "cosmossdk.io/math"
	dbm "github.com/cosmos/cosmos-db"

	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func BenchmarkPersistentEpoch(b *testing.B) {
	for _, size := range []int{128, 512, 2048, 8192} {
		b.Run(fmt.Sprintf("bonds_%d", size), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				b.StopTimer()

				func() {
					db, err := dbm.NewDB(
						fmt.Sprintf("oak-%d", i),
						dbm.GoLevelDBBackend,
						b.TempDir(),
					)
					if err != nil {
						b.Fatal(err)
					}

					f := newDatabaseFixture(
						b, initialFunds*100, db,
					)

					root := f.app.NewContext(true).
						WithMultiStore(f.app.CommitMultiStore())

					ctx, write := root.CacheContext()
					k := f.app.StakingKeeper

					pool, err := k.RegisterPool(
						ctx, f.key.PubKey(),
						"Persistent Oak",
						staking.Community, 300,
					)
					if err != nil {
						b.Fatal(err)
					}

					amount := sdkmath.NewInt(
						staking.MinDelegationAtoms,
					)

					for n := 1; n <= size; n++ {
						if _, err := k.Delegate(
							ctx, f.app.BankKeeper,
							f.sender, pool.ID,
							amount, 0, uint64(n),
						); err != nil {
							b.Fatal(err)
						}
					}

					write()
					f.app.CommitMultiStore().Commit()

					ctx, write = root.CacheContext()

					b.StartTimer()

					progress, err := k.ProcessEpoch(
						ctx, 1, size,
					)
					if err != nil ||
						!progress.Complete ||
						progress.Processed != size {
						b.Fatal("epoch failed", progress, err)
					}

					write()

					f.app.CommitMultiStore().Commit()

					b.StopTimer()

					active, err := k.IndexedActive(ctx)
					if err != nil ||
						!active.Equal(amount.MulRaw(int64(size))) {
						b.Fatal("incorrect active stake", err)
					}
				}()
			}

			b.ReportMetric(
				float64(b.N)*float64(size)/b.Elapsed().Seconds(),
				"bonds/s",
			)
		})
	}
}
