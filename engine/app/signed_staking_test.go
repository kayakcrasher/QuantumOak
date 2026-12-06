package app

import (
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
	"github.com/kayakcrasher/QuantumOak/engine/wallet"
)

func submitStake(
	t *testing.T,
	f *executionFixture,
	raw []byte,
	err error,
) {
	t.Helper()

	if err != nil {
		t.Fatal(err)
	}

	result := f.block(t, raw)

	if len(result.TxResults) != 1 {
		t.Fatal("missing staking result")
	}

	tx := result.TxResults[0]

	if tx.Code != 0 {
		t.Fatalf("staking rejected: %s", tx.Log)
	}

	t.Logf("staking accepted: gas=%d", tx.GasUsed)
}

func TestSignedStakingLifecycle(t *testing.T) {
	f := newExecutionFixture(t)

	w := wallet.StakeWallet{
		Config:        f.app.TxConfig,
		Key:           f.key,
		ChainID:       network.ChainID,
		AccountNumber: f.number,
		Sequence:      0,
		Fee:           coins(txpolicy.MinFeeAtoms),
		Gas:           1_000_000,
	}

	poolID := f.sender.String()
	amount := int64(100 * monetary.AtomsPerQOAK)

	raw, err := w.RegisterPool(
		"First Oak",
		staking.Category("community"),
		200,
	)

	submitStake(t, f, raw, err)

	ctx := f.app.NewContext(true)

	pool, found, err := f.app.StakingKeeper.GetPool(
		ctx, poolID,
	)

	if err != nil || !found || pool.Operator != poolID {
		t.Fatal("signed pool registration missing", err)
	}

	w.Sequence++

	raw, err = w.Delegate(
		poolID,
		sdkmath.NewInt(amount),
		1,
	)

	submitStake(t, f, raw, err)

	escrow := authtypes.NewModuleAddress(
		staking.EscrowModule,
	)

	if f.balance(escrow) != amount {
		t.Fatal("incorrect staking escrow")
	}

	expected := initialFunds - amount -
		2*txpolicy.MinFeeAtoms

	if f.balance(f.sender) != expected {
		t.Fatal("incorrect balance after delegation")
	}

	ctx = f.app.NewContext(true)

	bond, found, err := f.app.StakingKeeper.GetBond(
		ctx, poolID, 1,
	)

	if err != nil || !found || bond.ActivationEpoch != 1 {
		t.Fatal("incorrect delegation record", err)
	}

	f.now = f.now.Add(
		time.Duration(monetary.EpochSeconds) * time.Second,
	)

	f.block(t)

	ctx = f.app.NewContext(true)

	weight, err := f.app.StakingKeeper.IndexedPoolWeight(
		ctx, poolID,
	)

	if err != nil {
		t.Fatal(err)
	}

	if weight.Active.Int64() != amount ||
		weight.Pledge.Int64() != amount {
		t.Fatal("stake activation mismatch")
	}

	if !weight.Eligible() {
		t.Fatal("pool should meet pledge requirement")
	}

	w.Sequence++

	raw, err = w.Unbond(1)
	submitStake(t, f, raw, err)

	for i := 0; i < 4; i++ {
		f.now = f.now.Add(
			time.Duration(monetary.EpochSeconds) * time.Second,
		)
		f.block(t)
	}

	w.Sequence++

	raw, err = w.Release(1)
	submitStake(t, f, raw, err)

	if f.balance(escrow) != 0 {
		t.Fatal("escrow not released")
	}

	if f.balance(f.sender) != initialFunds-
		4*txpolicy.MinFeeAtoms {
		t.Fatal("incorrect final wallet balance")
	}

	ctx = f.app.NewContext(true)

	supply := f.app.BankKeeper.GetSupply(
		ctx, monetary.BaseDenom,
	)

	if supply.Amount.Int64() != initialFunds {
		t.Fatal("staking changed monetary supply")
	}

	t.Log("PASS: complete signed staking lifecycle")
}
