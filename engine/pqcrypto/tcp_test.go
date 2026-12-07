package pqcrypto_test

import (
	"bytes"
	"io"
	"net"
	"testing"
	"time"

	"github.com/cometbft/cometbft/crypto/mldsa65"
	"github.com/cometbft/cometbft/p2p"
	"github.com/cometbft/cometbft/p2p/conn"
)

func TestQuantumOakTCP(t *testing.T) {
	serverKey, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	clientKey, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen(
		"tcp4", "127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	serverID := p2p.PubKeyToID(serverKey.PubKey())
	clientID := p2p.PubKeyToID(clientKey.PubKey())

	payload := []byte("QUANTUMOAK TCP ONLINE")
	done := make(chan error, 1)

	go func() {
		done <- func() error {
			raw, err := listener.Accept()
			if err != nil {
				return err
			}
			defer raw.Close()

			raw.SetDeadline(
				time.Now().Add(10 * time.Second),
			)

			peer, err := conn.MakeSecretConnection(
				raw, serverKey,
			)
			if err != nil {
				return err
			}

			if p2p.PubKeyToID(
				peer.RemotePubKey(),
			) != clientID {
				return io.ErrUnexpectedEOF
			}

			received := make([]byte, len(payload))

			if _, err := io.ReadFull(
				peer, received,
			); err != nil {
				return err
			}

			if !bytes.Equal(received, payload) {
				return io.ErrUnexpectedEOF
			}

			_, err = peer.Write(received)
			return err
		}()
	}()

	raw, err := net.DialTimeout(
		"tcp4",
		listener.Addr().String(),
		5*time.Second,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()

	raw.SetDeadline(
		time.Now().Add(10 * time.Second),
	)

	peer, err := conn.MakeSecretConnection(
		raw, clientKey,
	)
	if err != nil {
		t.Fatal(err)
	}

	if p2p.PubKeyToID(
		peer.RemotePubKey(),
	) != serverID {
		t.Fatal("server identity mismatch")
	}

	if _, err := peer.Write(payload); err != nil {
		t.Fatal(err)
	}

	reply := make([]byte, len(payload))

	if _, err := io.ReadFull(
		peer, reply,
	); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(reply, payload) {
		t.Fatal("TCP payload mismatch")
	}

	if err := <-done; err != nil {
		t.Fatal(err)
	}

	t.Log("QOAK TCP transport verified")
	t.Log("256-bit peer identities verified")
	t.Log("Authenticated encrypted round trip")
}
