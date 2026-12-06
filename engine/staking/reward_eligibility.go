package staking

import (
	"context"

	sdkmath "cosmossdk.io/math"
	cmpq "github.com/cometbft/cometbft/crypto/mldsa65"
)

type PoolRewardEligibility struct {
	Epoch         int64
	PoolID        string
	Weight        PoolWeight
	Assessment    AccountabilityAssessment
	EligibleStake sdkmath.Int
	Eligible      bool
	Reason        string
}

func (k Keeper) RewardEligiblePool(
	ctx context.Context,
	poolID string,
	epoch int64,
) (PoolRewardEligibility, error) {
	result := PoolRewardEligibility{
		Epoch:         epoch,
		PoolID:        poolID,
		EligibleStake: sdkmath.ZeroInt(),
	}

	weight, err := k.HistoricalPoolWeight(
		ctx, poolID, epoch,
	)
	if err != nil {
		return result, err
	}

	result.Weight = weight

	if !weight.Active.IsPositive() {
		result.Reason = "no historical active stake"
		return result, nil
	}

	if !weight.Eligible() {
		result.Reason = "insufficient historical pledge"
		return result, nil
	}

	key, found, err := k.ValidatorKey(ctx, poolID)
	if err != nil {
		return result, err
	}

	if !found {
		result.Reason = "validator not registered"
		return result, nil
	}

	consensusKey, err := cmpq.NewPubKeyFromBytes(key.Key)
	if err != nil {
		return result, err
	}

	assessment, err := k.AssessValidator(
		ctx,
		epoch,
		consensusKey.Address(),
		MinimumParticipationBPS,
	)
	if err != nil {
		return result, err
	}

	result.Assessment = assessment

	bootstrap, err := k.BootstrapValidators(ctx)
	if err != nil {
		return result, err
	}

	for _, member := range bootstrap {
		if string(member.PublicKey) == string(key.Key) {
			result.Reason = "bootstrap validator excluded"
			return result, nil
		}
	}

	blocks, err := k.EpochCommittedBlocks(ctx, epoch)
	if err != nil {
		return result, err
	}

	if blocks == 0 ||
		assessment.Performance.Expected != blocks {
		result.Reason = "incomplete epoch membership"
		return result, nil
	}

	if assessment.WithholdReward ||
		assessment.Status != AccountabilityHealthy {
		result.Reason = string(assessment.Status)
		return result, nil
	}

	result.EligibleStake = weight.Active
	result.Eligible = true
	result.Reason = "qualified"

	return result, nil
}
