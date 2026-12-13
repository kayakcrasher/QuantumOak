package app

import (
	cmpq "github.com/cometbft/cometbft/crypto/mldsa65"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"

	"encoding/json"
	"testing"
	"time"

	"cosmossdk.io/log/v2"

	abci "github.com/cometbft/cometbft/abci/types"
	cmttypes "github.com/cometbft/cometbft/types"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/gogoproto/proto"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"

	sdk "github.com/cosmos/cosmos-sdk/types"
	txtypes "github.com/cosmos/cosmos-sdk/types/tx"

	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

	"github.com/kayakcrasher/QuantumOak/engine/genesis"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
	"github.com/kayakcrasher/QuantumOak/engine/treasury"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
	"github.com/kayakcrasher/QuantumOak/engine/wallet"
)

const initialFunds int64 = 1000 * monetary.AtomsPerQOAK
const transferFunds int64 = 10 * monetary.AtomsPerQOAK

type executionFixture struct {
	app       *Application
	key       cryptotypes.PrivKey
	sender    sdk.AccAddress
	recipient sdk.AccAddress
	number    uint64
	height    int64
	now       time.Time
}

func newExecutionFixture(t testing.TB) *executionFixture {
	t.Helper()
	return newFundedFixture(t, initialFunds)
}

func newFundedFixture(t testing.TB, funds int64) *executionFixture {
	t.Helper()

	return newDatabaseFixture(t, funds, dbm.NewMemDB())
}

