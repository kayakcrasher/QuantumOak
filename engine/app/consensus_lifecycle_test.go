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

	// Verify the previous epoch was fully accounted for.
	performanceCtx := a.NewContext(true)

	finalized, err := a.StakingKeeper.FinalizedPerformanceEpoch(
		performanceCtx,
	)
	if err != nil {
		t.Fatal(err)
	}

	if finalized != 0 {
		t.Fatalf("expected finalized epoch 0, got %d", finalized)
	}

	performance, err := a.StakingKeeper.RewardPerformance(
		performanceCtx,
		0,
		bootstrap.PubKey().Address(),
		10000,
	)
	if err != nil {
		t.Fatal(err)
	}

	expected := uint64(f.height - 1)

	if performance.Expected != expected ||
		performance.Signed != expected ||
		performance.Missed != 0 ||
		performance.ParticipationBPS != 10000 ||
		!performance.Eligible {
		t.Fatalf("incorrect finalized performance: %+v", performance)
	}

	_, err = a.StakingKeeper.RewardPerformance(
		performanceCtx,
		1,
		bootstrap.PubKey().Address(),
		10000,
	)
	if err == nil {
		t.Fatal("unfinished epoch accepted for rewards")
	}

	accountabilityEpoch, err :=
		a.StakingKeeper.CompletedAccountabilityEpoch(
			a.NewContext(true),
		)
	if err != nil {
		t.Fatal(err)
	}

	if accountabilityEpoch != 0 {
		t.Fatalf(
			"incorrect accountability watermark: %d",
			accountabilityEpoch,
		)
	}

	history, err := a.StakingKeeper.ValidatorAccountability(
		a.NewContext(true),
		bootstrap.PubKey().Address(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if history.LastEpoch != 0 ||
		history.AssessedEpochs != 1 ||
		history.FailedEpochs != 0 ||
		history.ConsecutiveFailures != 0 ||
		history.LastStatus != staking.AccountabilityHealthy ||
		history.MinimumBPS != staking.MinimumParticipationBPS {
		t.Fatalf("incorrect accountability history: %+v", history)
	}

	if err := a.StakingKeeper.RequireSettlementReady(
		a.NewContext(true), 0,
	); err != nil {
		t.Fatalf("completed epoch rejected: %v", err)
	}

	if err := a.StakingKeeper.RequireSettlementReady(
		a.NewContext(true), 1,
	); err == nil {
		t.Fatal("unfinished settlement accepted")
	}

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

	// Allow stake-backed membership to become effective.
	joined := false

	for i := 0; i < 128; i++ {
		f.block(t)

		members, err := a.StakingKeeper.EffectiveConsensusMembers(
			a.NewContext(true),
		)
		if err != nil {
			t.Fatal(err)
		}

		for _, member := range members {
			if bytes.Equal(member.PublicKey, newKey) {
				joined = true
			}
		}

		if joined {
			break
		}
	}

	if !joined {
		t.Fatal("stake-backed validator failed to join")
	}

	// Enter a complete earning epoch.
	f.now = now.Add(
		2 * time.Duration(monetary.EpochSeconds) * time.Second,
	)
	f.block(t)

	for i := 0; i < 16; i++ {
		f.block(t)
	}

	ctx = a.NewContext(true)

	beforeSupply := a.BankKeeper.GetSupply(
		ctx, monetary.BaseDenom,
	).Amount

	beforeBalance := a.BankKeeper.GetBalance(
		ctx, f.sender, monetary.BaseDenom,
	).Amount

	// Finalize the earning epoch.
	f.now = now.Add(
		3 * time.Duration(monetary.EpochSeconds) * time.Second,
	)

	f.block(t)

	for i := 0; i < 16; i++ {
		f.block(t)
	}

	ctx = a.NewContext(true)

	afterSupply := a.BankKeeper.GetSupply(
		ctx, monetary.BaseDenom,
	).Amount

	afterBalance := a.BankKeeper.GetBalance(
		ctx, f.sender, monetary.BaseDenom,
	).Amount

	expectedReward, err := monetary.EpochIssuance(
		beforeSupply,
		sdkmath.NewInt(100*monetary.AtomsPerQOAK),
		staking.ProtocolRewardBPS,
	)
	if err != nil {
		t.Fatal(err)
	}

	if !expectedReward.IsPositive() {
		t.Fatal("expected positive issuance")
	}

	if !afterSupply.Sub(beforeSupply).Equal(expectedReward) {
		t.Fatalf("incorrect issuance: got %s want %s",
			afterSupply.Sub(beforeSupply), expectedReward)
	}

	if !afterBalance.Sub(beforeBalance).Equal(expectedReward) {
		t.Fatal("earned reward did not reach wallet")
	}

	state, err := a.StakingKeeper.SettlementState(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if state.Epoch != 3 || state.Started {
		t.Fatalf("settlement incomplete: %+v", state)
	}

	// Additional blocks must not repeat the payment.
	for i := 0; i < 16; i++ {
		f.block(t)
	}

	ctx = a.NewContext(true)

	if !a.BankKeeper.GetSupply(
		ctx, monetary.BaseDenom,
	).Amount.Equal(afterSupply) {
		t.Fatal("duplicate monetary issuance")
	}

	if !a.BankKeeper.GetBalance(
		ctx, f.sender, monetary.BaseDenom,
	).Amount.Equal(afterBalance) {
		t.Fatal("duplicate wallet reward")
	}

	t.Logf("Native QOAK reward verified: %s atoms",
		expectedReward.String())

	t.Logf("Verified PQ membership lifecycle: %d -> %d",
		h, h+2)
}
