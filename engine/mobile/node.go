package mobile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/cometbft/cometbft/p2p"
	"github.com/kayakcrasher/QuantumOak/engine/enrollment"
	"github.com/kayakcrasher/QuantumOak/engine/nodeinit"
)

var nodeLock sync.Mutex

func EnrollNode(home, bundlePath string) (string, error) {
	nodeLock.Lock()
	defer nodeLock.Unlock()

	if !filepath.IsAbs(home) {
		return "", fmt.Errorf("absolute node directory required")
	}

	bundle, err := enrollment.LoadBundle(bundlePath)
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(
		filepath.Dir(home), 0700,
	); err != nil {
		return "", err
	}

	temporary, err := os.MkdirTemp(
		filepath.Dir(home), "enrollment-",
	)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(temporary)

	genesis := filepath.Join(temporary, "genesis.json")

	if err := os.WriteFile(
		genesis, bundle.Genesis, 0600,
	); err != nil {
		return "", err
	}

	if _, err := os.Stat(home); !os.IsNotExist(err) {
		return "", fmt.Errorf("node directory already exists")
	}

	stagedHome := filepath.Join(temporary, "oak")

	if err := nodeinit.Join(
		stagedHome,
		genesis,
		bundle.Manifest.GenesisSHA256,
		strings.Join(bundle.Manifest.Peers, ","),
	); err != nil {
		return "", err
	}

	if _, err := NodeID(stagedHome); err != nil {
		return "", err
	}

	if err := os.Rename(stagedHome, home); err != nil {
		return "", err
	}

	return NodeID(home)
}

func NodeID(home string) (string, error) {
	key, err := p2p.LoadNodeKey(
		filepath.Join(home, "config", "node_key.json"),
	)
	if err != nil {
		return "", err
	}

	return string(key.ID()), nil
}
