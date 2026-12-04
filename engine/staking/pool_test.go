package staking

import (
	"testing"

	"github.com/cosmos/cosmos-sdk/crypto/keys/mldsa65"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/kayakcrasher/QuantumOak/engine/network"
)

func TestNativePool(t *testing.T) {
	network.ConfigureSDK()

	key, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	pool, err := NewPool(
		(&key).PubKey(),
		"Oak Grove",
		Community,
		300,
	)

	if err != nil {
		t.Fatal(err)
	}

	if pool.ID == "" ||
		pool.ID != pool.Operator ||
		pool.CommissionBPS != 300 {
		t.Fatal("invalid pool identity")
	}
}

func TestRejectClassicalPool(t *testing.T) {
	key := secp256k1.GenPrivKey()

	_, err := NewPool(
		key.PubKey(),
		"Classical",
		Community,
		300,
	)

	if err == nil {
		t.Fatal("classical pool key accepted")
	}
}

func TestRejectMissingPoolKey(t *testing.T) {
	_, err := NewPool(
		nil,
		"Invalid",
		Community,
		300,
	)

	if err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestRejectInvalidPoolMetadata(t *testing.T) {
	network.ConfigureSDK()

	key, err := mldsa65.GenPrivKey()
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name       string
		category   Category
		commission int64
	}{
		{"", Community, 300},
		{"Oak", Category("admin"), 300},
		{"Oak", Community, -1},
		{"Oak", Community, 10001},
	} {
		_, err := NewPool(
			(&key).PubKey(),
			tc.name,
			tc.category,
			tc.commission,
		)

		if err == nil {
			t.Fatal("invalid metadata accepted")
		}
	}
}
