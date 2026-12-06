package app

import (
	"bytes"
	"testing"
	"time"

	sdkmath "cosmossdk.io/math"
	cmpq "github.com/cometbft/cometbft/crypto/mldsa65"

	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
	"github.com/kayakcrasher/QuantumOak/engine/staking"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
	"github.com/kayakcrasher/QuantumOak/engine/wallet"
)

func TestSignedValidatorEnrollment(t *testing.T) {
	f := newExecutionFixture(t)

	w := wallet.StakeWallet{
		Config:        f.app.TxConfig,
		Key:           f.key,
		ChainID:       network.ChainID,
		AccountNumber: f.number,
		Fee:           coins(txpolicy.MinFeeAtoms),
		Gas:           1_000_000,
	}

	poolID := f.sender.String()

	raw, err := w.RegisterPool(
		"Genesis Oak",
		staking.Category("community"),
		200,
	)
	submitStake(t, f, raw, err)

	consensusKey, err := cmpq.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	proof, err := wallet.CreateValidatorProof(
		consensusKey,
		network.ChainID,
		poolID,
	)
	if err != nil {
		t.Fatal(err)
	}

	w.Sequence++

	raw, err = w.RegisterValidator(
		poolID,
		proof.PublicKey,
		proof.Signature,
	)
	submitStake(t, f, raw, err)

	ctx := f.app.NewContext(true)

	key, found, err := f.app.StakingKeeper.ValidatorKey(
		ctx, poolID,
	)

	if err != nil || !found {
		t.Fatal("validator registration missing", err)
	}

	if !bytes.Equal(key.Key, proof.PublicKey) {
		t.Fatal("incorrect consensus identity")
	}

	count, err := f.app.StakingKeeper.RegisteredValidatorCount(ctx)

	if err != nil || count != 1 {
		t.Fatal("incorrect registration count", count, err)
	}

	w.Sequence++

	raw, err = w.Delegate(
		poolID,
		sdkmath.NewInt(100*monetary.AtomsPerQOAK),
		1,
	)
	submitStake(t, f, raw, err)

	f.now = f.now.Add(
		time.Duration(monetary.EpochSeconds) * time.Second,
	)
	f.block(t)

	ctx = f.app.NewContext(true)

	elected, err := f.app.StakingKeeper.ActiveValidators(ctx)
	if err != nil || len(elected) != 0 {
		t.Fatal("unready validator elected", err)
	}

	w.Sequence++

	raw, err = w.ValidatorReady(true)
	submitStake(t, f, raw, err)

	ctx = f.app.NewContext(true)

	elected, err = f.app.StakingKeeper.ActiveValidators(ctx)
	if err != nil || len(elected) != 1 {
		t.Fatal("ready validator not elected", err)
	}

	if elected[0].PoolID != poolID || elected[0].Power != 100 {
		t.Fatal("incorrect elected validator")
	}

	w.Sequence++

	raw, err = w.ValidatorReady(false)
	submitStake(t, f, raw, err)

	ctx = f.app.NewContext(true)

	elected, err = f.app.StakingKeeper.ActiveValidators(ctx)
	if err != nil || len(elected) != 0 {
		t.Fatal("withdrawn validator remains eligible", err)
	}

	t.Log("PASS: signed readiness and validator elections")

}
