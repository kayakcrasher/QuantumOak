package conn

import (
"io"
"testing"

"github.com/stretchr/testify/require"

"github.com/cometbft/cometbft/crypto/ed25519"
"github.com/cometbft/cometbft/crypto/mldsa65"
)

func TestMLDSA65PeerAuthentication(t *testing.T) {
fooConn, barConn := makeKVStoreConnPair()
defer fooConn.Close()
defer barConn.Close()

fooKey, err := mldsa65.GenPrivKey()
require.NoError(t, err)
barKey, err := mldsa65.GenPrivKey()
require.NoError(t, err)

type result struct {
sc  *SecretConnection
err error
}
fooCh := make(chan result, 1)
barCh := make(chan result, 1)

go func() {
sc, err := MakeSecretConnection(fooConn, fooKey)
fooCh <- result{sc, err}
}()
go func() {
sc, err := MakeSecretConnection(barConn, barKey)
barCh <- result{sc, err}
}()

fooRes := <-fooCh
barRes := <-barCh

require.NoError(t, fooRes.err)
require.NoError(t, barRes.err)
require.NotNil(t, fooRes.sc)
require.NotNil(t, barRes.sc)

require.True(t, fooRes.sc.RemotePubKey().Equals(barKey.PubKey()))
require.True(t, barRes.sc.RemotePubKey().Equals(fooKey.PubKey()))

// Quick round-trip to confirm the authenticated session works.
msg := []byte("qoak-pq-auth-ok")
go func() {
_, _ = fooRes.sc.Write(msg)
}()
buf := make([]byte, len(msg))
n, err := barRes.sc.Read(buf)
require.NoError(t, err)
require.Equal(t, msg, buf[:n])

require.NoError(t, fooRes.sc.Close())
require.NoError(t, barRes.sc.Close())
}

func TestRejectClassicalPeerKey(t *testing.T) {
fooConn, barConn := makeKVStoreConnPair()
defer fooConn.Close()
defer barConn.Close()

// One side uses a classical key — handshake must fail.
classical := ed25519.GenPrivKey()
pq, err := mldsa65.GenPrivKey()
require.NoError(t, err)

errCh := make(chan error, 2)
go func() {
_, err := MakeSecretConnection(fooConn, classical)
errCh <- err
}()
go func() {
_, err := MakeSecretConnection(barConn, pq)
errCh <- err
}()

e1 := <-errCh
e2 := <-errCh
require.Error(t, e1)
require.Error(t, e2)
}

// Silence unused import if the compiler is strict in some environments.
var _ = io.EOF
