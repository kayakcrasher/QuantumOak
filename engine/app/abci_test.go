package app

import (
	"encoding/json"
	"testing"
	"time"

	"cosmossdk.io/log/v2"

	abci "github.com/cometbft/cometbft/abci/types"
	cmttypes "github.com/cometbft/cometbft/types"

	dbm "github.com/cosmos/cosmos-db"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/genesis"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
)

func TestABCIInitAndCommit(t *testing.T) {
	db := dbm.NewMemDB()
	defer db.Close()

	a, err := New(log.NewNopLogger(), db)
	if err != nil {
		t.Fatal(err)
	}

	key, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	pub := key.PubKey().(*mldsa65.PubKey)

	amount := int64(500) * monetary.AtomsPerQOAK

	raw, err := json.Marshal(GenesisDocument{
		Allocations: []genesis.Allocation{
			{
				PublicKey: pub.Key,
				Atoms:     amount,
			},
		},
	})

	if err != nil {
		t.Fatal(err)
	}

	now := time.Unix(1800000000, 0).UTC()

	params := cmttypes.DefaultConsensusParams()
	params.Validator.PubKeyTypes = []string{
		"ml-dsa-65",
	}

	protoParams := params.ToProto()

	_, err = a.InitChain(&abci.RequestInitChain{
		ChainId:         network.ChainID,
		Time:            now,
		InitialHeight:   1,
		AppStateBytes:   raw,
		ConsensusParams: &protoParams,
	})

	if err != nil {
		t.Fatal(err)
	}

	_, err = a.FinalizeBlock(
		&abci.RequestFinalizeBlock{
			Height: 1,
			Time:   now.Add(5 * time.Second),
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	_, err = a.Commit()
	if err != nil {
		t.Fatal(err)
	}

	if a.LastBlockHeight() != 1 {
		t.Fatal("incorrect committed height")
	}

	if len(a.LastCommitID().Hash) == 0 {
		t.Fatal("missing committed state hash")
	}

	ctx := a.NewContext(true)

	balance := a.BankKeeper.GetBalance(
		ctx,
		sdk.AccAddress(pub.Address()),
		monetary.BaseDenom,
	)

	if balance.Amount.Int64() != amount {
		t.Fatalf("incorrect committed balance: %s", balance)
	}

	t.Log("PASS: 500 QOAK committed at block 1")
}
