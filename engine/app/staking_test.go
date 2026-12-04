package app

import (
	"testing"

	"github.com/kayakcrasher/QuantumOak/engine/staking"
)

func TestStakingKeeperRegistration(t *testing.T) {
	f := newExecutionFixture(t)

	ctx := f.app.NewContext(true)
	cached, _ := ctx.CacheContext()

	keeper := f.app.StakingKeeper

	pool, err := keeper.RegisterPool(
		cached,
		f.key.PubKey(),
		"Quantum Grove",
		staking.Community,
		300,
	)

	if err != nil {
		t.Fatal(err)
	}

	stored, found, err := keeper.GetPool(
		cached, pool.ID,
	)

	if err != nil || !found || stored != pool {
		t.Fatal("pool storage mismatch", err)
	}

	_, err = keeper.RegisterPool(
		cached,
		f.key.PubKey(),
		"Duplicate",
		staking.Business,
		500,
	)

	if err == nil {
		t.Fatal("duplicate pool accepted")
	}

	_, found, err = keeper.GetPool(ctx, pool.ID)

	if err != nil || found {
		t.Fatal("uncommitted pool escaped cache")
	}
}

func TestStakingKeeperUnknownPool(t *testing.T) {
	f := newExecutionFixture(t)

	_, found, err := f.app.StakingKeeper.GetPool(
		f.app.NewContext(true),
		"unknown",
	)

	if err != nil || found {
		t.Fatal("unexpected pool", err)
	}
}
