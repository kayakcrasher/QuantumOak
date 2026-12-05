package staking

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"

	abci "github.com/cometbft/cometbft/abci/types"
	encoding "github.com/cometbft/cometbft/crypto/encoding"
	"github.com/cometbft/cometbft/crypto/mldsa65"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var bootstrapKey = []byte("validator/bootstrap")

type ConsensusMember struct {
	PublicKey []byte
	Power     int64
}

func (k Keeper) InitBootstrapValidators(
	ctx sdk.Context,
	validators []abci.ValidatorUpdate,
) error {
	store := k.store.OpenKVStore(ctx)

	exists, err := store.Has(bootstrapKey)
	if err != nil {
		return err
	}
	if exists {
		return errors.New("bootstrap already initialized")
	}

	if len(validators) > MaxActiveValidators {
		return errors.New("too many genesis validators")
	}

	members := make([]ConsensusMember, 0)
	seen := make(map[string]bool)
	var total int64

	for _, v := range validators {
		key, err := encoding.PubKeyFromProto(v.PubKey)
		if err != nil {
			return err
		}

		pq, ok := key.(mldsa65.PubKey)
		if !ok {
			return errors.New("genesis requires ML-DSA-65")
		}

		id := hex.EncodeToString(pq.Bytes())

		if seen[id] || v.Power <= 0 ||
			v.Power > MaxConsensusPower-total {
			return errors.New("invalid genesis validator")
		}

		seen[id] = true
		total += v.Power

		members = append(members, ConsensusMember{
			PublicKey: pq.Bytes(),
			Power:     v.Power,
		})
	}

	sort.Slice(members, func(i, j int) bool {
		return string(members[i].PublicKey) <
			string(members[j].PublicKey)
	})

	raw, err := json.Marshal(members)
	if err != nil {
		return err
	}

	return store.Set(bootstrapKey, raw)
}
