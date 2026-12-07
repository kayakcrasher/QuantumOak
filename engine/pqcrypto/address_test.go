package pqcrypto_test

import (
	"strings"
	"testing"

	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/p2p"
)

func TestQuantumOakPeerAddress(t *testing.T) {
	key, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	id := p2p.PubKeyToID(key.PubKey())

	address := p2p.IDAddressString(
		id, "tcp://127.0.0.1:26656",
	)

	peer, err := p2p.NewNetAddressString(address)
	if err != nil {
		t.Fatal(err)
	}

	if peer.ID != id || peer.Port != 26656 {
		t.Fatal("peer address mismatch")
	}

	if err := peer.Valid(); err != nil {
		t.Fatal(err)
	}

	restored, err := p2p.NetAddressFromProto(
		peer.ToProto(),
	)
	if err != nil {
		t.Fatal(err)
	}

	if !peer.Equals(restored) {
		t.Fatal("discovery address mismatch")
	}

	for _, invalid := range []string{
		"",
		strings.Repeat("a", 40),
		strings.Repeat("a", 63),
		strings.Repeat("z", 64),
		strings.Repeat("a", 66),
	} {
		pb := peer.ToProto()
		pb.ID = invalid

		if _, err := p2p.NetAddressFromProto(pb); err == nil {
			t.Fatal("invalid discovery identity accepted")
		}

		address := invalid + "@127.0.0.1:26656"

		if _, err := p2p.NewNetAddressString(address); err == nil {
			t.Fatal("invalid peer address accepted")
		}
	}

	t.Log("QOAK peer address verified")
	t.Log("Discovery serialization verified")
	t.Log("Legacy peer IDs rejected")
}
