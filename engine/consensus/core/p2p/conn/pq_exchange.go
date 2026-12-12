package conn

import (
	"bytes"
	"crypto/sha512"
	"errors"
	"io"

	"github.com/cometbft/cometbft/crypto/pqkem"
	"golang.org/x/crypto/hkdf"
)

const pqProtocol = "QuantumOak/P2P/MLKEM768/v1"

type pqSession struct {
	recv      [32]byte
	send      [32]byte
	challenge [64]byte
	least     bool
}

func pqExchange(
	conn io.ReadWriteCloser,
	local []byte,
) ([]byte, error) {
	remote := make([]byte, len(local))
	done := make(chan error, 1)

	go func() {
		n, err := conn.Write(local)
		if err == nil && n != len(local) {
			err = io.ErrShortWrite
		}
		if err != nil {
			conn.Close()
		}
		done <- err
	}()

	_, err := io.ReadFull(conn, remote)
	if err != nil {
		conn.Close()
	}

	writeErr := <-done
	if err != nil {
		return nil, err
	}
	if writeErr != nil {
		return nil, writeErr
	}

	return remote, nil
}

func establishPQSession(
	conn io.ReadWriteCloser,
) (session pqSession, err error) {
	defer func() {
		if err != nil {
			conn.Close()
		}
	}()

	version, err := pqExchange(
		conn, []byte(pqProtocol),
	)
	if err != nil {
		return session, err
	}

	if string(version) != pqProtocol {
		return session, errors.New(
			"QOAK protocol mismatch",
		)
	}

	key, err := pqkem.Generate()
	if err != nil {
		return session, err
	}

	local := key.PublicKey()
	remote, err := pqExchange(conn, local)
	if err != nil {
		return session, err
	}

	order := bytes.Compare(local, remote)
	if order == 0 {
		return session, errors.New(
			"identical ephemeral keys",
		)
	}

	outbound, ciphertext, err :=
		pqkem.Encapsulate(remote)
	if err != nil {
		return session, err
	}

	defer clear(outbound)

	incoming, err := pqExchange(
		conn, ciphertext,
	)
	if err != nil {
		return session, err
	}

	inbound, err := key.Decapsulate(incoming)
	if err != nil {
		return session, err
	}

	defer clear(inbound)

	transcript := sha512.New()
	transcript.Write([]byte(pqProtocol))

	session.least = order < 0
	material := make([]byte, 0, 64)

	if session.least {
		transcript.Write(local)
		transcript.Write(remote)
		transcript.Write(ciphertext)
		transcript.Write(incoming)
		material = append(material, outbound...)
		material = append(material, inbound...)
	} else {
		transcript.Write(remote)
		transcript.Write(local)
		transcript.Write(incoming)
		transcript.Write(ciphertext)
		material = append(material, inbound...)
		material = append(material, outbound...)
	}

	defer clear(material)

	digest := transcript.Sum(nil)

	reader := hkdf.New(
		sha512.New,
		material,
		digest,
		[]byte("QuantumOak/P2P/Session/v1"),
	)

	var derived [128]byte
	defer clear(derived[:])
	if _, err = io.ReadFull(
		reader, derived[:],
	); err != nil {
		return session, err
	}

	if session.least {
		copy(session.send[:], derived[:32])
		copy(session.recv[:], derived[32:64])
	} else {
		copy(session.recv[:], derived[:32])
		copy(session.send[:], derived[32:64])
	}

	copy(session.challenge[:], derived[64:])

	return session, nil
}
