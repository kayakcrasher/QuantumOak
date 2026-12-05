package app

import (
	"testing"
	"time"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func TestEpochScheduler(t *testing.T) {
	f := newExecutionFixture(t)
	ctx, _ := f.app.NewContext(true).CacheContext()
	k := f.app.StakingKeeper

	genesis, err := k.GenesisTime(ctx)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		elapsed  int64
		expected int64
	}{
		{0, 0},
		{monetary.EpochSeconds - 1, 0},
		{monetary.EpochSeconds, 1},
		{monetary.EpochSeconds, 1},
		{5 * monetary.EpochSeconds, 2},
		{5 * monetary.EpochSeconds, 3},
		{5 * monetary.EpochSeconds, 4},
		{5 * monetary.EpochSeconds, 5},
		{5 * monetary.EpochSeconds, 5},
	}

	for i, c := range cases {
		block := ctx.WithBlockTime(
			time.Unix(genesis+c.elapsed, 0).UTC(),
		)

		progress, err := k.AdvanceEpoch(block)
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}

		completed, err := k.CompletedEpoch(block)
		if err != nil {
			t.Fatal(err)
		}

		if completed != c.expected ||
			progress.Epoch != c.expected ||
			!progress.Complete ||
			progress.Processed != 0 {
			t.Fatalf(
				"step %d: completed=%d progress=%+v",
				i, completed, progress,
			)
		}
	}

	old := ctx.WithBlockTime(
		time.Unix(genesis, 0).UTC(),
	)

	if _, err := k.AdvanceEpoch(old); err == nil {
		t.Fatal("accepted backward epoch")
	}
}
