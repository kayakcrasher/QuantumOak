package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cometbft/cometbft/config"
	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/p2p"
	"github.com/cometbft/cometbft/privval"
	"github.com/cometbft/cometbft/types"

	"github.com/kayakcrasher/QuantumOak/engine/network"
)

func joinNetwork(root, source, checksum, peers string) error {
	raw, err := os.ReadFile(source)
	if err != nil {
		return err
	}

	digest := sha256.Sum256(raw)
	actual := hex.EncodeToString(digest[:])

	if !strings.EqualFold(actual, checksum) {
		return fmt.Errorf("genesis checksum mismatch")
	}

	doc, err := types.GenesisDocFromJSON(raw)
	if err != nil {
		return err
	}

	if doc.ChainID != network.ChainID {
		return fmt.Errorf("incorrect chain ID")
	}

	if len(doc.Validators) == 0 {
		return fmt.Errorf("missing genesis validators")
	}

	for _, v := range doc.Validators {
		if v.PubKey == nil || v.PubKey.Type() != mldsa65.KeyType {
			return fmt.Errorf("non-PQ validator rejected")
		}
	}

	if err := os.Mkdir(root, 0700); err != nil {
		return err
	}

	cfg := config.DefaultConfig()
	cfg.SetRoot(root)
	config.EnsureRoot(root)

	cfg.P2P.PersistentPeers = peers
	cfg.P2P.PexReactor = true
	cfg.ProxyApp = "tcp://127.0.0.1:26658"
	cfg.RPC.ListenAddress = "tcp://127.0.0.1:26657"

	config.WriteConfigFile(
		filepath.Join(root, "config", "config.toml"),
		cfg,
	)

	key, err := mldsa65.GenPrivKey()
	if err != nil {
		return err
	}

	validator := privval.NewFilePV(
		key,
		cfg.PrivValidatorKeyFile(),
		cfg.PrivValidatorStateFile(),
	)
	validator.Save()

	nodeKey, err := p2p.LoadOrGenNodeKey(cfg.NodeKeyFile())
	if err != nil {
		return err
	}

	if err := os.WriteFile(cfg.GenesisFile(), raw, 0600); err != nil {
		return err
	}

	fmt.Println("QUANTUMOAK NODE ENROLLED")
	fmt.Println("Chain:", doc.ChainID)
	fmt.Println("Genesis SHA256:", actual)
	fmt.Println("Node ID:", nodeKey.ID())
	fmt.Println("Home:", root)
	fmt.Println("Persistent peers:", peers)

	return nil
}
