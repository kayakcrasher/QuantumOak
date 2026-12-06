package staking

import (
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	cmpq "github.com/cometbft/cometbft/crypto/mldsa65"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
)

func TestStrictPerformanceMembership(t *testing.T) {
	key, err := cmpq.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	pub := key.PubKey()

	members := []ConsensusMember{
		{PublicKey: pub.Bytes(), Power: 100},
	}

	vote := abci.VoteInfo{
		Validator: abci.Validator{
			Address: pub.Address(),
			Power:   100,
		},
		BlockIdFlag: cmtproto.BlockIDFlagCommit,
	}

	if err := ValidatePerformanceMembership(
		members, []abci.VoteInfo{vote},
	); err != nil {
		t.Fatal(err)
	}

	if ValidatePerformanceMembership(
		members, nil,
	) == nil {
		t.Fatal("empty membership accepted")
	}

	if ValidatePerformanceMembership(
		members, []abci.VoteInfo{vote, vote},
	) == nil {
		t.Fatal("duplicate membership accepted")
	}

	wrong := vote
	wrong.Validator.Power = 101

	if ValidatePerformanceMembership(
		members, []abci.VoteInfo{wrong},
	) == nil {
		t.Fatal("incorrect power accepted")
	}

	wrong = vote
	wrong.Validator.Address = make([]byte, 20)

	if ValidatePerformanceMembership(
		members, []abci.VoteInfo{wrong},
	) == nil {
		t.Fatal("unknown validator accepted")
	}
}
