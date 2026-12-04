package app

import (
	"fmt"
	"testing"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func benchmarkStakeSetup(
	b *testing.B,
) (*executionFixture, sdk.Context, string) {
	b.Helper()

	f := newFundedFixture(b, initialFunds*100)
	ctx, _ := f.app.NewContext(true).CacheContext()

	pool, err := f.app.StakingKeeper.RegisterPool(
		ctx, f.key.PubKey(),
		"Benchmark Oak", staking.Community, 300,
	)
	if err != nil {
		b.Fatal(err)
	}

	return f, ctx, pool.ID
}

func BenchmarkStakeAdmission(b *testing.B) {
	for _, size := range []int{128, 256, 512, 1024, 2048, 4096, 8192} {
		b.Run(fmt.Sprintf("bonds_%d", size), func(b *testing.B) {
			f, base, pool := benchmarkStakeSetup(b)
			k := f.app.StakingKeeper
			amount := sdkmath.NewInt(staking.MinDelegationAtoms)

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				b.StopTimer()
				ctx, _ := base.CacheContext()
				b.StartTimer()

				for n := 1; n <= size; n++ {
					if _, err := k.Delegate(
						ctx, f.app.BankKeeper,
						f.sender, pool, amount,
						0, uint64(n),
					); err != nil {
						b.Fatal(err)
					}
				}
			}

			b.StopTimer()

			b.ReportMetric(
				float64(b.N)*float64(size)/b.Elapsed().Seconds(),
				"bonds/s",
			)
		})
	}
}

func BenchmarkEpochExecution(b *testing.B) {
	for _, size := range []int{128, 256, 512, 1024, 2048, 4096, 8192} {
		b.Run(fmt.Sprintf("bonds_%d", size), func(b *testing.B) {
			f, base, pool := benchmarkStakeSetup(b)
			k := f.app.StakingKeeper
			amount := sdkmath.NewInt(staking.MinDelegationAtoms)

			for n := 1; n <= size; n++ {
				if _, err := k.Delegate(
					base, f.app.BankKeeper,
					f.sender, pool, amount,
					0, uint64(n),
				); err != nil {
					b.Fatal(err)
				}
			}

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {
				b.StopTimer()
				ctx, _ := base.CacheContext()
				b.StartTimer()

				progress, err := k.ProcessEpoch(
					ctx, 1, size,
				)

				b.StopTimer()

				if err != nil ||
					!progress.Complete ||
					progress.Processed != size {
					b.Fatal("execution failed", progress, err)
				}

				active, err := k.IndexedActive(ctx)
				if err != nil ||
					!active.Equal(amount.MulRaw(int64(size))) {
					b.Fatal("incorrect active stake", err)
				}

				b.StartTimer()
			}

			b.StopTimer()

			b.ReportMetric(
				float64(b.N)*float64(size)/b.Elapsed().Seconds(),
				"bonds/s",
			)
		})
	}
}
