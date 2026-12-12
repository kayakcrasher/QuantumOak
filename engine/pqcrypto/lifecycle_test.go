package pqcrypto_test

import (
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/p2p/conn"
)

type trackedConnection struct {
	net.Conn
	closed atomic.Bool
}

func (c *trackedConnection) Close() error {
	c.closed.Store(true)
	return c.Conn.Close()
}

func TestFailedHandshakeClosesConnection(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()

	tracked := &trackedConnection{Conn: a}

	if err := a.SetDeadline(
		time.Now().Add(3 * time.Second),
	); err != nil {
		t.Fatal(err)
	}

	key, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	if err := b.Close(); err != nil {
		t.Fatal(err)
	}

	session, err := conn.MakeSecretConnection(
		tracked, key,
	)

	if session != nil {
		session.Close()
		t.Fatal("unexpected successful handshake")
	}

	if err == nil {
		t.Fatal("expected handshake failure")
	}

	if !tracked.closed.Load() {
		t.Fatal("failed handshake leaked connection")
	}

	t.Log("Failed handshake released connection")
}
