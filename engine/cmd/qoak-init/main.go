package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"github.com/kayakcrasher/QuantumOak/engine/enrollment"
	"strings"

	qgenesis "github.com/kayakcrasher/QuantumOak/engine/genesis"
	"github.com/kayakcrasher/QuantumOak/engine/monetary"
	"github.com/kayakcrasher/QuantumOak/engine/network"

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

func initialize(root string, walletKey string) error {
	raw, err := hex.DecodeString(walletKey)
	if err != nil {
		return err
	}

	allocations := []qgenesis.Allocation{
		{
			PublicKey: raw,
			Atoms:     1000 * monetary.AtomsPerQOAK,
		},
	}

	if _, err := qgenesis.Build(allocations); err != nil {
		return err
	}

	appState, err := json.Marshal(map[string]any{
		"stake_consensus": true,
		"allocations":     allocations,
	})
	if err != nil {
		return err
	}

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
	params.Block.MaxGas = 20000000

	params.Validator.PubKeyTypes = []string{
		mldsa65.KeyType,
	}

	genesis := &types.GenesisDoc{
		GenesisTime:     time.Now().UTC(),
		ChainID:         network.ChainID,
		AppState:        appState,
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
	walletKey := flag.String(
		"public-key", "", "Genesis wallet public key",
	)
	source := flag.String(
		"join", "", "Shared genesis file",
	)
	checksum := flag.String(
		"checksum", "", "Expected genesis SHA256",
	)

	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}

	root := flag.String(
		"home",
		filepath.Join(home, ".quantumoak", "monetary-devnet-1"),
		"Node directory",
	)

	peers := flag.String(
		"peers", "",
		"Persistent peers: nodeID@host:port",
	)

	manifest := flag.String(
		"manifest", "", "Trusted network enrollment manifest",
	)

	bundle := flag.String(
		"bundle", "", "Trusted GROVE enrollment bundle",
	)

	flag.Parse()

	if *bundle != "" {
		if *source != "" || *manifest != "" ||
			*walletKey != "" || *checksum != "" ||
			*peers != "" {
			fmt.Fprintln(os.Stderr,
				"Bundle cannot be combined with manual enrollment")
			os.Exit(1)
		}

		if err := joinBundle(*root, *bundle); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		return
	}

	if *manifest != "" {
		if *source == "" || *walletKey != "" ||
			*checksum != "" || *peers != "" {
			fmt.Fprintln(os.Stderr,
				"Manifest requires -join without manual overrides")
			os.Exit(1)
		}

		m, err := enrollment.Load(*manifest)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		*checksum = m.GenesisSHA256
		*peers = strings.Join(m.Peers, ",")
	}

	if *source != "" {
		if *walletKey != "" {
			fmt.Fprintln(os.Stderr, "Choose genesis or join")
			os.Exit(1)
		}

		if err := os.MkdirAll(filepath.Dir(*root), 0700); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}

		err = joinNetwork(*root, *source, *checksum, *peers)
	} else {
		err = initialize(*root, *walletKey)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
