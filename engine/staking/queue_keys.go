package staking

import (
	"encoding/json"
	"fmt"
)

type QueueEntry struct {
	Kind  QueueKind
	Epoch int64
	Owner string
	Nonce uint64
}

func queuePrefix(kind QueueKind, epoch int64) string {
	return fmt.Sprintf("queue/%s/%020d/", kind, epoch)
}

func queueKey(entry QueueEntry) []byte {
	identity, _ := json.Marshal(struct {
		Owner string
		Nonce uint64
	}{entry.Owner, entry.Nonce})

	return append(
		[]byte(queuePrefix(entry.Kind, entry.Epoch)),
		identity...,
	)
}

func queueCountKey(kind QueueKind, epoch int64) string {
	return fmt.Sprintf(
		"index/queue/%s/%020d", kind, epoch,
	)
}
