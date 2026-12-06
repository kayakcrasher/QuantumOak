package staking

import (
	"context"
	"fmt"
)

type AccountabilityStatus string

const (
	AccountabilityInactive        AccountabilityStatus = "inactive"
	AccountabilityHealthy         AccountabilityStatus = "healthy"
	AccountabilityUnderperforming AccountabilityStatus = "underperforming"
	AccountabilityUnavailable     AccountabilityStatus = "unavailable"
)

type AccountabilityAssessment struct {
	Performance    PerformanceEligibility
	Status         AccountabilityStatus
	WithholdReward bool
	ReviewRequired bool
}

func ClassifyPerformance(
	performance PerformanceEligibility,
	minimumBPS uint64,
) (AccountabilityAssessment, error) {
	result := AccountabilityAssessment{
		Performance: performance,
	}

	if minimumBPS == 0 ||
		minimumBPS > PerformanceScale {
		return result, fmt.Errorf("invalid accountability threshold")
	}

	record := ValidatorPerformance{
		Epoch:    performance.Epoch,
		Expected: performance.Expected,
		Signed:   performance.Signed,
		Missed:   performance.Missed,
	}

	score, err := record.ParticipationBPS()
	if err != nil {
		return result, err
	}

	eligible, err := record.MeetsParticipation(minimumBPS)
	if err != nil {
		return result, err
	}

	if performance.Epoch < 0 ||
		score != performance.ParticipationBPS ||
		eligible != performance.Eligible {
		return result, fmt.Errorf("inconsistent performance assessment")
	}

	switch {
	case performance.Expected == 0:
		result.Status = AccountabilityInactive
		result.WithholdReward = true

	case performance.Signed == 0:
		result.Status = AccountabilityUnavailable
		result.WithholdReward = true
		result.ReviewRequired = true

	case !eligible:
		result.Status = AccountabilityUnderperforming
		result.WithholdReward = true
		result.ReviewRequired = true

	default:
		result.Status = AccountabilityHealthy
	}

	return result, nil
}

func (k Keeper) AssessValidator(
	ctx context.Context,
	epoch int64,
	address []byte,
	minimumBPS uint64,
) (AccountabilityAssessment, error) {
	performance, err := k.RewardPerformance(
		ctx, epoch, address, minimumBPS,
	)

	if err != nil {
		return AccountabilityAssessment{}, err
	}

	return ClassifyPerformance(
		performance, minimumBPS,
	)
}
