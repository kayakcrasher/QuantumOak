package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/cometbft/cometbft/config"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/p2p"
	"github.com/cometbft/cometbft/privval"
	"github.com/cometbft/cometbft/types"
)

func initialize(root string) error {
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		return fmt.Errorf(
			"node directory already exists: %s", root,
		)
	}

	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}

	cfg := config.DefaultConfig()
	cfg.SetRoot(root)

	config.EnsureRoot(root)

	privateKey, err := mldsa65.GenPrivKey()
	if err != nil {
		return err
	}

	validator := privval.NewFilePV(
		privateKey,
		cfg.PrivValidatorKeyFile(),
		cfg.PrivValidatorStateFile(),
	)

	validator.Save()

	publicKey, err := validator.GetPubKey()
	if err != nil {
		return err
	}

	if publicKey.Type() != mldsa65.KeyType {
		return fmt.Errorf("non-PQ validator rejected")
	}

	if _, err := p2p.LoadOrGenNodeKey(
		cfg.NodeKeyFile(),
	); err != nil {
		return err
	}

	params := types.DefaultConsensusParams()

	params.Validator.PubKeyTypes = []string{
		mldsa65.KeyType,
	}

	genesis := &types.GenesisDoc{
		GenesisTime:     time.Now().UTC(),
		ChainID:         "quantumoak-devnet-1",
		InitialHeight:   1,
		ConsensusParams: params,
		Validators: []types.GenesisValidator{
			{
				Address: publicKey.Address(),
				PubKey:  publicKey,
				Power:   100,
				Name:    "QuantumOak Devnet",
			},
		},
	}

	if err := genesis.ValidateAndComplete(); err != nil {
		return err
	}

	if err := genesis.SaveAs(cfg.GenesisFile()); err != nil {
		return err
	}

	fmt.Println("Chain:", genesis.ChainID)
	fmt.Println("Validator algorithm:", publicKey.Type())
	fmt.Println("Public key bytes:", len(publicKey.Bytes()))
	fmt.Println("Genesis:", cfg.GenesisFile())
	fmt.Println("QUANTUMOAK PQ GENESIS CREATED")

	return nil
}

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Println(err)
		return
	}

	root := filepath.Join(
		home, ".quantumoak", "pq-devnet-1",
	)

	if err := initialize(root); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
