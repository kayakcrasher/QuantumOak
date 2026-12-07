package staking

import (
	"bytes"
	"sort"
)

func PlanConsensusTransition(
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

	sort.Slice(current, func(i, j int) bool {
		return bytes.Compare(
			current[i].PublicKey,
			current[j].PublicKey,
		) < 0
	})

	desired, _, err := membershipPower(target)
	if err != nil {
		return nil, false, err
	}

	_, total, err := membershipPower(current)
	if err != nil {
		return nil, false, err
	}

	budget := (total - 1) / 3

	admitted, _, err := StageConsensusTransition(
		previous, target,
	)
	if err != nil {
		return nil, false, err
	}

	if len(admitted) > len(previous) {
		return admitted, false, nil
	}

	for i, member := range current {
		goal := desired[string(member.PublicKey)]

		if goal == 0 {
			goal = 1
		}

		if goal == member.Power {
			continue
		}

		delta := goal - member.Power

		if delta > budget {
			delta = budget
		}

		if delta < -budget {
			delta = -budget
		}

		if delta == 0 {
			continue
		}

		candidate := append(
			[]ConsensusMember(nil), current...,
		)

		candidate[i].Power += delta

		allowed, err := SafeConsensusTransition(
			previous, candidate,
		)
		if err != nil {
			return nil, false, err
		}

		if allowed {
			return candidate, false, nil
		}
	}

	retired, err := StageValidatorRetirement(
		previous, target,
	)
	if err != nil {
		return nil, false, err
	}

	if len(retired) < len(previous) {
		return retired, false, nil
	}

	return StageConsensusTransition(previous, target)
}
