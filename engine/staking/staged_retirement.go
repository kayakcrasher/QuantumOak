package staking

import (
	"bytes"
	"sort"
)

func StageValidatorRetirement(
	previous, target []ConsensusMember,
) ([]ConsensusMember, error) {
	if _, _, err := membershipPower(previous); err != nil {
		return nil, err
	}

	desired, _, err := membershipPower(target)
	if err != nil {
		return nil, err
	}

	current := append([]ConsensusMember(nil), previous...)

	sort.Slice(current, func(i, j int) bool {
		if current[i].Power != current[j].Power {
			return current[i].Power < current[j].Power
		}

		return bytes.Compare(
			current[i].PublicKey,
			current[j].PublicKey,
		) < 0
	})

	for i, member := range current {
		if _, retained := desired[string(member.PublicKey)]; retained {
			continue
		}

		if len(current) <= 1 {
			break
		}

		candidate := make(
			[]ConsensusMember, 0, len(current)-1,
		)

		candidate = append(candidate, current[:i]...)
		candidate = append(candidate, current[i+1:]...)

		allowed, err := SafeConsensusTransition(
			previous, candidate,
		)
		if err != nil {
			return nil, err
		}

		if allowed {
			return candidate, nil
		}
	}

	return current, nil
}
