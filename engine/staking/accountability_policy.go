package staking

// Development-network policy.
// Changes require a coordinated protocol upgrade.
const MinimumParticipationBPS uint64 = 9500

func ValidAccountabilityStatus(
	status AccountabilityStatus,
) bool {
	switch status {
	case AccountabilityInactive,
		AccountabilityHealthy,
		AccountabilityUnderperforming,
		AccountabilityUnavailable:
		return true
	default:
		return false
	}
}
