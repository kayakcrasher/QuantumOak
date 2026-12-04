package staking

import "errors"

type QueueKind string

const (
	ActivationQueue   QueueKind = "activate"
	DeactivationQueue QueueKind = "deactivate"

	MaxBatchOperations     = 8192
	DefaultBatchOperations = 128
	MaxScheduledPerEpoch   = 100000
)

func (q QueueKind) Valid() bool {
	return q == ActivationQueue ||
		q == DeactivationQueue
}

func ValidateBatchLimit(limit int) error {
	if limit < 1 || limit > MaxBatchOperations {
		return errors.New("invalid batch limit")
	}

	return nil
}
