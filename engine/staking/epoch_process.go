package staking

import (
	"errors"
	"math"
	"strconv"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type EpochProgress struct {
	Epoch     int64
	Processed int
	Complete  bool
}

func (k Keeper) ProcessEpoch(
	ctx sdk.Context,
	epoch int64,
	limit int,
) (EpochProgress, error) {
	result := EpochProgress{Epoch: epoch}

	if err := ValidateBatchLimit(limit); err != nil {
		return EpochProgress{Epoch: epoch}, err
	}

	cached, commit := ctx.CacheContext()

	completed, err := k.CompletedEpoch(cached)
	if err != nil {
		return EpochProgress{Epoch: epoch}, err
	}

	if completed == math.MaxInt64 ||
		epoch != completed+1 {
		return EpochProgress{Epoch: epoch}, errors.New("nonsequential epoch")
	}

	processing, err := k.ProcessingEpoch(cached)
	if err != nil {
		return EpochProgress{Epoch: epoch}, err
	}

	if processing != 0 && processing != epoch {
		return EpochProgress{Epoch: epoch}, errors.New("epoch already processing")
	}

	store := k.store.OpenKVStore(cached)

	if err := store.Set(
		[]byte("index/epoch/processing"),
		[]byte(strconv.FormatInt(epoch, 10)),
	); err != nil {
		return EpochProgress{Epoch: epoch}, err
	}

	for _, kind := range []QueueKind{
		ActivationQueue, DeactivationQueue,
	} {
		remaining := limit - result.Processed

		if remaining == 0 {
			break
		}

		entries, err := k.QueueBatch(
			cached, kind, epoch, remaining,
		)
		if err != nil {
			return EpochProgress{Epoch: epoch}, err
		}

		for _, entry := range entries {
			if err := k.consume(cached, entry); err != nil {
				return EpochProgress{Epoch: epoch}, err
			}
			result.Processed++
		}
	}

	a, err := k.QueueDepth(
		cached, ActivationQueue, epoch,
	)
	if err != nil {
		return EpochProgress{Epoch: epoch}, err
	}

	d, err := k.QueueDepth(
		cached, DeactivationQueue, epoch,
	)
	if err != nil {
		return EpochProgress{Epoch: epoch}, err
	}

	if a == 0 && d == 0 {
		if err := store.Set(
			[]byte("index/epoch/completed"),
			[]byte(strconv.FormatInt(epoch, 10)),
		); err != nil {
			return EpochProgress{Epoch: epoch}, err
		}

		if err := store.Delete(
			[]byte("index/epoch/processing"),
		); err != nil {
			return EpochProgress{Epoch: epoch}, err
		}

		result.Complete = true
	}

	commit()
	return result, nil
}
