package staking

import "fmt"

func membershipPower(
	members []ConsensusMember,
) (map[string]int64, int64, error) {
	powers := make(map[string]int64)
	var total int64

	if len(members) == 0 ||
		len(members) > MaxActiveValidators {
		return nil, 0, fmt.Errorf("invalid membership size")
	}

	for _, member := range members {
		key := string(member.PublicKey)

		if len(key) == 0 ||
			member.Power <= 0 ||
			member.Power > MaxConsensusPower-total {
			return nil, 0, fmt.Errorf("invalid membership power")
		}

		if _, exists := powers[key]; exists {
			return nil, 0, fmt.Errorf("duplicate consensus identity")
		}

		powers[key] = member.Power
		total += member.Power
	}

	return powers, total, nil
}

func SafeConsensusTransition(
	previous, next []ConsensusMember,
) (bool, error) {
	old, oldTotal, err := membershipPower(previous)
	if err != nil {
		return false, err
	}

	proposed, newTotal, err := membershipPower(next)
	if err != nil {
		return false, err
	}

	var oldRetained, newRetained int64

	for key, power := range old {
		if newPower, exists := proposed[key]; exists {
			shared := power
			if newPower < shared {
				shared = newPower
			}
			oldRetained += shared
			newRetained += shared
		}
	}

	return oldRetained*3 > oldTotal*2 &&
		newRetained*3 > newTotal*2, nil
}
