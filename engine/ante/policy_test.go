package ante

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"

	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"

	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
)

type mockTx struct {
	authsigning.SigVerifiableTx

	signers    [][]byte
	signatures []signing.SignatureV2
}

func (m mockTx) GetSigners() ([][]byte, error) {
	return m.signers, nil
}

func (m mockTx) GetSignaturesV2() (
	[]signing.SignatureV2, error,
) {
	return m.signatures, nil
}

func makeTx(key cryptotypes.PubKey) mockTx {
	return mockTx{
		signers: [][]byte{{1, 2, 3}},
		signatures: []signing.SignatureV2{
			{PubKey: key},
		},
	}
}

func TestRejectUnsigned(t *testing.T) {
	if ValidateTransaction(mockTx{}) == nil {
		t.Fatal("accepted unsigned transaction")
	}
}

func TestRejectClassicalSigner(t *testing.T) {
	tx := makeTx(&ed25519.PubKey{
		Key: make([]byte, 32),
	})

	if ValidateTransaction(tx) == nil {
		t.Fatal("accepted classical signer")
	}
}

func TestRejectMissingKey(t *testing.T) {
	if ValidateTransaction(makeTx(nil)) == nil {
		t.Fatal("accepted missing public key")
	}
}

func TestRejectMalformedPQKey(t *testing.T) {
	tx := makeTx(&mldsa65.PubKey{
		Key: make([]byte, 32),
	})

	if ValidateTransaction(tx) == nil {
		t.Fatal("accepted malformed PQ key")
	}
}

func TestRejectSignatureCountMismatch(t *testing.T) {
	tx := mockTx{
		signers: [][]byte{{1}, {2}},
	}

	if ValidateTransaction(tx) == nil {
		t.Fatal("accepted mismatched signatures")
	}
}

func TestRejectExcessiveSigners(t *testing.T) {
	tx := mockTx{
		signers: make([][]byte, MaxSigners+1),
	}

	if ValidateTransaction(tx) == nil {
		t.Fatal("accepted excessive signers")
	}
}

func TestRejectMixedAlgorithms(t *testing.T) {
	tx := makeTx(&mldsa65.PubKey{
		Key: make([]byte, 1952),
	})

	tx.signers = append(tx.signers, []byte{4})

	tx.signatures = append(
		tx.signatures,
		signing.SignatureV2{
			PubKey: &ed25519.PubKey{
				Key: make([]byte, 32),
			},
		},
	)

	if ValidateTransaction(tx) == nil {
		t.Fatal("accepted mixed signature algorithms")
	}
}

func TestPQGatePassesToUpstream(t *testing.T) {
	called := false

	next := func(
		ctx sdk.Context,
		tx sdk.Tx,
		simulate bool,
	) (sdk.Context, error) {
		called = true
		return ctx, nil
	}

	tx := makeTx(&mldsa65.PubKey{
		Key: make([]byte, 1952),
	})

	_, err := Wrap(next)(sdk.Context{}, tx, false)

	if err != nil || !called {
		t.Fatal("PQ transaction did not reach upstream")
	}
}

func TestClassicalNeverReachesUpstream(t *testing.T) {
	called := false

	next := func(
		ctx sdk.Context,
		tx sdk.Tx,
		simulate bool,
	) (sdk.Context, error) {
		called = true
		return ctx, nil
	}

	tx := makeTx(&ed25519.PubKey{
		Key: make([]byte, 32),
	})

	_, err := Wrap(next)(sdk.Context{}, tx, false)

	if err == nil || called {
		t.Fatal("classical transaction bypassed gate")
	}
}

func TestMissingHandlerFailsClosed(t *testing.T) {
	tx := makeTx(&mldsa65.PubKey{
		Key: make([]byte, 1952),
	})

	_, err := Wrap(nil)(sdk.Context{}, tx, false)

	if err == nil {
		t.Fatal("accepted missing handler")
	}
}
