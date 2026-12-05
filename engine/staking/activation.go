package staking

import "context"

var consensusEnabledKey = []byte("consensus/enabled")

func (k Keeper) EnableStakeConsensus(
	ctx context.Context,
) error {
	return k.store.OpenKVStore(ctx).Set(
		consensusEnabledKey, []byte{1},
	)
}

func (k Keeper) StakeConsensusEnabled(
	ctx context.Context,
) (bool, error) {
	return k.store.OpenKVStore(ctx).Has(
		consensusEnabledKey,
	)
}
