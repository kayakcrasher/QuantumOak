package staking

import (
	"context"
	"fmt"
)

type PerformanceEligibility struct {
	Epoch            int64
	Expected         uint64
	Signed           uint64
	Missed           uint64
	ParticipationBPS uint64
	Eligible         bool
}

func (k Keeper) RewardPerformance(
	ctx context.Context,
	epoch int64,
	address []byte,
	minimumBPS uint64,
) (PerformanceEligibility, error) {
	result := PerformanceEligibility{Epoch: epoch}

	if epoch < 0 || minimumBPS > PerformanceScale {
		return result, fmt.Errorf("invalid reward parameters")
	}

	enabled, err := k.StakeConsensusEnabled(ctx)
	if err != nil {
		return result, err
	}

	if !enabled {
		return result, fmt.Errorf("stake consensus disabled")
	}

	finalized, err := k.FinalizedPerformanceEpoch(ctx)
	if err != nil {
		return result, err
	}

	if epoch > finalized {
		return result, fmt.Errorf("performance not finalized")
	}

	completed, err := k.CompletedEpoch(ctx)
	if err != nil {
		return result, err
	}

	if epoch > completed {
		return result, fmt.Errorf("staking epoch incomplete")
	}

	record, err := k.ValidatorPerformance(
		ctx, epoch, address,
	)
	if err != nil {
		return result, err
	}

	score, err := record.ParticipationBPS()
	if err != nil {
		return result, err
	}

	eligible, err := record.MeetsParticipation(minimumBPS)
	if err != nil {
		return result, err
	}

	result.Expected = record.Expected
	result.Signed = record.Signed
	result.Missed = record.Missed
	result.ParticipationBPS = score
	result.Eligible = eligible

	return result, nil
}
