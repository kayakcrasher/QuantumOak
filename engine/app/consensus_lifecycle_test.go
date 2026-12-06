package app

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"

	abci "github.com/cometbft/cometbft/abci/types"
	encoding "github.com/cometbft/cometbft/crypto/encoding"
	cmpq "github.com/cometbft/cometbft/crypto/mldsa65"
	cmttypes "github.com/cometbft/cometbft/types"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/genesis"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
	"github.com/kayakcrasher/QuantumOak/engine/wallet"
)

func TestPQConsensusActivationLifecycle(t *testing.T) {
	db := dbm.NewMemDB()
	t.Cleanup(func() { db.Close() })

	a, err := New(log.NewNopLogger(), db)
	if err != nil {
		t.Fatal(err)
	}

	owner, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	bootstrap, err := cmpq.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	entrant, err := cmpq.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	oldKey := bootstrap.PubKey().Bytes()
	newKey := entrant.PubKey().Bytes()

	initial, err := staking.ConsensusUpdate(
		staking.ConsensusMember{
			PublicKey: oldKey,
			Power:     400,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	pub := owner.PubKey().(*mldsa65.PubKey)

	raw, err := json.Marshal(GenesisDocument{
		StakeConsensus: true,
		Allocations: []genesis.Allocation{
			{PublicKey: pub.Key, Atoms: initialFunds},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	now := time.Unix(1800000000, 0).UTC()

	params := cmttypes.DefaultConsensusParams()
	params.Validator.PubKeyTypes = []string{"ml-dsa-65"}
	params.Block.MaxGas = 20_000_000
	cp := params.ToProto()

	_, err = a.InitChain(&abci.RequestInitChain{
		ChainId:         network.ChainID,
		InitialHeight:   1,
		Time:            now,
		AppStateBytes:   raw,
		ConsensusParams: &cp,
		Validators:      []abci.ValidatorUpdate{initial},
	})
	if err != nil {
		t.Fatal(err)
	}

	f := &executionFixture{
		app:    a,
		key:    &owner,
		sender: sdk.AccAddress(pub.Address()),
		now:    now,
	}

	f.block(t)

	account := a.AccountKeeper.GetAccount(
		a.NewContext(true), f.sender,
	)
	if account == nil {
		t.Fatal("missing operator account")
	}

	w := wallet.StakeWallet{
		Config:        a.TxConfig,
		Key:           &owner,
		ChainID:       network.ChainID,
		AccountNumber: account.GetAccountNumber(),
		Fee:           coins(txpolicy.MinFeeAtoms),
		Gas:           1_000_000,
	}

	submit := func(raw []byte, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		result := f.block(t, raw)
		if len(result.TxResults) != 1 ||
			result.TxResults[0].Code != 0 {
			t.Fatalf("staking transaction failed: %v",
				result.TxResults)
		}
		w.Sequence++
	}

	submit(w.RegisterPool("New Oak", "community", 200))

	proof, err := wallet.CreateValidatorProof(
		entrant, network.ChainID, f.sender.String(),
	)
	if err != nil {
		t.Fatal(err)
	}

	submit(w.RegisterValidator(
		f.sender.String(),
		proof.PublicKey,
		proof.Signature,
	))

	submit(w.Delegate(
		f.sender.String(),
		sdkmath.NewInt(100*monetary.AtomsPerQOAK),
		1,
	))

	f.now = now.Add(
		time.Duration(monetary.EpochSeconds) * time.Second,
	)

	f.block(t)

	raw, err = w.ValidatorReady(true)
	if err != nil {
		t.Fatal(err)
	}

	result := f.block(t, raw)

	if len(result.TxResults) != 1 {
		t.Fatal("missing readiness result")
	}

	if result.TxResults[0].Code != 0 {
		t.Fatal(result.TxResults[0].Log)
	}

	w.Sequence++
	h := f.height

	if len(result.ValidatorUpdates) == 0 {
		t.Fatal("missing validator updates")
	}

	for _, update := range result.ValidatorUpdates {
		key, err := encoding.PubKeyFromProto(update.PubKey)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(key.Bytes(), oldKey) &&
			!bytes.Equal(key.Bytes(), newKey) {
			t.Fatal("unexpected consensus key")
		}
	}

	ctx := a.NewContext(true)

	pending, found, err :=
		a.StakingKeeper.PendingTransition(ctx)

	if err != nil || !found {
		t.Fatalf("missing pending transition: %v", err)
	}

	if pending.SubmittedHeight != h ||
		pending.EffectiveHeight != h+2 {
		t.Fatal("incorrect activation schedule")
	}

	assertBootstrap := func() {
		t.Helper()
		members, err :=
			a.StakingKeeper.EffectiveConsensusMembers(
				a.NewContext(true),
			)
		if err != nil {
			t.Fatal(err)
		}
		if len(members) != 1 ||
			members[0].Power != 400 ||
			!bytes.Equal(members[0].PublicKey, oldKey) {
			t.Fatal("premature membership activation")
		}
	}

	assertBootstrap()

	result = f.block(t)

	if len(result.ValidatorUpdates) != 0 {
		t.Fatal("overlapping validator updates")
	}

	assertBootstrap()

	f.block(t)

	effective, err :=
		a.StakingKeeper.EffectiveConsensusMembers(
			a.NewContext(true),
		)
	if err != nil {
		t.Fatal(err)
	}

	got, err := json.Marshal(effective)
	if err != nil {
		t.Fatal(err)
	}

	want, err := json.Marshal(pending.Members)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, want) {
		t.Fatal("scheduled membership not activated at H+2")
	}

	t.Logf("Verified PQ membership lifecycle: %d -> %d",
		h, h+2)
}
