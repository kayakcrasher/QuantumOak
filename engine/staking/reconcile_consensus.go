package staking

import (
	"encoding/hex"
	"errors"

	abci "github.com/cometbft/cometbft/abci/types"
)

func ReconcileConsensus(
	previous, next []ConsensusMember,
) ([]abci.ValidatorUpdate, error) {
	old := make([]ValidatorCandidate, 0, len(previous))
	current := make([]ValidatorCandidate, 0, len(next))

	for _, member := range previous {
		if _, err := ConsensusUpdate(member); err != nil {
			return nil, err
		}

		old = append(old, ValidatorCandidate{
			PoolID: hex.EncodeToString(member.PublicKey),
			Power:  member.Power,
		})
	}

	for _, member := range next {
		if _, err := ConsensusUpdate(member); err != nil {
			return nil, err
		}

		current = append(current, ValidatorCandidate{
			PoolID: hex.EncodeToString(member.PublicKey),
			Power:  member.Power,
		})
	}

	changes, err := ValidatorChanges(old, current)
	if err != nil {
		return nil, err
	}

	updates := make([]abci.ValidatorUpdate, 0, len(changes))

	for _, change := range changes {
		raw, err := hex.DecodeString(change.PoolID)
		if err != nil {
			return nil, errors.New("invalid consensus identity")
		}

		update, err := ConsensusUpdate(ConsensusMember{
			PublicKey: raw,
			Power:     change.Power,
		})
		if err != nil {
			return nil, err
		}

		updates = append(updates, update)
	}

	return updates, nil
}