func newDatabaseFixture(
	t testing.TB,
	funds int64,
	db dbm.DB,
) *executionFixture {
	t.Helper()
	t.Cleanup(func() { db.Close() })

	a, err := New(log.NewNopLogger(), db)
	if err != nil {
		t.Fatal(err)
	}

	key, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	recipient, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	pub := key.PubKey().(*mldsa65.PubKey)

	raw, err := json.Marshal(GenesisDocument{
		Allocations: []genesis.Allocation{
			{
				PublicKey: pub.Key,
				Atoms:     funds,
			},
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
	})

	if err != nil {
		t.Fatal(err)
	}

	f := &executionFixture{
		app:       a,
		key:       &key,
		sender:    sdk.AccAddress(pub.Address()),
		recipient: sdk.AccAddress(recipient.PubKey().Address()),
		now:       now,
	}

	f.block(t)

	account := a.AccountKeeper.GetAccount(
		a.NewContext(true),
		f.sender,
	)

	if account == nil {
		t.Fatal("missing funded account")
	}

	f.number = account.GetAccountNumber()

	return f
}

func coins(atoms int64) sdk.Coins {
	return sdk.NewCoins(
		sdk.NewInt64Coin(monetary.BaseDenom, atoms),
	)
}

func (f *executionFixture) committedVotes(
	t testing.TB,
) []abci.VoteInfo {
	t.Helper()

	if f.height == 0 {
		return nil
	}

	ctx := f.app.NewContext(true)

	enabled, err := f.app.StakingKeeper.StakeConsensusEnabled(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if !enabled {
		return nil
	}

	members, err := f.app.StakingKeeper.EffectiveConsensusMembers(ctx)
	if err != nil {
		t.Fatal(err)
	}

	votes := make([]abci.VoteInfo, 0, len(members))

	for _, member := range members {
		key, err := cmpq.NewPubKeyFromBytes(member.PublicKey)
		if err != nil {
			t.Fatal(err)
		}

		votes = append(votes, abci.VoteInfo{
			Validator: abci.Validator{
				Address: key.Address(),
				Power:   member.Power,
			},
			BlockIdFlag: cmtproto.BlockIDFlagCommit,
		})
	}

	return votes
}

func (f *executionFixture) block(
	t testing.TB,
	transactions ...[]byte,
) *abci.ResponseFinalizeBlock {
	t.Helper()

	votes := f.committedVotes(t)
	f.height++
	f.now = f.now.Add(5 * time.Second)

	response, err := f.app.FinalizeBlock(
		&abci.RequestFinalizeBlock{
			Height: f.height,
			Time:   f.now,
			Txs:    transactions,
			DecidedLastCommit: abci.CommitInfo{
				Votes: votes,
			},
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := f.app.Commit(); err != nil {
		t.Fatal(err)
	}

	return response
}

func (f *executionFixture) signed(
	t *testing.T,
	chain string,
	number uint64,
	sequence uint64,
) []byte {
	t.Helper()

	raw, err := wallet.Transfer(
		f.app.TxConfig,
		f.key,
		f.recipient,
		coins(transferFunds),
		coins(txpolicy.MinFeeAtoms),
		1_000_000,
		chain,
		number,
		sequence,
	)

	if err != nil {
		t.Fatal(err)
	}

	return raw
}

func (f *executionFixture) balance(
	addr sdk.AccAddress,
) int64 {
	return f.app.BankKeeper.GetBalance(
		f.app.NewContext(true),
		addr,
		monetary.BaseDenom,
	).Amount.Int64()
}

func TestSignedPQTransfer(t *testing.T) {
	f := newExecutionFixture(t)

	raw := f.signed(t, network.ChainID, f.number, 0)

	result := f.block(t, raw)

	if len(result.TxResults) != 1 {
		t.Fatal("missing transaction result")
	}

	tx := result.TxResults[0]

	if tx.Code != 0 {
		t.Fatalf("valid transaction rejected: %s", tx.Log)
	}

	if f.balance(f.recipient) != transferFunds {
		t.Fatal("incorrect recipient balance")
	}

	expected := initialFunds - transferFunds - txpolicy.MinFeeAtoms

	if f.balance(f.sender) != expected {
		t.Fatal("incorrect sender balance")
	}

	collector := authtypes.NewModuleAddress(
		authtypes.FeeCollectorName,
	)

	if f.balance(collector) != 0 {
		t.Fatal("fee collector not settled")
	}

	fee := txpolicy.MinFeeAtoms

	foundation := fee * 20 / 100
	grove := fee * 10 / 100
	consensus := fee - foundation - grove

	expectedFees := map[string]int64{
		treasury.ConsensusModule:  consensus,
		treasury.FoundationModule: foundation,
		treasury.GroveModule:      grove,
	}

	var collected int64

	for module, expected := range expectedFees {
		actual := f.balance(
			authtypes.NewModuleAddress(module),
		)

		if actual != expected {
			t.Fatalf(
				"%s: expected %d, got %d",
				module, expected, actual,
			)
		}

		collected += actual
	}

	if collected != fee {
		t.Fatal("transaction fee conservation failed")
	}

	ctx := f.app.NewContext(true)

	supply := f.app.BankKeeper.GetSupply(
		ctx,
		monetary.BaseDenom,
	)

	if supply.Amount.Int64() != initialFunds {
		t.Fatal("monetary supply changed")
	}

	account := f.app.AccountKeeper.GetAccount(ctx, f.sender)

	if account.GetSequence() != 1 {
		t.Fatal("sequence not advanced")
	}

	t.Logf("PASS: 10 QOAK transferred; gas used=%d", tx.GasUsed)
}

func mutateRaw(
	t *testing.T,
	encoded []byte,
	mutate func(*txtypes.TxRaw),
) []byte {
	t.Helper()

	var raw txtypes.TxRaw

	if err := proto.Unmarshal(encoded, &raw); err != nil {
		t.Fatal(err)
	}

	mutate(&raw)

	result, err := proto.Marshal(&raw)
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func assertRejected(
	t *testing.T,
	f *executionFixture,
	raw []byte,
) {
	t.Helper()

	senderBefore := f.balance(f.sender)
	recipientBefore := f.balance(f.recipient)

	ctx := f.app.NewContext(true)
	sequenceBefore := f.app.AccountKeeper.GetAccount(
		ctx, f.sender,
	).GetSequence()

	result := f.block(t, raw)

	if len(result.TxResults) != 1 {
		t.Fatal("missing rejection result")
	}

	if result.TxResults[0].Code == 0 {
		t.Fatal("malicious transaction accepted")
	}

	if f.balance(f.sender) != senderBefore {
		t.Fatal("rejected transaction changed sender balance")
	}

	if f.balance(f.recipient) != recipientBefore {
		t.Fatal("rejected transaction changed recipient balance")
	}

	ctx = f.app.NewContext(true)

	sequenceAfter := f.app.AccountKeeper.GetAccount(
		ctx, f.sender,
	).GetSequence()

	if sequenceAfter != sequenceBefore {
		t.Fatal("rejected transaction changed sequence")
	}
}

func TestRejectForgedSignature(t *testing.T) {
	f := newExecutionFixture(t)

	raw := f.signed(t, network.ChainID, f.number, 0)

	forged := mutateRaw(t, raw, func(tx *txtypes.TxRaw) {
		tx.Signatures[0][0] ^= 0xff
	})

	assertRejected(t, f, forged)
}

func TestRejectTruncatedSignature(t *testing.T) {
	f := newExecutionFixture(t)

	raw := f.signed(t, network.ChainID, f.number, 0)

	forged := mutateRaw(t, raw, func(tx *txtypes.TxRaw) {
		tx.Signatures[0] = tx.Signatures[0][:100]
	})

	assertRejected(t, f, forged)
}

func TestRejectWrongChain(t *testing.T) {
	f := newExecutionFixture(t)

	raw := f.signed(t, "foreign-chain", f.number, 0)

	assertRejected(t, f, raw)
}

func TestRejectWrongAccountNumber(t *testing.T) {
	f := newExecutionFixture(t)

	raw := f.signed(t, network.ChainID, f.number+1, 0)

	assertRejected(t, f, raw)
}

func TestRejectFutureSequence(t *testing.T) {
	f := newExecutionFixture(t)

	raw := f.signed(t, network.ChainID, f.number, 10)

	assertRejected(t, f, raw)
}

func TestRejectModifiedPayload(t *testing.T) {
	f := newExecutionFixture(t)

	raw := f.signed(t, network.ChainID, f.number, 0)

	forged := mutateRaw(t, raw, func(tx *txtypes.TxRaw) {
		var body txtypes.TxBody

		if err := proto.Unmarshal(tx.BodyBytes, &body); err != nil {
			t.Fatal(err)
		}

		body.Memo = "modified after signing"

		encoded, err := proto.Marshal(&body)
		if err != nil {
			t.Fatal(err)
		}

		tx.BodyBytes = encoded
	})

	assertRejected(t, f, forged)
}

func TestRejectReplay(t *testing.T) {
	f := newExecutionFixture(t)

	raw := f.signed(t, network.ChainID, f.number, 0)

	result := f.block(t, raw)

	if len(result.TxResults) != 1 ||
		result.TxResults[0].Code != 0 {
		t.Fatal("original transaction failed")
	}

	assertRejected(t, f, raw)
}

func TestRejectForeignFeeDenomination(t *testing.T) {
	f := newExecutionFixture(t)

	builder := f.app.TxConfig.NewTxBuilder()

	err := builder.SetMsgs(
		banktypes.NewMsgSend(
			f.sender,
			f.recipient,
			coins(transferFunds),
		),
	)

	if err != nil {
		t.Fatal(err)
	}

	builder.SetGasLimit(1_000_000)

	builder.SetFeeAmount(
		sdk.NewCoins(
			sdk.NewInt64Coin("uatom", 10000),
		),
	)

	raw, err := wallet.Sign(
		f.app.TxConfig,
		builder,
		f.key,
		network.ChainID,
		f.number,
		0,
	)

	if err != nil {
		t.Fatal(err)
	}

	assertRejected(t, f, raw)
}
