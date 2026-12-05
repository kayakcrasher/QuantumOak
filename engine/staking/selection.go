package staking

import (
	"errors"
	"sort"
)

const MaxActiveValidators = 100

type ValidatorCandidate struct {
	PoolID string
	Power  int64
}

func SelectValidators(
	candidates []ValidatorCandidate,
) ([]ValidatorCandidate, error) {
	selected := make([]ValidatorCandidate, 0)
	seen := make(map[string]bool)

	for _, candidate := range candidates {
		if candidate.PoolID == "" ||
			candidate.Power < 0 ||
			candidate.Power > MaxConsensusPower {
			return nil, errors.New("invalid validator candidate")
		}

		if seen[candidate.PoolID] {
			return nil, errors.New("duplicate validator candidate")
		}

		seen[candidate.PoolID] = true

		if candidate.Power > 0 {
			selected = append(selected, candidate)
		}
	}

	sort.Slice(selected, func(i, j int) bool {
		if selected[i].Power == selected[j].Power {
			return selected[i].PoolID < selected[j].PoolID
		}

		return selected[i].Power > selected[j].Power
	})

	if len(selected) > MaxActiveValidators {
		selected = selected[:MaxActiveValidators]
	}

	var total int64

	for _, candidate := range selected {
		if candidate.Power > MaxConsensusPower-total {
			return nil, errors.New("aggregate voting power exceeded")
		}

		total += candidate.Power
	}

	return selected, nil
}
