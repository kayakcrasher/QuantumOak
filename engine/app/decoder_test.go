package app

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/kayakcrasher/QuantumOak/engine/txpolicy"
)

func TestOversizedInputNeverDecoded(t *testing.T) {
	called := false

	decoder := boundedDecoder(
		func(raw []byte) (sdk.Tx, error) {
			called = true
			return nil, nil
		},
	)

	for _, size := range []int{
		0,
		txpolicy.MaxTxBytes + 1,
		1024 * 1024,
	} {
		_, err := decoder(make([]byte, size))

		if err == nil {
			t.Fatalf("accepted invalid size %d", size)
		}

		if called {
			t.Fatal("unsafe input reached decoder")
		}
	}
}

func TestBoundedInputReachesDecoder(t *testing.T) {
	called := false

	decoder := boundedDecoder(
		func(raw []byte) (sdk.Tx, error) {
			called = true
			return nil, nil
		},
	)

	_, err := decoder(
		make([]byte, txpolicy.MaxTxBytes),
	)

	if err != nil || !called {
		t.Fatal("valid input blocked")
	}
}
