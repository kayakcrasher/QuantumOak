package app

import (
	"fmt"
	"testing"

	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func TestMultiPoolStress(t *testing.T) {
	const poolCount = 8
	const bondsPerPool = 512
	const pledgeCount = 128
	const batchLimit = 256

	f := newFundedFixture(t, initialFunds*100)
	ctx, _ := f.app.NewContext(true).CacheContext()

	k := f.app.StakingKeeper
	bank := f.app.BankKeeper

	amount := sdkmath.NewInt(staking.MinDelegationAtoms)
	pools := make([]string, 0, poolCount)

	supplyBefore := bank.GetSupply(
		ctx, monetary.BaseDenom,
	).Amount

	for i := 0; i < poolCount; i++ {
		key, err := mldsa65.GenPrivKey()
		if err != nil {
			t.Fatal(err)
		}

		owner := sdk.AccAddress(key.PubKey().Address())

		pool, err := k.RegisterPool(
			ctx, key.PubKey(),
			fmt.Sprintf("Stress Oak %d", i),
			staking.Community, 300,
		)
		if err != nil {
			t.Fatal(err)
		}

		pools = append(pools, pool.ID)

		funding := sdk.NewCoins(sdk.NewCoin(
			monetary.BaseDenom,
			amount.MulRaw(pledgeCount),
		))

		if err := bank.SendCoins(
			ctx, f.sender, owner, funding,
		); err != nil {
			t.Fatal(err)
		}

		for j := 0; j < bondsPerPool; j++ {
			delegator := f.sender

			if j < pledgeCount {
				delegator = owner
			}

			nonce := uint64(i*bondsPerPool + j + 1)

			if _, err := k.Delegate(
				ctx, bank, delegator, pool.ID,
				amount, 0, nonce,
			); err != nil {
				t.Fatal(err)
			}

			// Remove half the operator pledge.
			if j < pledgeCount/2 {
				if _, err := k.Unbond(
					ctx, delegator, nonce, 0,
				); err != nil {
					t.Fatal(err)
				}
			}
		}
	}

	processed := 0
	complete := false

	for batch := 0; batch < 32; batch++ {
		progress, err := k.ProcessEpoch(
			ctx, 1, batchLimit,
		)
		if err != nil {
			t.Fatal(err)
		}

		if progress.Processed > batchLimit {
			t.Fatal("batch budget exceeded")
		}

		processed += progress.Processed

		if progress.Complete {
			complete = true
			break
		}

		if _, err := k.IndexedActive(ctx); err == nil {
			t.Fatal("partial global weight published")
		}

		if _, err := k.IndexedPoolWeight(
			ctx, pools[0],
		); err == nil {
			t.Fatal("partial pool weight published")
		}
	}

	expectedOps := poolCount *
		(bondsPerPool + pledgeCount/2)

	if !complete || processed != expectedOps {
		t.Fatal("incorrect epoch execution", processed)
	}

	for _, id := range pools {
		weight, err := k.IndexedPoolWeight(ctx, id)
		if err != nil {
			t.Fatal(err)
		}

		expectedActive := amount.MulRaw(
			bondsPerPool - pledgeCount/2,
		)

		expectedPledge := amount.MulRaw(
			pledgeCount / 2,
		)

		if !weight.Active.Equal(expectedActive) {
			t.Fatal("incorrect pool active weight", id)
		}

		if !weight.Pledge.Equal(expectedPledge) {
			t.Fatal("incorrect pool pledge", id)
		}
	}

	active, err := k.IndexedActive(ctx)
	if err != nil {
		t.Fatal(err)
	}

	expectedActive := amount.MulRaw(
		poolCount * (bondsPerPool - pledgeCount/2),
	)

	if !active.Equal(expectedActive) {
		t.Fatal("incorrect global active weight")
	}

	locked, err := k.LockedTotal(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if !locked.Equal(
		amount.MulRaw(poolCount * bondsPerPool),
	) {
		t.Fatal("incorrect locked principal")
	}

	if err := k.ReconcileLocked(ctx, bank); err != nil {
		t.Fatal(err)
	}

	supplyAfter := bank.GetSupply(
		ctx, monetary.BaseDenom,
	).Amount

	if !supplyBefore.Equal(supplyAfter) {
		t.Fatal("supply changed")
	}

	t.Logf(
		"PASS: %d pools, %d bonds, %d operations",
		poolCount, poolCount*bondsPerPool, processed,
	)
}
