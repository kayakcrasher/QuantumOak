package staking

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
)

func (k Keeper) QueueBatch(
	ctx context.Context,
	kind QueueKind,
	epoch int64,
	limit int,
) ([]QueueEntry, error) {
	if !kind.Valid() || epoch < 1 {
		return nil, errors.New("invalid queue")
	}

	if err := ValidateBatchLimit(limit); err != nil {
		return nil, err
	}

	prefix := queuePrefix(kind, epoch)
	start := []byte(prefix)
	end := []byte(prefix[:len(prefix)-1] + "0")

	it, err := k.store.OpenKVStore(ctx).Iterator(start, end)
	if err != nil {
		return nil, err
	}
	defer it.Close()

	entries := make([]QueueEntry, 0, limit)

	for ; it.Valid() && len(entries) < limit; it.Next() {
		var entry QueueEntry

		if err := json.Unmarshal(it.Value(), &entry); err != nil {
			return nil, err
		}

		if entry.Kind != kind ||
			entry.Epoch != epoch ||
			entry.Owner == "" ||
			!bytes.Equal(it.Key(), queueKey(entry)) {
			return nil, errors.New("corrupt queue entry")
		}

		entries = append(entries, entry)
	}

	if err := it.Error(); err != nil {
		return nil, err
	}

	return entries, nil
}
