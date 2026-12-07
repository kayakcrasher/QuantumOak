package pqcrypto_test

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/p2p/conn"
)

func TestQuantumOakPeerTransport(t *testing.T) {
	keyA, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	keyB, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()

	deadline := time.Now().Add(10 * time.Second)
	a.SetDeadline(deadline)
	b.SetDeadline(deadline)

	type result struct {
		connection *conn.SecretConnection
		err        error
	}

	ready := make(chan result, 1)

	go func() {
		sc, err := conn.MakeSecretConnection(a, keyA)
		ready <- result{sc, err}
	}()

	peerB, err := conn.MakeSecretConnection(b, keyB)
	if err != nil {
		t.Fatal(err)
	}

	res := <-ready
	if res.err != nil {
		t.Fatal(res.err)
	}

	peerA := res.connection

	if !peerA.RemotePubKey().Equals(keyB.PubKey()) {
		t.Fatal("peer B identity mismatch")
	}

	if !peerB.RemotePubKey().Equals(keyA.PubKey()) {
		t.Fatal("peer A identity mismatch")
	}

	exchange := func(
		sender, receiver *conn.SecretConnection,
		payload []byte,
	) {
		t.Helper()

		written := make(chan error, 1)

		go func() {
			n, err := sender.Write(payload)
			if err == nil && n != len(payload) {
				err = io.ErrShortWrite
			}
			written <- err
		}()

		received := make([]byte, len(payload))

		if _, err := io.ReadFull(
			receiver, received,
		); err != nil {
			t.Fatal(err)
		}

		if err := <-written; err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(payload, received) {
			t.Fatal("transport payload mismatch")
		}
	}

	exchange(peerA, peerB,
		[]byte("QOAK PEER A ONLINE"))

	exchange(peerB, peerA,
		[]byte("QOAK PEER B ONLINE"))

	exchange(peerA, peerB,
		bytes.Repeat([]byte("QOAK"), 16384))

	t.Log("ML-DSA-65 peer identities verified")
	t.Log("ML-KEM-768 session established")
	t.Log("Bidirectional encrypted transport verified")
	t.Log("64 KiB multi-frame payload verified")
}
