package pqcrypto_test

import (
	"net"
	"testing"
	"time"

	"github.com/cometbft/cometbft/crypto/ed25519"
	"github.com/cometbft/cometbft/p2p/conn"
)

func TestRejectClassicalPeerIdentity(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()

	deadline := time.Now().Add(3 * time.Second)

	if err := a.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}

	if err := b.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}

	key := ed25519.GenPrivKey()

	session, err := conn.MakeSecretConnection(a, key)

	if session != nil {
		session.Close()
		t.Fatal("classical identity established a session")
	}

	if err == nil {
		t.Fatal("classical identity was accepted")
	}

	if err.Error() != "QOAK requires ML-DSA-65 identity" {
		t.Fatalf("unexpected rejection: %v", err)
	}

	t.Log("Classical peer identity correctly rejected")
}
