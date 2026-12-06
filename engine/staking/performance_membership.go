package staking

import (
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cometbft/cometbft/crypto/mldsa65"
)

func ValidatePerformanceMembership(
	members []ConsensusMember,
	votes []abci.VoteInfo,
) error {
	if _, _, err := membershipPower(members); err != nil {
		return err
	}

	if len(votes) != len(members) {
		return fmt.Errorf("incomplete voting membership")
	}

	expected := make(map[string]int64, len(members))

	for _, member := range members {
		key, err := mldsa65.NewPubKeyFromBytes(
			member.PublicKey,
		)
		if err != nil {
			return err
		}

		address := string(key.Address())

		if _, exists := expected[address]; exists {
			return fmt.Errorf("duplicate consensus address")
		}

		expected[address] = member.Power
	}

	for _, vote := range votes {
		address := string(vote.Validator.Address)

		power, found := expected[address]

		if !found {
			return fmt.Errorf("unexpected or duplicate voter")
		}

		if power != vote.Validator.Power {
			return fmt.Errorf("incorrect validator voting power")
		}

		delete(expected, address)
	}

	if len(expected) != 0 {
		return fmt.Errorf("missing expected validators")
	}

	return nil
}
