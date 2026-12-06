package staking

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

type AccountabilityHistory struct {
	LastEpoch           int64
	AssessedEpochs      uint64
	FailedEpochs        uint64
	ConsecutiveFailures uint64
	LastStatus          AccountabilityStatus
	MinimumBPS          uint64
}

func accountabilityKey(address []byte) []byte {
	return []byte(
		"accountability/" + hex.EncodeToString(address),
	)
}

func (k Keeper) ValidatorAccountability(
	ctx context.Context,
	address []byte,
) (AccountabilityHistory, error) {
	result := AccountabilityHistory{LastEpoch: -1}

	if len(address) != 20 {
		return result, fmt.Errorf("invalid validator address")
	}

	raw, err := k.store.OpenKVStore(ctx).
		Get(accountabilityKey(address))

	if err != nil || raw == nil {
		return result, err
	}

	if err := json.Unmarshal(raw, &result); err != nil {
		return result, err
	}

	if result.LastEpoch < 0 ||
		result.AssessedEpochs == 0 ||
		result.FailedEpochs > result.AssessedEpochs ||
		result.ConsecutiveFailures > result.FailedEpochs ||
		!ValidAccountabilityStatus(result.LastStatus) ||
		!ValidAccountabilityStatus(result.LastStatus) ||
		result.MinimumBPS == 0 ||
		result.MinimumBPS > PerformanceScale {
		return result, fmt.Errorf("invalid accountability history")
	}

	return result, nil
}

func (k Keeper) RecordAccountability(
	ctx sdk.Context,
	epoch int64,
	address []byte,
	minimumBPS uint64,
) (AccountabilityHistory, error) {
	if minimumBPS != MinimumParticipationBPS {
		return AccountabilityHistory{}, fmt.Errorf(
			"accountability threshold violates protocol policy",
		)
	}

	if minimumBPS != MinimumParticipationBPS {
		return AccountabilityHistory{}, fmt.Errorf(
			"accountability threshold violates protocol policy",
		)
	}

	cached, commit := ctx.CacheContext()

	history, err := k.ValidatorAccountability(
		cached, address,
	)
	if err != nil {
		return history, err
	}

	if epoch <= history.LastEpoch {
		return history, fmt.Errorf("accountability epoch already assessed")
	}

	if history.LastEpoch >= 0 {
		if epoch-history.LastEpoch != 1 {
			return history, fmt.Errorf("accountability epoch gap")
		}

		if minimumBPS != history.MinimumBPS {
			return history, fmt.Errorf("accountability threshold changed")
		}
	}

	assessment, err := k.AssessValidator(
		cached, epoch, address, minimumBPS,
	)
	if err != nil {
		return history, err
	}

	if history.AssessedEpochs == math.MaxUint64 {
		return history, fmt.Errorf("accountability counter overflow")
	}

	history.LastEpoch = epoch
	history.LastStatus = assessment.Status
	history.MinimumBPS = minimumBPS
	history.AssessedEpochs++

	if assessment.ReviewRequired {
		history.FailedEpochs++
		history.ConsecutiveFailures++
	} else if assessment.Status == AccountabilityHealthy {
		history.ConsecutiveFailures = 0
	}

	raw, err := json.Marshal(history)
	if err != nil {
		return history, err
	}

	if err := k.store.OpenKVStore(cached).
		Set(accountabilityKey(address), raw); err != nil {
		return history, err
	}

	commit()
	return history, nil
}
