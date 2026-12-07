package pqcrypto_test

import (
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/p2p"
)

func TestQuantumOakPeerIdentity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "node_key.json")

	first, err := p2p.LoadOrGenNodeKey(path)
	if err != nil {
		t.Fatal(err)
	}

	if first.PubKey().Type() != mldsa65.KeyType {
		t.Fatal("incorrect peer key algorithm")
	}

	id := first.ID()

	raw, err := hex.DecodeString(string(id))
	if err != nil || len(raw) != 32 {
		t.Fatal("expected 256-bit peer identity")
	}

	restored, err := p2p.LoadNodeKey(path)
	if err != nil {
		t.Fatal(err)
	}

	if restored.ID() != id {
		t.Fatal("persistent identity changed")
	}

	other, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	if p2p.PubKeyToID(other.PubKey()) == id {
		t.Fatal("distinct peers share identity")
	}
}
