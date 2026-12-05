package app

import (
	"testing"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
)

func TestConsensusEpochClock(t *testing.T) {
	f := newExecutionFixture(t)
	ctx := f.app.NewContext(true)
	k := f.app.StakingKeeper

	genesis, err := k.GenesisTime(ctx)
	if err != nil {
		t.Fatal(err)
	}

	duration := monetary.EpochSeconds

	cases := []struct {
		offset int64
		epoch  int64
	}{
		{0, 0},
		{duration - 1, 0},
		{duration, 1},
		{duration + 1, 1},
		{2 * duration, 2},
		{100 * duration, 100},
	}

	for _, c := range cases {
		got, err := k.CurrentEpoch(
			ctx, genesis+c.offset,
		)
		if err != nil || got != c.epoch {
			t.Fatalf(
				"offset=%d epoch=%d want=%d err=%v",
				c.offset, got, c.epoch, err,
			)
		}
	}

	if _, err := k.CurrentEpoch(
		ctx, genesis-1,
	); err == nil {
		t.Fatal("accepted pre-genesis timestamp")
	}

	if err := k.InitClock(
		ctx, genesis+1,
	); err == nil {
		t.Fatal("allowed clock reinitialization")
	}
}
