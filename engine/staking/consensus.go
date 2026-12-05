package staking

import (
	"context"
	"encoding/json"
	"errors"

	abci "github.com/cometbft/cometbft/abci/types"
	encoding "github.com/cometbft/cometbft/crypto/encoding"
	"github.com/cometbft/cometbft/crypto/mldsa65"
)

func (k Keeper) BootstrapValidators(
	ctx context.Context,
) ([]ConsensusMember, error) {
	raw, err := k.store.OpenKVStore(ctx).Get(bootstrapKey)
	if err != nil {
		return nil, err
	}

	if raw == nil {
		return nil, errors.New("missing genesis validator baseline")
	}

	var members []ConsensusMember

	if err := json.Unmarshal(raw, &members); err != nil {
		return nil, err
	}

	return members, nil
}

func (k Keeper) ConsensusMembers(
	ctx context.Context,
	candidates []ValidatorCandidate,
) ([]ConsensusMember, error) {
	selected, err := SelectValidators(candidates)
	if err != nil {
		return nil, err
	}

	members := make([]ConsensusMember, 0, len(selected))

	for _, candidate := range selected {
		key, found, err := k.ValidatorKey(
			ctx, candidate.PoolID,
		)
		if err != nil {
			return nil, err
		}

		if !found {
			return nil, errors.New("missing consensus key")
		}

		members = append(members, ConsensusMember{
			PublicKey: key.Key,
			Power:     candidate.Power,
		})
	}

	return members, nil
}

func ConsensusUpdate(
	member ConsensusMember,
) (abci.ValidatorUpdate, error) {
	var result abci.ValidatorUpdate

	if member.Power < 0 ||
		member.Power > MaxConsensusPower {
		return result, errors.New("invalid consensus power")
	}

	key, err := mldsa65.NewPubKeyFromBytes(
		member.PublicKey,
	)
	if err != nil {
		return result, err
	}

	protoKey, err := encoding.PubKeyToProto(key)
	if err != nil {
		return result, err
	}

	result.PubKey = protoKey
	result.Power = member.Power

	return result, nil
}
