package staking

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

const BlockAccountabilityBudget = 128

var accountabilityCursorKey = []byte("accountability/cursor")

type AccountabilityCursor struct {
	Epoch int64
	After string
}

func (k Keeper) AdvanceAccountability(
	ctx sdk.Context,
) error {
	cached, commit := ctx.CacheContext()
	store := k.store.OpenKVStore(cached)

	enabled, err := k.StakeConsensusEnabled(cached)
	if err != nil || !enabled {
		return err
	}

	finalized, err := k.FinalizedPerformanceEpoch(cached)
	if err != nil {
		return err
	}

	completed, err := k.CompletedEpoch(cached)
	if err != nil {
		return err
	}

	cursor := AccountabilityCursor{}

	raw, err := store.Get(accountabilityCursorKey)
	if err != nil {
		return err
	}

	if raw != nil {
		if err := json.Unmarshal(raw, &cursor); err != nil {
			return err
		}
	}

	if cursor.Epoch < 0 {
		return fmt.Errorf("invalid accountability cursor")
	}

	if cursor.Epoch > finalized ||
		cursor.Epoch > completed {
		return nil
	}

	prefix := fmt.Sprintf(
		"performance/%020d/", cursor.Epoch,
	)

	start := []byte(prefix)
	end := []byte(strings.TrimSuffix(prefix, "/") + "0")

	if cursor.After != "" {
		address, err := hex.DecodeString(cursor.After)
		if err != nil || len(address) != 20 {
			return fmt.Errorf("invalid accountability position")
		}

		start = append(
			[]byte(prefix+cursor.After), 0,
		)
	}

	it, err := store.Iterator(start, end)
	if err != nil {
		return err
	}

	addresses := make([][]byte, 0, BlockAccountabilityBudget)

	for it.Valid() &&
		len(addresses) < BlockAccountabilityBudget {

		if err := it.Error(); err != nil {
			it.Close()
			return err
		}

		suffix := strings.TrimPrefix(
			string(it.Key()), prefix,
		)

		address, err := hex.DecodeString(suffix)
		if err != nil || len(address) != 20 {
			it.Close()
			return fmt.Errorf("invalid performance key")
		}

		addresses = append(addresses, address)
		it.Next()
	}

	more := it.Valid()

	if err := it.Close(); err != nil {
		return err
	}

	for _, address := range addresses {
		if _, err := k.recordAccountability(
			cached,
			cursor.Epoch,
			address,
			MinimumParticipationBPS,
		); err != nil {
			return err
		}

		cursor.After = hex.EncodeToString(address)
	}

	if !more {
		if cursor.Epoch == math.MaxInt64 {
			return fmt.Errorf("accountability epoch overflow")
		}

		cursor.Epoch++
		cursor.After = ""
	}

	raw, err = json.Marshal(cursor)
	if err != nil {
		return err
	}

	if err := store.Set(
		accountabilityCursorKey, raw,
	); err != nil {
		return err
	}

	commit()
	return nil
}
