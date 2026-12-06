package staking

import (
	"bytes"
	"sort"
)

func StageConsensusTransition(
	previous, target []ConsensusMember,
) ([]ConsensusMember, bool, error) {
	safe, err := SafeConsensusTransition(previous, target)
	if err != nil {
		return nil, false, err
	}

	if safe {
		return target, true, nil
	}

	current := append([]ConsensusMember(nil), previous...)

	desired := append([]ConsensusMember(nil), target...)

	sort.Slice(desired, func(i, j int) bool {
		return bytes.Compare(
			desired[i].PublicKey,
			desired[j].PublicKey,
		) < 0
	})

	_, total, err := membershipPower(current)
	if err != nil {
		return nil, false, err
	}

	budget := (total - 1) / 3

	for _, member := range desired {
		exists := false

		for _, existing := range current {
			if bytes.Equal(
				existing.PublicKey,
				member.PublicKey,
			) {
				exists = true
				break
			}
		}

		if exists {
			continue
		}

		if len(current) >= MaxActiveValidators ||
			budget == 0 {
			break
		}

		power := member.Power

		if power > budget {
			power = budget
		}

		if power > MaxConsensusPower-total {
			power = MaxConsensusPower - total
		}

		if power <= 0 {
			break
		}

		candidate := append(
			append([]ConsensusMember(nil), current...),
			ConsensusMember{
				PublicKey: member.PublicKey,
				Power:     power,
			},
		)

		allowed, err := SafeConsensusTransition(
			previous, candidate,
		)
		if err != nil {
			return nil, false, err
		}

		if !allowed {
			continue
		}

		current = candidate
		budget -= power
		total += power
	}

	sort.Slice(current, func(i, j int) bool {
		return bytes.Compare(
			current[i].PublicKey,
			current[j].PublicKey,
		) < 0
	})

	return current, false, nil
}
