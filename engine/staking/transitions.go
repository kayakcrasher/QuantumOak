package staking

import (
	"errors"
	"sort"
)

func ValidatorChanges(
	previous, next []ValidatorCandidate,
) ([]ValidatorCandidate, error) {
	old := make(map[string]int64)
	current := make(map[string]int64)

	for _, group := range []struct {
		entries []ValidatorCandidate
		index   map[string]int64
	}{
		{previous, old},
		{next, current},
	} {
		var total int64

		if len(group.entries) > MaxActiveValidators {
			return nil, errors.New("too many validators")
		}

		for _, v := range group.entries {
			if v.PoolID == "" || v.Power <= 0 ||
				v.Power > MaxConsensusPower-total {
				return nil, errors.New("invalid validator set")
			}

			if _, exists := group.index[v.PoolID]; exists {
				return nil, errors.New("duplicate validator")
			}

			group.index[v.PoolID] = v.Power
			total += v.Power
		}
	}

	if len(current) == 0 {
		return nil, errors.New("empty next validator set")
	}

	changes := make([]ValidatorCandidate, 0)

	for id, power := range current {
		if old[id] != power {
			changes = append(changes, ValidatorCandidate{
				PoolID: id,
				Power:  power,
			})
		}
	}

	for id := range old {
		if _, exists := current[id]; !exists {
			changes = append(changes, ValidatorCandidate{
				PoolID: id,
				Power:  0,
			})
		}
	}

	sort.Slice(changes, func(i, j int) bool {
		return changes[i].PoolID < changes[j].PoolID
	})

	return changes, nil
}
