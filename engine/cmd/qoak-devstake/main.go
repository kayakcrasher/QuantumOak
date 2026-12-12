// Disposable devnet fixture.
// Never use the deterministic wallet on a real network.
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"

	sdklog "cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"

	"github.com/cometbft/cometbft/privval"

	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/app"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"
	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
	"github.com/kayakcrasher/QuantumOak/engine/wallet"
)

func run() error {
	action := flag.String("action", "", "pool, validator, delegate, ready")
	keyFile := flag.String("validator-key", "", "Devnet validator key file")
	stateFile := flag.String("validator-state", "", "Devnet validator state file")
	sequence := flag.Uint64("sequence", 0, "Wallet sequence")
	number := flag.Uint64("account", 0, "Wallet account number")
	flag.Parse()

	network.ConfigureSDK()

	key, err := mldsa65.GenPrivKeyFromSeed(
		make([]byte, 32),
	)
	if err != nil {
		return err
	}

	db := dbm.NewMemDB()
	defer db.Close()

	a, err := app.New(sdklog.NewNopLogger(), db)
	if err != nil {
		return err
	}

	w := wallet.StakeWallet{
		Config:        a.TxConfig,
		Key:           &key,
		ChainID:       network.ChainID,
		AccountNumber: *number,
		Sequence:      *sequence,
		Fee: sdk.NewCoins(sdk.NewInt64Coin(
			monetary.BaseDenom,
			txpolicy.MinFeeAtoms,
		)),
		Gas: 1_000_000,
	}

	poolID := sdk.AccAddress(
		key.PubKey().Address(),
	).String()

	var raw []byte

	switch *action {
	case "pool":
		raw, err = w.RegisterPool(
			"Devnet Oak B", "community", 200,
		)

	case "validator":
		if *keyFile == "" || *stateFile == "" {
			return fmt.Errorf("validator files required")
		}

		for _, path := range []string{
			*keyFile, *stateFile,
		} {
			if _, err := os.Stat(path); err != nil {
				return err
			}
		}

		pv := privval.LoadFilePV(
			*keyFile, *stateFile,
		)

		proof, proofErr := wallet.CreateValidatorProof(
			pv.Key.PrivKey,
			network.ChainID,
			poolID,
		)
		if proofErr != nil {
			return proofErr
		}

		raw, err = w.RegisterValidator(
			poolID,
			proof.PublicKey,
			proof.Signature,
		)

	case "delegate":
		raw, err = w.Delegate(
			poolID,
			sdkmath.NewInt(
				100*monetary.AtomsPerQOAK,
			),
			1,
		)

	case "ready":
		raw, err = w.ValidatorReady(true)

	default:
		return fmt.Errorf("unknown staking action")
	}

	if err != nil {
		return err
	}

	fmt.Println(hex.EncodeToString(raw))
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
